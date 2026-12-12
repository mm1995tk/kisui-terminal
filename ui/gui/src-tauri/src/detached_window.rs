//! Detached Window：Main Window から移したタブを 1 つ表示する、別の Window（#606）。設計は docs/design/detached-window.md。
//!
//! ここにあるのは、Window を作る・閉じる・前に出す命令と、殻が作ったラベルの集合と、それぞれの Window が今持っているタブ。
//! タブを実際に移すのは、タブの種類ごとの命令（Browser tab は browser.rs の `browser_detach`・`browser_attach`。#608。
//! Terminal tab は detached_term.rs の `term_detach`・`term_attach`。#609。Database tab は detached_db.rs の `db_detach`・`db_attach`。#611）。
//! 利用者に見える操作はまだ無く、命令は Main Window の画面からだけ呼べる
//! （`kisui` コマンド＝`window.run` の受け持ちには足さない。ペインのプログラムから Window を開けないようにするため）。
//!
//! - 中身は Main Window と同じ画面（index.html）。画面側は Window のラベルを見て、Detached Window の画面
//!   （ui/gui/src/ui/detached-window/page.tsx）を出す。
//! - ラベルは殻が作る（`detached-<番号>`）。画面から受け取った文字をラベルにしない。内蔵ブラウザのタブ（`browser-…`）と
//!   同じ始まりにしない（capabilities/detached-window.json の `detached-*` が、タブのページに当たらないように）。
//! - 命令を呼んだのが Detached Window の画面かは、ラベルの形ではなく、ここが覚えているラベルの集合で確かめる（caller.rs）。
//! - Window が今持っているタブ（`Held`）も、ここが覚える。Detached Window の画面からの命令は、呼んだ Window が持っている
//!   タブにだけ働き、ページからの知らせのうちキーは、そのタブを持っている Window の画面にだけ送る（#608）。
//! - Window は `get_window` で探す。Browser tab のページ（子の webview）を置いた Window は、tauri の `get_webview_window`
//!   では見つからない（webview が 1 つだけの Window しか返さない）。
//! - Main Window が閉じたら、全部閉じる（main.rs。残るとアプリが終わらない）。

use std::collections::{BTreeMap, BTreeSet};
use std::sync::{Mutex, MutexGuard, OnceLock};
use std::time::Duration;

use tauri::{
    AppHandle, Emitter, Manager, Runtime, Webview, WebviewUrl, WebviewWindowBuilder, Window,
};

use crate::caller::{from_detached, from_main, MAIN};
use crate::detached_place::Place;

/// ラベルの始まり（画面側の ui/gui/src/features/workspaces/detachedWindow.ts・capabilities/detached-window.json と同じ）。
pub(crate) const LABEL_PREFIX: &str = "detached-";
/// Detached Window が閉じたことを、Main Window の画面に知らせるイベント。中身は閉じた Window のラベル。
const EVENT_CLOSED: &str = "detached-window-closed";
/// Detached Window の画面が、Main Window の画面に頼んだこと（`detached_request`）を知らせるイベント。中身は `{label, op}`。
const EVENT_REQUEST: &str = "detached-request";
/// Detached Window の画面が頼める操作（`detached_request` の `op`）。引数は取らない：どのタブについてかは、頼んだ Window が持っている
/// タブで決まる（画面から相手のタブを受け取らない）。
/// - `attach`：このタブを Main Window へ戻す（Detached Window は閉じる）。
/// - `workspace`・`tab`・`newTab`：Workspace switcher を、Main Window で開く（Detached Window でワークスペースやタブを切り替える操作）。
const REQUESTS: &[&str] = &["attach", "workspace", "tab", "newTab"];
/// 作るときの大きさ（論理ピクセル）。
const WIDTH: f64 = 1000.0;
const HEIGHT: f64 = 700.0;
/// 地の色（tauri.conf.json の Main Window と同じ。画面が描くまでの間に見える）。
const BACKGROUND: tauri::window::Color = tauri::window::Color(0x0d, 0x11, 0x17, 0xff);
/// 画面の読み込みが終わらなくても Window を出すまでの時間（main.rs の SHOW_MAIN_WINDOW_DEADLINE と同じ考え）。
const SHOW_DEADLINE: Duration = Duration::from_secs(3);

