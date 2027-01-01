//! 内蔵ブラウザのページが出す問い（`alert()`・`confirm()`・`prompt()`）を、画面に出してもらい、人の答えをページに返す。
//!
//! 設計書 docs/design/browser-and-proxy.md の「ページの問い」。
//!
//! ページのスクリプトは、答えが返るまで止まっている。止まるのはそのページだけで、画面・ターミナル・ほかのページは動く。
//! wry（tauri が使う WebView の層）は問いを native 側に知らせないので、OS の WebView から直接受ける：Linux は WebKitGTK の
//! `script-dialog`、macOS は WKUIDelegate の `runJavaScript…Panel…`（wry の delegate のクラスに足す。browser_load.rs と同じ手）。
//!
//! 決まり：
//! - **人が「OK」と答えたときだけ、OK を返す。** 画面に出せない・答える前にページが替わった・タブを閉じたときは、
//!   やめたことにする（`confirm()` は false、`prompt()` は null）。
//! - **どの問いにも、必ず 1 回答える。** 答えないと、ページが止まったままになる（macOS の WebKit は、答えずに受け口を手放すと
//!   例外を投げる）。だから、問いを覚えている所（`Asks`）から外す関数は、答える相手（`H`）を返し、呼んだ所が答える。
//! - **ページに操作を奪わせない。** 問いは、画面がそのページの Pane の中にだけ出す（タブを閉じる・ほかの Pane へ移ることは、いつもできる）。
//!   2 つ目からは、そのページの問いを止めるかを選べる（`block`）。URL を開く・読み込み直すときは、出ている問いをやめたことにして、
//!   ページが替わるまでの間（`LEAVING`）に出す問いも画面に出さない（問いを出し続けるページからも離れられるように）。
//! - 問いを出したオリジンを添える（画面が、どのページの問いかを出す）。文は、ページが選んだ字なので、長さだけ切って、字のまま渡す。
//!
//! 状態は、メインスレッドだけが触る（答える相手は、OS の WebView のもので、ほかのスレッドに渡せない）。

use std::collections::{HashMap, VecDeque};
use std::time::{Duration, Instant};

use serde::Serialize;
use tauri::{AppHandle, Webview};

use kisui_native::caller::{from_detached, from_main};

/// 問いが出た・無くなったことを、タブを出している画面に知らせるイベント（`DialogEvent`）。
const EVENT_DIALOG: &str = "browser-dialog";
/// 同じことを、タブを持っている Detached Window の画面に知らせるイベント。
const EVENT_DETACHED_DIALOG: &str = "detached-window-browser-dialog";

/// 画面に渡す、問いの文の長さの上限（字）。
const MAX_MESSAGE: usize = 5_000;
/// `prompt()` の初めの値の長さの上限（字）。
const MAX_TEXT: usize = 5_000;
/// ほかのページを開くと頼んでから、前のページの問いを画面に出さない間。ページが替われば、その時に終わる。
/// 替わらなかった（開けなかった・ダウンロードになった）ページの問いを、ずっと出さないことが無いように、時間でも終わる。
const LEAVING: Duration = Duration::from_secs(3);

/// 問いの種類。
#[derive(Serialize, Clone, Copy, Debug, PartialEq, Eq)]
#[serde(rename_all = "lowercase")]
pub enum Kind {
    Alert,
    Confirm,
    Prompt,
}

/// ページの問い 1 つ。
#[derive(Serialize, Clone, Debug, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct Ask {
    /// 答えるときに指す番号（使い回さない）
    id: u64,
    kind: Kind,
    /// 問いを出したフレームのオリジン（`https://example.com`）。分からなければ空
    origin: String,
    message: String,
    /// `prompt()` の初めの値
    text: String,
    /// このページの 2 つ目からの問いか（問いを止めるかを選べるようにする）
    again: bool,
}

/// 人の答え。
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Answer {
    /// OK。`prompt()` なら、入れた字
    Ok(String),
    Cancel,
}

/// 問いを画面に出さない間。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum Quiet {
    /// ページが替わるまで（人が、このページの問いを止めた）
    Page,
    Until(Instant),
}

/// タブ 1 つの問い。`H` は、答える相手（OS の WebView のもの）。
struct TabAsks<H> {
    /// 答えを待っている問い（先頭が、画面に出しているもの）
    waiting: VecDeque<(Ask, H)>,
    /// 今のページが、これまでに出した問いがあるか
    asked: bool,
    quiet: Option<Quiet>,
}

impl<H> Default for TabAsks<H> {
    fn default() -> Self {
        TabAsks {
            waiting: VecDeque::new(),
            asked: false,
            quiet: None,
        }
    }
}