/// Detached Window が今持っているタブ。
#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Held {
    /// Browser tab（中身はタブの id。browser.rs）
    Browser(String),
    /// Terminal tab（マシンと、そのマシンの `kisui serve` のワークスペースの id。Main Window の画面が決めた文字で、
    /// 殻は中身を見ない。detached_term.rs。#609）
    Terminal { machine: String, workspace: String },
    /// Database tab（中身はタブの id。Main Window の画面が決めた文字で、殻は中身を見ない。detached_db.rs。#611）
    Database(String),
}

/// 殻が作って、まだ閉じていない Detached Window のラベルと、それぞれが今持っているタブ。
#[derive(Default)]
pub struct DetachedWindows {
    inner: Mutex<Inner>,
    /// Window が持つタブが変わった・タブを持った Window を忘れたときに呼ぶもの（位置と大きさを書く。detached_place.rs。#616）
    changed: OnceLock<Box<dyn Fn() + Send + Sync>>,
}

#[derive(Default)]
struct Inner {
    /// 次に作るラベルの番号（使い回さない）
    next: u64,
    /// ラベル → 今持っているタブ（まだ持っていなければ None）
    windows: BTreeMap<String, Option<Held>>,
    /// 前の起動の位置と大きさで開き直した Window のうち、まだ見せていないもの（見せるときにキーを取らない。#616）
    restored: BTreeSet<String>,
}

impl DetachedWindows {
    fn lock(&self) -> MutexGuard<'_, Inner> {
        self.inner.lock().unwrap_or_else(|e| e.into_inner())
    }

    /// 持つタブが変わったときに呼ぶものを決める（起動のときに 1 回。detached_place.rs）。
    pub(crate) fn on_change(&self, f: impl Fn() + Send + Sync + 'static) {
        let _ = self.changed.set(Box::new(f));
    }

    fn changed(&self) {
        if let Some(f) = self.changed.get() {
            f();
        }
    }

    /// 新しいラベルを作って覚える。
    pub(crate) fn reserve(&self) -> String {
        let mut inner = self.lock();
        inner.next += 1;
        let label = format!("{LABEL_PREFIX}{}", inner.next);
        inner.windows.insert(label.clone(), None);
        label
    }

    /// ラベルを忘れる（Window が閉じた・作れなかった）。覚えていたら、そのとき持っていたタブ（無ければ `Some(None)`）。
    pub(crate) fn forget(&self, label: &str) -> Option<Option<Held>> {
        let was = {
            let mut inner = self.lock();
            inner.restored.remove(label);
            inner.windows.remove(label)
        };
        if matches!(was, Some(Some(_))) {
            self.changed();
        }
        was
    }

    /// Window `label` を、前の起動の位置と大きさで開き直した Window として覚える（見せるときにキーを取らない）。
    fn mark_restored(&self, label: &str) {
        self.lock().restored.insert(label.to_string());
    }

    /// Window `label` が、開き直してまだ見せていない Window か（印は外す）。
    fn take_restored(&self, label: &str) -> bool {
        self.lock().restored.remove(label)
    }

    /// 殻が作って、まだ閉じていない Detached Window のラベルか。
    pub(crate) fn contains(&self, label: &str) -> bool {
        self.lock().windows.contains_key(label)
    }

    /// 覚えているラベル。
    pub(crate) fn labels(&self) -> Vec<String> {
        self.lock().windows.keys().cloned().collect()
    }

    /// Window `label` に、タブ `held` を持たせる。Window が持てるタブは 1 つで、1 つのタブを持てる Window も 1 つ
    /// （同じタブを 2 つの Window に出さない）。知らないラベル・もう持っている Window・もう持たれているタブは断る。
    pub(crate) fn hold(&self, label: &str, held: Held) -> Result<(), String> {
        self.hold_locked(label, held)?;
        self.changed();
        Ok(())
    }

    fn hold_locked(&self, label: &str, held: Held) -> Result<(), String> {
        let mut inner = self.lock();
        if inner.windows.values().any(|h| h.as_ref() == Some(&held)) {
            return Err("the tab is already in a detached window".into());
        }
        match inner.windows.get_mut(label) {
            None => Err(format!("no detached window: {label:?}")),
            Some(Some(_)) => Err("the detached window already has a tab".into()),
            Some(slot) => {
                *slot = Some(held);
                Ok(())
            }
        }
    }

    /// Window `label` に、持っているタブを手放させる（Window は覚えたまま）。持っていたタブを返す。
    pub(crate) fn release(&self, label: &str) -> Option<Held> {
        let was = self.lock().windows.get_mut(label).and_then(Option::take);
        if was.is_some() {
            self.changed();
        }
        was
    }

    /// Window `label` が今持っているタブ。
    pub(crate) fn held(&self, label: &str) -> Option<Held> {
        self.lock().windows.get(label).cloned().flatten()
    }

    /// タブ `held` を今持っている Window のラベル。
    pub(crate) fn holder(&self, held: &Held) -> Option<String> {
        self.lock()
            .windows
            .iter()
            .find(|(_, h)| h.as_ref() == Some(held))
            .map(|(label, _)| label.clone())
    }
}