/// `Asks::push` の答え。
#[derive(Debug, PartialEq, Eq)]
enum Pushed<H> {
    /// 画面に出す
    Show(Ask),
    /// 前の問いに答えてから出す
    Wait,
    /// 出さない。やめたことにして答える
    Refuse(H),
}

/// 答えを待っている、すべてのタブの問い。
struct Asks<H> {
    last: u64,
    tabs: HashMap<String, TabAsks<H>>,
}

impl<H> Default for Asks<H> {
    fn default() -> Self {
        Asks {
            last: 0,
            tabs: HashMap::new(),
        }
    }
}

impl<H> Asks<H> {
    /// タブ `tab` のページが問いを出した。
    fn push(&mut self, tab: &str, raw: RawAsk, handle: H, now: Instant) -> Pushed<H> {
        let t = self.tabs.entry(tab.to_string()).or_default();
        match t.quiet {
            Some(Quiet::Page) => return Pushed::Refuse(handle),
            Some(Quiet::Until(end)) if now < end => return Pushed::Refuse(handle),
            Some(Quiet::Until(_)) => t.quiet = None,
            None => {}
        }
        self.last += 1;
        let ask = Ask {
            id: self.last,
            kind: raw.kind,
            origin: raw.origin,
            message: cut(&raw.message, MAX_MESSAGE),
            text: cut(&raw.text, MAX_TEXT),
            again: std::mem::replace(&mut t.asked, true),
        };
        t.waiting.push_back((ask.clone(), handle));
        if t.waiting.len() == 1 {
            Pushed::Show(ask)
        } else {
            Pushed::Wait
        }
    }

    /// 画面に出している、タブ `tab` の問い。
    fn current(&self, tab: &str) -> Option<&Ask> {
        self.tabs.get(tab)?.waiting.front().map(|(a, _)| a)
    }

    /// 画面に出している問い `id` に答えた。答える相手を返す。もう出していない（ページが替わったなど）なら `None`。
    fn take(&mut self, tab: &str, id: u64) -> Option<H> {
        let t = self.tabs.get_mut(tab)?;
        if t.waiting.front()?.0.id != id {
            return None;
        }
        t.waiting.pop_front().map(|(_, h)| h)
    }

    /// タブ `tab` の問いを全部外し、答える相手を返す（呼んだ所が、やめたことにして答える）。
    fn take_all(&mut self, tab: &str) -> Vec<H> {
        match self.tabs.get_mut(tab) {
            Some(t) => t.waiting.drain(..).map(|(_, h)| h).collect(),
            None => Vec::new(),
        }
    }

    /// 今のページの問いを、もう画面に出さない。待っているものは外して返す。
    fn block(&mut self, tab: &str) -> Vec<H> {
        self.tabs.entry(tab.to_string()).or_default().quiet = Some(Quiet::Page);
        self.take_all(tab)
    }

    /// ほかのページを開くと頼んだ。待っているものは外して返し、`LEAVING` の間は出さない。
    fn leave(&mut self, tab: &str, now: Instant) -> Vec<H> {
        let t = self.tabs.entry(tab.to_string()).or_default();
        if t.quiet != Some(Quiet::Page) {
            t.quiet = Some(Quiet::Until(now + LEAVING));
        }
        self.take_all(tab)
    }

    /// タブを閉じた・ページが替わった。覚えていることを全部忘れ、待っていたものを返す。
    fn forget(&mut self, tab: &str) -> Vec<H> {
        let left = self.take_all(tab);
        self.tabs.remove(tab);
        left
    }
}

/// OS の WebView から受けた問い（番号を付ける前）。
struct RawAsk {
    kind: Kind,
    origin: String,
    message: String,
    text: String,
}

fn cut(s: &str, max: usize) -> String {
    let mut it = s.char_indices();
    match it.nth(max) {
        Some((i, _)) => format!("{}…", &s[..i]),
        None => s.to_string(),
    }
}

/// ページの URL の、オリジン。http と https でなければ（`about:blank` など）空。
#[cfg_attr(not(target_os = "linux"), allow(dead_code))]
fn origin_of(url: &str) -> String {
    match tauri::Url::parse(url) {
        Ok(u) if matches!(u.scheme(), "http" | "https") => u.origin().ascii_serialization(),
        _ => String::new(),
    }
}

/// `WKSecurityOrigin` の部分（`protocol`・`host`・`port`。port は、既定なら 0）から作る、オリジン。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
fn origin_from_parts(protocol: &str, host: &str, port: i64) -> String {
    if !matches!(protocol, "http" | "https") || host.is_empty() {
        return String::new();
    }
    if port > 0 {
        format!("{protocol}://{host}:{port}")
    } else {
        format!("{protocol}://{host}")
    }
}

/// 画面への知らせ：タブ `tab` の、今出す問い（無くなったら `None`）。`keys` は、ページがキーを持っていたので、キーを画面に
/// 移してあるか（画面は、問いにキーを向ける。ほかの所に打っていたら、キーは取らない）。
#[derive(Serialize, Clone)]
struct DialogEvent {
    tab: String,
    ask: Option<Ask>,
    keys: bool,
}

fn tell(app: &AppHandle, tab: &str, ask: Option<Ask>, keys: bool) {
    use tauri::Emitter;
    let screen = crate::browser::screen_of(app, tab);
    let event = if screen == kisui_native::caller::MAIN {
        EVENT_DIALOG
    } else {
        EVENT_DETACHED_DIALOG
    };
    let _ = app.emit_to(
        screen.as_str(),
        event,
        DialogEvent {
            tab: tab.to_string(),
            ask,
            keys,
        },
    );
}

#[cfg(any(target_os = "linux", target_os = "macos"))]
mod native {
    use std::cell::RefCell;

    use super::*;

    #[cfg(target_os = "linux")]
    pub use super::linux::Handle;
    #[cfg(target_os = "macos")]
    pub use super::mac::Handle;

    thread_local! {
        static ASKS: RefCell<Asks<Handle>> = RefCell::new(Asks::default());
    }

    /// 状態を借りる。答える（`Handle::answer`）のは、借りるのをやめてから（答えると、ページがすぐ次の問いを出すことがある）。
    fn with<R>(f: impl FnOnce(&mut Asks<Handle>) -> R) -> R {
        ASKS.with(|a| f(&mut a.borrow_mut()))
    }

    fn cancel(handles: Vec<Handle>) {
        for h in handles {
            h.answer(Answer::Cancel);
        }
    }

    /// ページが問いを出した（メインスレッドで、OS の WebView が呼ぶ）。`had_keys` は、そのページがキーを持っているか。
    pub fn ask(app: &AppHandle, tab: &str, raw: RawAsk, handle: Handle, had_keys: bool) {
        match with(|a| a.push(tab, raw, handle, Instant::now())) {
            Pushed::Show(ask) => {
                if had_keys {
                    crate::browser::focus_screen(app, &crate::browser::screen_of(app, tab));
                }
                tell(app, tab, Some(ask), had_keys);
            }
            Pushed::Wait => {}
            Pushed::Refuse(h) => h.refuse(),
        }
    }

    /// 出している問いが変わったことを、画面に知らせる。次の問いは、答えたときのキーの行き先のまま（画面が決める）。
    fn tell_current(app: &AppHandle, tab: &str) {
        let ask = with(|a| a.current(tab).cloned());
        tell(app, tab, ask, false);
    }

    pub fn answer(app: &AppHandle, tab: &str, id: u64, answer: Answer, block: bool) {
        let Some(h) = with(|a| a.take(tab, id)) else {
            // 画面が、もう無い問いに答えた（ちょうどページが替わったなど）。今の様子に合わせてもらう
            tell_current(app, tab);
            return;
        };
        let rest = if block {
            with(|a| a.block(tab))
        } else {
            Vec::new()
        };
        // 先に画面から片付ける。答えると、ページがすぐ次の問いを出すことがある（それは、次の知らせで届く）
        tell_current(app, tab);
        h.answer(answer);
        cancel(rest);
    }

    pub fn drop_with(app: &AppHandle, tab: &str, f: impl FnOnce(&mut Asks<Handle>) -> Vec<Handle>) {
        let left = with(f);
        if left.is_empty() {
            return;
        }
        tell(app, tab, None, false);
        cancel(left);
    }

    /// 出している問いを、画面に送り直す。`keys` なら、キーも画面に移し、問いに向けてもらう。問いがあったかを返す。
    pub fn resend(app: &AppHandle, tab: &str, keys: bool) -> bool {
        let Some(ask) = with(|a| a.current(tab).cloned()) else {
            return false;
        };
        if keys {
            crate::browser::focus_screen(app, &crate::browser::screen_of(app, tab));
        }
        tell(app, tab, Some(ask), keys);
        true
    }
}

#[cfg(any(target_os = "linux", target_os = "macos"))]
fn on_main(app: &AppHandle, f: impl FnOnce(&AppHandle) + Send + 'static) {
    let a = app.clone();
    let _ = app.run_on_main_thread(move || f(&a));
}