/// `label` が、殻が作ってまだ閉じていない Detached Window のラベルか（caller.rs の検査と、menu.rs の「閉じる」が使う）。
pub(crate) fn is_detached<R: Runtime>(app: &AppHandle<R>, label: &str) -> bool {
    app.try_state::<DetachedWindows>()
        .is_some_and(|d| d.contains(label))
}

/// 覚えているラベルの Window。画面から受け取ったラベルは、これで確かめてから使う（ほかの Window を指させない）。
pub(crate) fn window(app: &AppHandle, label: &str) -> Result<Window, String> {
    if !is_detached(app, label) {
        return Err(format!("no detached window: {label:?}"));
    }
    app.get_window(label)
        .ok_or_else(|| format!("no detached window: {label:?}"))
}

/// Window を見せる（作った時点では見えない。見えた状態で作ると、画面が最初に描くまで白く光る。#594）。
pub(crate) fn show(app: &AppHandle, label: &str) {
    let Ok(w) = window(app, label) else {
        return;
    };
    if w.is_visible().unwrap_or(false) {
        return;
    }
    let restored = app
        .try_state::<DetachedWindows>()
        .is_some_and(|d| d.take_restored(label));
    if !restored {
        let _ = w.show();
        let _ = w.set_focus();
        return;
    }
    // 次の起動で開き直した Window（#616）は、キーを取らない。起動の直後は Main Window のターミナルがキーを受ける（#601）。
    // 見せるだけでキーが移る OS（macOS の makeKeyAndOrderFront）があるので、Main Window がキーを持っていたら、見せたあとで返す
    let main = app.get_window(MAIN);
    let main_had_focus = main
        .as_ref()
        .is_some_and(|m| m.is_focused().unwrap_or(false));
    let _ = w.show();
    if let (true, Some(m)) = (main_had_focus, main) {
        let _ = m.set_focus();
    }
}

/// Detached Window を 1 つ作り、ラベルを返す。空の画面が出る。
/// メインスレッドの外で動かす（Window を作るのはメインスレッドで、そこで待つと止まる OS がある）。
#[tauri::command(async)]
pub fn detached_window_open(webview: Webview, app: AppHandle) -> Result<String, String> {
    from_main(&webview)?;
    open(&app)
}

/// Detached Window を 1 つ作り、ラベルを返す（命令の中身。タブを移す命令も使う）。メインスレッドの外で呼ぶ。
pub(crate) fn open(app: &AppHandle) -> Result<String, String> {
    open_at(app, None)
}

/// タブ `held` を移す Detached Window を 1 つ作り、ラベルを返す。前の起動でそのタブが Detached Window にあったなら、
/// そのときの位置と大きさで作る（detached_place.rs。#616）。メインスレッドの外で呼ぶ。
pub(crate) fn open_for(app: &AppHandle, held: &Held) -> Result<String, String> {
    open_at(app, crate::detached_place::take(app, held))
}