/// タブの問いを全部、やめたことにして、覚えていることを忘れる（ページが替わった・タブを閉じる）。どのスレッドから呼んでもよい。
pub fn forget(app: &AppHandle, tab: &str) {
    #[cfg(any(target_os = "linux", target_os = "macos"))]
    {
        let tab = tab.to_string();
        on_main(app, move |app| {
            native::drop_with(app, &tab, |a| a.forget(&tab));
        });
    }
    #[cfg(not(any(target_os = "linux", target_os = "macos")))]
    let _ = (app, tab);
}

/// タブで、ほかのページを開く・読み込み直すと頼む前に呼ぶ。出ている問いをやめたことにし、ページが替わるまで（長くても `LEAVING`）、
/// 前のページの問いを出さない（問いを出し続けるページからも離れられるように）。
pub fn leave(app: &AppHandle, tab: &str) {
    #[cfg(any(target_os = "linux", target_os = "macos"))]
    {
        let tab = tab.to_string();
        on_main(app, move |app| {
            native::drop_with(app, &tab, |a| a.leave(&tab, Instant::now()));
        });
    }
    #[cfg(not(any(target_os = "linux", target_os = "macos")))]
    let _ = (app, tab);
}

/// タブに出ている問いを、やめたことにする（戻る・進む・読み込みを止める。問いで止まったページは、答えるまで動かない）。
pub fn cancel(app: &AppHandle, tab: &str) {
    #[cfg(any(target_os = "linux", target_os = "macos"))]
    {
        let tab = tab.to_string();
        on_main(app, move |app| {
            native::drop_with(app, &tab, |a| a.take_all(&tab));
        });
    }
    #[cfg(not(any(target_os = "linux", target_os = "macos")))]
    let _ = (app, tab);
}

/// タブに出ている問いを、今タブを出している画面に送り直す（ページをほかの Window に移したあと、その画面がページを置いたとき）。
/// 問いが無ければ何もしない。
pub fn resend(app: &AppHandle, tab: &str) {
    #[cfg(any(target_os = "linux", target_os = "macos"))]
    {
        let tab = tab.to_string();
        on_main(app, move |app| {
            native::resend(app, &tab, false);
        });
    }
    #[cfg(not(any(target_os = "linux", target_os = "macos")))]
    let _ = (app, tab);
}

/// タブのページにキーを向ける頼みを、問いが出ていれば、代わりに問いに向ける（ページは、答えるまでキーを受けても動かない）。
/// 向けたら true。メインスレッドで呼ぶ（同期の命令は、メインスレッドで動く）。
pub fn take_keys(app: &AppHandle, tab: &str) -> bool {
    #[cfg(any(target_os = "linux", target_os = "macos"))]
    return native::resend(app, tab, true);
    #[cfg(not(any(target_os = "linux", target_os = "macos")))]
    {
        let _ = (app, tab);
        false
    }
}

/// 問いが出ているページにキーがあれば（人がページを押した）、問いに向ける。ページのスクリプトは止まっていて、キーが来たことを
/// 知らせられないので、OS の WebView の様子を読むたびに（browser_progress.rs）確かめる。メインスレッドで呼ぶ。
pub fn claim_keys(app: &AppHandle, tab: &str, pv: &tauri::webview::PlatformWebview) {
    #[cfg(target_os = "linux")]
    let has = linux::has_keys(&pv.inner());
    #[cfg(target_os = "macos")]
    let has = kisui_native::webview::wk_webview(pv)
        .is_some_and(|(v, _)| kisui_native::first_responder::has_keys(v));
    #[cfg(not(any(target_os = "linux", target_os = "macos")))]
    let has = {
        let _ = pv;
        false
    };
    if has {
        take_keys(app, tab);
    }
}

/// 画面の答えを、ページに返す。`text` は `prompt()` に入れた字（OK のときだけ使う）、`block` は、このページの問いをもう出さないか。
/// 問い `id` がもう出ていなければ（ページが替わったなど）、何もしない。
fn answer(app: &AppHandle, tab: String, id: u64, ok: bool, text: String, block: bool) {
    let a = if ok { Answer::Ok(text) } else { Answer::Cancel };
    #[cfg(any(target_os = "linux", target_os = "macos"))]
    on_main(app, move |app| native::answer(app, &tab, id, a, block));
    #[cfg(not(any(target_os = "linux", target_os = "macos")))]
    let _ = (app, tab, id, a, block);
}

/// Main Window の画面が、出しているページの問いに答える。Detached Window にあるタブは断る。
#[tauri::command]
pub fn browser_dialog_answer(
    app: AppHandle,
    webview: Webview,
    tab: String,
    id: u64,
    ok: bool,
    text: String,
    block: bool,
) -> Result<(), String> {
    from_main(&webview)?;
    crate::browser::in_main(&app, &tab)?;
    answer(&app, tab, id, ok, text, block);
    Ok(())
}

/// Detached Window の画面が、自分の Window にあるページの問いに答える。
#[tauri::command]
pub fn detached_browser_dialog_answer(
    app: AppHandle,
    webview: Webview,
    tab: String,
    id: u64,
    ok: bool,
    text: String,
    block: bool,
) -> Result<(), String> {
    let label = from_detached(&webview)?;
    crate::browser::held_page(&app, &label, &tab)?;
    answer(&app, tab, id, ok, text, block);
    Ok(())
}

#[cfg(target_os = "linux")]
pub use linux::watch;

#[cfg(target_os = "linux")]
mod linux {
    use tauri::AppHandle;
    use webkit2gtk::glib::prelude::ObjectExt;
    use webkit2gtk::{ScriptDialog, ScriptDialogType, WebView, WebViewExt};

    use super::{native, origin_of, Answer, Kind, RawAsk};

    /// 答える相手。`ScriptDialog` を持っている間、ページは待つ。
    pub struct Handle(ScriptDialog);

    impl Handle {
        pub fn answer(self, a: Answer) {
            match (self.0.dialog_type(), a) {
                (ScriptDialogType::Confirm, a) => self.0.confirm_set_confirmed(a != Answer::Cancel),
                (ScriptDialogType::Prompt, Answer::Ok(text)) => self.0.prompt_set_text(&text),
                // 字を決めずに閉じると、prompt() は null を返す
                _ => {}
            }
            self.0.close();
        }

        /// 問いの知らせ（`script-dialog`）の中で、やめたことにする。知らせから戻ったあとで答える：中で閉じると、WebKitGTK が、
        /// 閉じて空にした Dialog の参照を手放そうとして落ちる。
        pub fn refuse(self) {
            webkit2gtk::glib::idle_add_local_once(move || self.answer(Answer::Cancel));
        }
    }

    pub fn has_keys(v: &WebView) -> bool {
        v.property("is-focus")
    }

    /// タブの webview の問いを受ける。受けた問いは、WebKitGTK 自前の Dialog を出させない。
    /// 「ページを離れますか」（beforeunload）は、WebKitGTK の Dialog のまま。
    pub fn watch(app: &AppHandle, v: &WebView, tab: &str) {
        let (app, tab) = (app.clone(), tab.to_string());
        v.connect_script_dialog(move |v, d| {
            let kind = match d.dialog_type() {
                ScriptDialogType::Alert => Kind::Alert,
                ScriptDialogType::Confirm => Kind::Confirm,
                ScriptDialogType::Prompt => Kind::Prompt,
                _ => return false,
            };
            let raw = RawAsk {
                kind,
                origin: origin_of(v.uri().as_deref().unwrap_or_default()),
                message: d.message().map(|s| s.to_string()).unwrap_or_default(),
                text: match kind {
                    Kind::Prompt => d
                        .prompt_get_default_text()
                        .map(|s| s.to_string())
                        .unwrap_or_default(),
                    Kind::Alert | Kind::Confirm => String::new(),
                },
            };
            native::ask(&app, &tab, raw, Handle(d.clone()), has_keys(v));
            true
        });
    }
}

#[cfg(target_os = "macos")]
pub use mac::install;

#[cfg(target_os = "macos")]
mod mac {
    use std::cell::Cell;

    use block2::{Block, RcBlock};
    use objc2::rc::Retained;
    use objc2::runtime::{AnyObject, Bool, Imp, Sel};
    use objc2::{msg_send, sel};
    use objc2_foundation::NSString;
    use objc2_web_kit::{WKFrameInfo, WKWebView};
    use tauri::{AppHandle, Manager};

    use super::{native, origin_from_parts, Answer, Kind, RawAsk};

    type AlertBlock = Block<dyn Fn()>;
    type ConfirmBlock = Block<dyn Fn(Bool)>;
    type PromptBlock = Block<dyn Fn(*mut NSString)>;

    /// 答える相手（WebKit の completionHandler）。答えずに手放すと WebKit が例外を投げるので、必ず `answer` を呼ぶ。
    pub enum Handle {
        Alert(RcBlock<dyn Fn()>),
        Confirm(RcBlock<dyn Fn(Bool)>),
        Prompt(RcBlock<dyn Fn(*mut NSString)>),
    }