fn open_at(app: &AppHandle, place: Option<Place>) -> Result<String, String> {
    let state = app
        .try_state::<DetachedWindows>()
        .ok_or("no detached windows")?;
    // 画面が動き出す前に覚える（画面は起動のときに `ui_language` を呼び、そこでラベルを確かめる）
    let label = state.reserve();
    if place.is_some() {
        state.mark_restored(&label);
    }
    if let Err(e) = create(app, &label, place) {
        state.forget(&label);
        return Err(e.to_string());
    }
    Ok(label)
}

fn create(app: &AppHandle, label: &str, place: Option<Place>) -> tauri::Result<()> {
    // 題名は Main Window と同じにする（nightly の版は名前が違う）
    let title = app
        .get_window(MAIN)
        .and_then(|w| w.title().ok())
        .unwrap_or_else(|| app.package_info().name.clone());
    let builder =
        WebviewWindowBuilder::new(app, label, WebviewUrl::App("index.html".into())).title(title);
    // 前の起動の位置と大きさ（論理ピクセル。今のモニターで見える所に置き直したもの）。無ければ、OS が決める所に決まった大きさで
    let builder = match place {
        Some(p) => builder.inner_size(p.width, p.height).position(p.x, p.y),
        None => builder.inner_size(WIDTH, HEIGHT),
    };
    // 開き直す Window は、出たときにキーを取らない（#616）。Linux では、見せたあとで Main Window にキーを返しても、ウィンドウ
    // マネージャーがあとから新しい Window にキーを渡すことがあるので、作るときに決めておく（macOS は `show` で Main Window に返す）
    let builder = builder.focused(place.is_none());
    let _window = builder
        // Main Window と同じ（tauri.conf.json）：OS からのドロップは画面が受ける。地は暗い色
        .disable_drag_drop_handler()
        .background_color(BACKGROUND)
        .theme(Some(tauri::Theme::Dark))
        // 内蔵ブラウザのために tauri の feature `devtools` を入れている（#205）。kisui-terminal の画面では、release では使わせない
        .devtools(cfg!(debug_assertions))
        .visible(false)
        .build()?;
    // macOS：画面の大きさを、tauri ではなく AppKit で Window に合わせる（main.rs の fill_window）
    // 失敗したら、作った Window を閉じてから返す。残すと、呼んだ側がラベルを忘れたあとも見えない Window が残り、
    // Main Window を閉じてもアプリが終わらない（close_all は覚えているラベルの Window だけを閉じる）
    #[cfg(target_os = "macos")]
    if let Err(e) = crate::fill_window(app, label) {
        let _ = _window.destroy();
        return Err(e);
    }
    // 画面の読み込みが終わったら見せる（main.rs の on_page_load）。終わらなくても、少し待ったら見せる
    let (app, label) = (app.clone(), label.to_string());
    std::thread::spawn(move || {
        std::thread::sleep(SHOW_DEADLINE);
        let h = app.clone();
        let _ = app.run_on_main_thread(move || show(&h, &label));
    });
    Ok(())
}

/// Detached Window を閉じる。閉じたことは、`detached-window-closed` で Main Window の画面に届く。
/// 確かめずに閉じる（利用者が閉じるボタンで閉じるときの、Terminal tab の確認 `detached_term::on_close_requested` は通らない）。
/// タブを持っている Window なら、`on_destroyed` のとおり：Browser tab は、そのタブも閉じる。Terminal tab は、タブを閉じず、
/// Main Window に戻る（Main Window の画面は、タブが無くなったあとでこの命令を呼ぶ）。
#[tauri::command(async)]
pub fn detached_window_close(
    webview: Webview,
    app: AppHandle,
    label: String,
) -> Result<(), String> {
    from_main(&webview)?;
    window(&app, &label)?.destroy().map_err(|e| e.to_string())
}

/// Detached Window を前に出す。
#[tauri::command(async)]
pub fn detached_window_focus(
    webview: Webview,
    app: AppHandle,
    label: String,
) -> Result<(), String> {
    from_main(&webview)?;
    let w = window(&app, &label)?;
    let _ = w.unminimize();
    let _ = w.show();
    w.set_focus().map_err(|e| e.to_string())
}

/// Detached Window の画面が、Main Window の画面に頼む（タブを Main Window へ戻す・ワークスペースやタブを切り替える）。
/// 頼める操作は `REQUESTS` のどれかだけで、引数は無い。殻は、呼んだ Window のラベル（殻が付ける。画面の言い分ではない）と操作を
/// `detached-request` で Main Window の画面に知らせ、Main Window を前に出す。どのタブが戻るかは、Main Window の画面が、ラベルから決める。
#[tauri::command(async)]
pub fn detached_request(webview: Webview, app: AppHandle, op: String) -> Result<(), String> {
    let label = from_detached(&webview)?;
    request(&app, &label, &op)
}

fn request(app: &AppHandle, label: &str, op: &str) -> Result<(), String> {
    if !REQUESTS.contains(&op) {
        return Err(format!("unknown request: {op:?}"));
    }
    // 持っているタブが無い Window（まだ移っていない・もう戻した）の頼みは、行き違いなので断る
    if !app
        .try_state::<DetachedWindows>()
        .is_some_and(|d| d.held(label).is_some())
    {
        return Err("the detached window has no tab".into());
    }
    app.emit_to(
        MAIN,
        EVENT_REQUEST,
        serde_json::json!({ "label": label, "op": op }),
    )
    .map_err(|e| e.to_string())?;
    let w = app.get_window(MAIN).ok_or("no main window")?;
    let _ = w.unminimize();
    let _ = w.show();
    w.set_focus().map_err(|e| e.to_string())
}

/// Main Window を前に出す。Detached Window にあるタブのために、Main Window の画面が人に聞く Dialog を出したとき
/// （Detached Window の Database tab で実行した SQL のパスワード。#611）に、Main Window の画面が呼ぶ。
#[tauri::command(async)]
pub fn main_window_focus(webview: Webview, app: AppHandle) -> Result<(), String> {
    from_main(&webview)?;
    let w = app.get_window(MAIN).ok_or("no main window")?;
    let _ = w.unminimize();
    let _ = w.show();
    w.set_focus().map_err(|e| e.to_string())
}

/// Window `label` に持っているタブを手放させてから、その Window を閉じる（タブは閉じない。タブを Main Window へ戻した・
/// タブだけを先に閉じたときに使う）。手放してから閉じるので、`on_destroyed` はタブを閉じない。
pub(crate) fn release_and_close(app: &AppHandle, label: &str) {
    if let Some(state) = app.try_state::<DetachedWindows>() {
        state.release(label);
    }
    if let Ok(w) = window(app, label) {
        let _ = w.destroy();
    }
}

/// Window `label` が閉じた（main.rs の `WindowEvent::Destroyed`）。Detached Window なら、忘れて Main Window の画面に知らせる。
/// タブを持ったまま閉じたなら、そのタブも閉じる（Window が閉じると、そこに置いたページも壊れる）。
pub fn on_destroyed(app: &AppHandle, label: &str) {
    let Some(state) = app.try_state::<DetachedWindows>() else {
        return;
    };
    let Some(held) = state.forget(label) else {
        return;
    };
    crate::browser_frame::forget_screen(app, label);
    match held {
        Some(Held::Browser(tab)) => crate::browser::on_holder_destroyed(app, &tab),
        Some(Held::Terminal { machine, workspace }) => {
            crate::detached_term::on_holder_destroyed(app, label, &machine, &workspace)
        }
        Some(Held::Database(tab)) => crate::detached_db::on_holder_destroyed(app, &tab),
        None => {}
    }
    let _ = app.emit_to(MAIN, EVENT_CLOSED, label);
}