    impl Handle {
        pub fn answer(self, a: Answer) {
            match (self, a) {
                (Handle::Alert(h), _) => h.call(()),
                (Handle::Confirm(h), a) => h.call((Bool::new(a != Answer::Cancel),)),
                (Handle::Prompt(h), Answer::Ok(text)) => {
                    let s = NSString::from_str(&text);
                    h.call((Retained::as_ptr(&s).cast_mut(),));
                }
                (Handle::Prompt(h), Answer::Cancel) => h.call((std::ptr::null_mut(),)),
            }
        }

        /// 問いの知らせの中で、やめたことにする。
        pub fn refuse(self) {
            self.answer(Answer::Cancel);
        }
    }

    fn text_of(s: Option<&NSString>) -> String {
        s.map(|s| s.to_string()).unwrap_or_default()
    }

    /// 問いを出したフレームのオリジン。
    fn origin(frame: Option<&WKFrameInfo>) -> String {
        let Some(frame) = frame else {
            return String::new();
        };
        // SAFETY: メインスレッドで、WebKit が渡した、生きている WKFrameInfo を読むだけ
        unsafe {
            let o: Option<Retained<AnyObject>> = msg_send![frame, securityOrigin];
            let Some(o) = o else {
                return String::new();
            };
            let protocol: Option<Retained<NSString>> = msg_send![&*o, protocol];
            let host: Option<Retained<NSString>> = msg_send![&*o, host];
            let port: isize = msg_send![&*o, port];
            origin_from_parts(
                &text_of(protocol.as_deref()),
                &text_of(host.as_deref()),
                port as i64,
            )
        }
    }

    /// 内蔵ブラウザのタブの問いなら、画面に出してもらう。タブでなければ（もう閉じた）、やめたことにする。
    fn receive(
        v: &WKWebView,
        kind: Kind,
        message: Option<&NSString>,
        text: Option<&NSString>,
        frame: Option<&WKFrameInfo>,
        handle: Handle,
    ) {
        let Some((app, tab)) = crate::browser_load::tab_of(v) else {
            handle.answer(Answer::Cancel);
            return;
        };
        let raw = RawAsk {
            kind,
            origin: origin(frame),
            message: text_of(message),
            text: text_of(text),
        };
        native::ask(
            &app,
            &tab,
            raw,
            handle,
            kisui_native::first_responder::has_keys(v),
        );
    }

    /// `webView:runJavaScriptAlertPanelWithMessage:initiatedByFrame:completionHandler:`
    unsafe extern "C-unwind" fn alert(
        _this: &AnyObject,
        _cmd: Sel,
        v: &WKWebView,
        message: Option<&NSString>,
        frame: Option<&WKFrameInfo>,
        done: &AlertBlock,
    ) {
        let h = Handle::Alert(done.copy());
        receive(v, Kind::Alert, message, None, frame, h);
    }

    /// `webView:runJavaScriptConfirmPanelWithMessage:initiatedByFrame:completionHandler:`
    unsafe extern "C-unwind" fn confirm(
        _this: &AnyObject,
        _cmd: Sel,
        v: &WKWebView,
        message: Option<&NSString>,
        frame: Option<&WKFrameInfo>,
        done: &ConfirmBlock,
    ) {
        let h = Handle::Confirm(done.copy());
        receive(v, Kind::Confirm, message, None, frame, h);
    }

    /// `webView:runJavaScriptTextInputPanelWithPrompt:defaultText:initiatedByFrame:completionHandler:`
    unsafe extern "C-unwind" fn prompt(
        _this: &AnyObject,
        _cmd: Sel,
        v: &WKWebView,
        message: Option<&NSString>,
        text: Option<&NSString>,
        frame: Option<&WKFrameInfo>,
        done: &PromptBlock,
    ) {
        let h = Handle::Prompt(done.copy());
        receive(v, Kind::Prompt, message, text, frame, h);
    }

    /// 問いの受け口を、wry が webview に付ける WKUIDelegate のクラスに足す（1 度だけ）。3 つとも足せたら true。
    /// WebKit は、delegate を webview に付けたときに受け口があるかを調べて覚えるので、タブの webview を作る前に足す
    /// （browser_load.rs の `install_on` と同じ）。wry が受け口を持つようになっていたら、上書きせず false。
    /// 足せなかったときは、WebKit が、問いを出さずに、やめたことにする（`confirm()` は false）。
    fn install_on(main: &WKWebView) -> bool {
        thread_local! {
            static INSTALLED: Cell<Option<bool>> = const { Cell::new(None) };
        }
        if let Some(done) = INSTALLED.with(|i| i.get()) {
            return done;
        }
        // SAFETY: メインスレッドで呼ぶ。UIDelegate は、wry が付けた delegate（無ければ None）。足す関数の型は、受け口の型
        // （戻り値なし・self・_cmd・webview・message・（prompt だけ defaultText）・frame・completionHandler の block）と同じ
        let done = unsafe {
            let delegate: Option<Retained<AnyObject>> = msg_send![main, UIDelegate];
            delegate.is_some_and(|d| {
                let add = |sel: Sel, imp: Imp, types| {
                    crate::browser_capture::add_method(d.class(), sel, imp, types)
                };
                let alert = std::mem::transmute::<
                    unsafe extern "C-unwind" fn(
                        &AnyObject,
                        Sel,
                        &WKWebView,
                        Option<&NSString>,
                        Option<&WKFrameInfo>,
                        &AlertBlock,
                    ),
                    Imp,
                >(alert);
                let confirm = std::mem::transmute::<
                    unsafe extern "C-unwind" fn(
                        &AnyObject,
                        Sel,
                        &WKWebView,
                        Option<&NSString>,
                        Option<&WKFrameInfo>,
                        &ConfirmBlock,
                    ),
                    Imp,
                >(confirm);
                let prompt = std::mem::transmute::<
                    unsafe extern "C-unwind" fn(
                        &AnyObject,
                        Sel,
                        &WKWebView,
                        Option<&NSString>,
                        Option<&NSString>,
                        Option<&WKFrameInfo>,
                        &PromptBlock,
                    ),
                    Imp,
                >(prompt);
                let a = add(
                    sel!(webView:runJavaScriptAlertPanelWithMessage:initiatedByFrame:completionHandler:),
                    alert,
                    c"v@:@@@@?",
                );
                let c = add(
                    sel!(webView:runJavaScriptConfirmPanelWithMessage:initiatedByFrame:completionHandler:),
                    confirm,
                    c"v@:@@@@?",
                );
                let p = add(
                    sel!(webView:runJavaScriptTextInputPanelWithPrompt:defaultText:initiatedByFrame:completionHandler:),
                    prompt,
                    c"v@:@@@@@?",
                );
                a && c && p
            })
        };
        INSTALLED.with(|i| i.set(Some(done)));
        done
    }