/// 全部閉じる（Main Window が閉じたとき）。
pub fn close_all(app: &AppHandle) {
    let Some(state) = app.try_state::<DetachedWindows>() else {
        return;
    };
    for label in state.labels() {
        if let Some(w) = app.get_window(&label) {
            let _ = w.destroy();
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn labels_are_made_here_and_never_reused() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        let b = d.reserve();
        assert_eq!(a, "detached-1");
        assert_eq!(b, "detached-2");
        assert_eq!(d.labels(), [a.clone(), b.clone()]);
        assert_eq!(d.forget(&a), Some(None));
        assert_eq!(d.forget(&a), None);
        assert!(!d.contains(&a));
        assert!(d.contains(&b));
        // 閉じた Window の番号は使い回さない（閉じた Window 宛ての遅れた命令が、新しい Window に当たらない）
        assert_eq!(d.reserve(), "detached-3");
    }

    /// 内蔵ブラウザのタブ（子の webview）のラベルと取り違えない：どちらも、相手の始まりで始まらない。
    #[test]
    fn labels_never_look_like_a_browser_tab() {
        let tab = crate::browser::label("");
        assert!(!LABEL_PREFIX.starts_with(&tab));
        assert!(!tab.starts_with(LABEL_PREFIX));
        assert_ne!(LABEL_PREFIX, MAIN);
        assert!(!crate::clipboard_popup::LABEL.starts_with(LABEL_PREFIX));
    }

    fn browser(tab: &str) -> Held {
        Held::Browser(tab.to_string())
    }

    /// 移動であって複製ではない：Window が持てるタブは 1 つで、1 つのタブを持てる Window も 1 つ。
    #[test]
    fn a_window_holds_one_tab_and_a_tab_is_in_one_window() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        let b = d.reserve();
        assert_eq!(d.held(&a), None);
        assert_eq!(d.holder(&browser("t1")), None);
        d.hold(&a, browser("t1")).unwrap();
        assert_eq!(d.held(&a), Some(browser("t1")));
        assert_eq!(d.holder(&browser("t1")), Some(a.clone()));
        // もう持っている Window に、別のタブは持たせない
        assert!(d.hold(&a, browser("t2")).is_err());
        // もう持たれているタブを、別の Window に持たせない
        assert!(d.hold(&b, browser("t1")).is_err());
        assert_eq!(d.held(&b), None);
        // 殻が作っていないラベルには持たせない
        assert!(d.hold("detached-999", browser("t2")).is_err());
        assert_eq!(d.holder(&browser("t2")), None);
    }

    /// Detached Window の画面が頼める操作は、決まったものだけ（引数を取らない。Window を閉じる・別のタブを動かす操作は無い）。
    #[test]
    fn a_detached_window_can_only_make_the_listed_requests() {
        assert_eq!(REQUESTS, ["attach", "workspace", "tab", "newTab"]);
        for op in REQUESTS {
            assert!(op.chars().all(|c| c.is_ascii_alphabetic()), "{op}");
        }
    }

    #[test]
    fn a_released_tab_can_be_held_again() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        let b = d.reserve();
        d.hold(&a, browser("t1")).unwrap();
        // 手放しても、Window は覚えたまま（閉じるまで、その画面からの命令の検査は通る）
        assert_eq!(d.release(&a), Some(browser("t1")));
        assert_eq!(d.release(&a), None);
        assert!(d.contains(&a));
        assert_eq!(d.holder(&browser("t1")), None);
        d.hold(&b, browser("t1")).unwrap();
        assert_eq!(d.holder(&browser("t1")), Some(b));
    }

    /// 開き直した Window の印（見せるときにキーを取らない。#616）は、1 回だけ見え、忘れた Window には残らない。
    #[test]
    fn the_restored_mark_is_taken_once() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        let b = d.reserve();
        d.mark_restored(&a);
        d.mark_restored(&b);
        assert!(d.take_restored(&a));
        assert!(!d.take_restored(&a));
        d.forget(&b);
        assert!(!d.take_restored(&b));
    }

    /// Window を忘れるとき、持っていたタブが分かる（タブを持ったまま閉じた Window は、タブも閉じる）。
    #[test]
    fn forgetting_a_window_tells_the_tab_it_had() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        d.hold(&a, browser("t1")).unwrap();
        assert_eq!(d.forget(&a), Some(Some(browser("t1"))));
        assert_eq!(d.holder(&browser("t1")), None);
        assert_eq!(d.held(&a), None);
    }
}