    /// メインの webview の delegate のクラスに、問いの受け口を足す。メインスレッドの外から呼んでよい（終わるのを待つ）。
    pub async fn install(app: &AppHandle) {
        let Some(main) = app.get_webview(kisui_native::caller::MAIN) else {
            return;
        };
        let (tx, rx) = tokio::sync::oneshot::channel();
        let sent = main.with_webview(move |pv| {
            let ok = kisui_native::webview::wk_webview(&pv).is_some_and(|(w, _)| install_on(w));
            let _ = tx.send(ok);
        });
        if sent.is_err() {
            return;
        }
        if rx.await != Ok(true) {
            eprintln!(
                "kisui-terminal: cannot show the dialogs of the pages in the browser tabs (the UI delegate already handles them, or is missing); confirm() answers false"
            );
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn raw(kind: Kind, message: &str) -> RawAsk {
        RawAsk {
            kind,
            origin: "https://example.com".into(),
            message: message.into(),
            text: String::new(),
        }
    }

    fn shown<H: std::fmt::Debug>(p: Pushed<H>) -> Ask {
        match p {
            Pushed::Show(a) => a,
            p => panic!("not shown: {p:?}"),
        }
    }

    #[test]
    fn one_dialog_at_a_time_and_each_gets_its_own_answer() {
        let mut a = Asks::default();
        let now = Instant::now();
        let one = shown(a.push("t", raw(Kind::Confirm, "1"), "h1", now));
        assert!(!one.again);
        assert_eq!(
            a.push("t", raw(Kind::Alert, "2"), "h2", now),
            Pushed::Wait,
            "the second waits for the first"
        );
        // ほかのタブの問いは、待たずに出る
        let other = shown(a.push("u", raw(Kind::Prompt, "x"), "hu", now));
        assert_eq!(a.current("t"), Some(&one));
        // 出していない問い・ほかのタブの問いには答えられない
        assert_eq!(a.take("t", one.id + 1), None);
        assert_eq!(a.take("t", other.id), None);
        assert_eq!(a.take("t", one.id), Some("h1"));
        assert_eq!(a.take("t", one.id), None, "only once");
        let two = a.current("t").cloned().unwrap();
        assert_eq!((two.message.as_str(), two.again), ("2", true));
        assert_eq!(a.take("t", two.id), Some("h2"));
        assert_eq!(a.current("t"), None);
    }

    /// 人が答えないまま外した問いは、答える相手が全部返る（呼んだ所が、やめたことにして答える）。
    #[test]
    fn dropped_dialogs_are_all_handed_back() {
        let mut a = Asks::default();
        let now = Instant::now();
        a.push("t", raw(Kind::Confirm, "1"), 1, now);
        a.push("t", raw(Kind::Confirm, "2"), 2, now);
        assert_eq!(a.take_all("t"), [1, 2]);
        a.push("t", raw(Kind::Confirm, "3"), 3, now);
        assert_eq!(a.forget("t"), [3]);
        assert!(a.tabs.is_empty());
        assert!(a.forget("t").is_empty());
    }

    #[test]
    fn a_blocked_page_is_quiet_until_it_changes() {
        let mut a = Asks::default();
        let now = Instant::now();
        let one = shown(a.push("t", raw(Kind::Alert, "1"), 1, now));
        a.push("t", raw(Kind::Confirm, "2"), 2, now);
        assert_eq!(a.take("t", one.id), Some(1));
        assert_eq!(a.block("t"), [2]);
        let later = now + LEAVING * 10;
        assert_eq!(
            a.push("t", raw(Kind::Confirm, "3"), 3, later),
            Pushed::Refuse(3)
        );
        // 読み込み直すと頼んだだけでは、まだ止めたまま
        assert!(a.leave("t", later).is_empty());
        assert_eq!(
            a.push("t", raw(Kind::Confirm, "4"), 4, later + LEAVING * 2),
            Pushed::Refuse(4)
        );
        // ページが替わったら、また出す
        a.forget("t");
        assert!(!shown(a.push("t", raw(Kind::Confirm, "5"), 5, later)).again);
    }

    /// 問いを出し続けるページからも、ほかのページへ移れる。移れなかったときは、また出す。
    #[test]
    fn leaving_a_page_silences_it_for_a_while() {
        let mut a = Asks::default();
        let now = Instant::now();
        a.push("t", raw(Kind::Alert, "1"), 1, now);
        assert_eq!(a.leave("t", now), [1]);
        assert_eq!(
            a.push("t", raw(Kind::Alert, "2"), 2, now),
            Pushed::Refuse(2)
        );
        shown(a.push("t", raw(Kind::Alert, "3"), 3, now + LEAVING));
    }

    #[test]
    fn long_text_is_cut_and_the_rest_is_kept_as_is() {
        let mut a = Asks::default();
        let long = "あ".repeat(MAX_MESSAGE + 1);
        let ask = shown(a.push("t", raw(Kind::Alert, &long), 1, Instant::now()));
        assert_eq!(ask.message.chars().count(), MAX_MESSAGE + 1);
        assert!(ask.message.ends_with('…'));
        assert_eq!(cut("<b>\n", MAX_MESSAGE), "<b>\n");
    }

    #[test]
    fn the_origin_is_shown_only_for_web_pages() {
        assert_eq!(
            origin_of("http://localhost:3000/a?token=1#b"),
            "http://localhost:3000"
        );
        assert_eq!(origin_of("https://example.com:443/"), "https://example.com");
        for u in ["about:blank", "", "data:text/html,x"] {
            assert_eq!(origin_of(u), "", "{u}");
        }
        assert_eq!(
            origin_from_parts("https", "example.com", 0),
            "https://example.com"
        );
        assert_eq!(
            origin_from_parts("http", "localhost", 3000),
            "http://localhost:3000"
        );
        assert_eq!(origin_from_parts("about", "", 0), "");
    }

    /// 画面が受ける形（apps/browser/ui/frontend/features/pageAsk.ts の PageAsk）。
    #[test]
    fn the_shape_the_screen_receives() {
        let mut a = Asks::default();
        let ask = shown(a.push("t", raw(Kind::Confirm, "Delete?"), 1, Instant::now()));
        assert_eq!(
            serde_json::to_value(DialogEvent {
                tab: "t".into(),
                ask: Some(ask),
                keys: true
            })
            .unwrap(),
            serde_json::json!({
                "tab": "t",
                "ask": {
                    "id": 1,
                    "kind": "confirm",
                    "origin": "https://example.com",
                    "message": "Delete?",
                    "text": "",
                    "again": false
                },
                "keys": true
            })
        );
    }

    /// ページの `alert`・`confirm`・`prompt` を置き換える部品を、native 側に入れない。どの WebView にもスクリプトを入れる
    /// tauri-plugin-dialog は、`confirm` を Promise を返す関数に替え、内蔵ブラウザのページでは、いつも「OK」になっていた。
    #[test]
    fn no_plugin_replaces_the_dialogs_of_the_pages() {
        assert!(!include_str!("../../../../../Cargo.toml").contains("\ntauri-plugin-dialog"));
    }
}
