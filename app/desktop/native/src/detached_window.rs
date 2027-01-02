//! Detached Window：Main Window から移したタブを 1 つ表示する、別の Window（#606）。設計は docs/design/detached-window.md。
//! 1 つの Tab に、種類やマシンの違う Pane を並べているとき（#753。docs/design/panes.md）は、並べた中身（ターミナルのタブ・ブラウザの
//! タブ・DB のタブ）を、1 つの Window が全部持つ。
//!
//! ここにあるのは、Window を作る・閉じる・前に出す命令と、native 側が作ったラベルの集合と、それぞれの Window が今持っているタブ。
//! タブを実際に移すのは、タブの種類ごとの命令（Browser tab は browser.rs の `browser_detach`・`browser_attach`。#608。
//! Terminal tab は detached_term.rs の `term_detach`・`term_attach`。#609。Database tab は detached_db.rs の `db_detach`・`db_attach`。#611）。
//! 利用者に見える操作はまだ無く、命令は Main Window の画面からだけ呼べる
//! （`kisui` コマンド＝`window.run` の受け持ちには足さない。ペインのプログラムから Window を開けないようにするため）。
//!
//! - 中身は Main Window と同じ画面（index.html）。画面側は Window のラベルを見て、Detached Window の画面
//!   （app/desktop/src/views/detached_window/page.tsx）を出す。
//! - ラベルは native 側が作る（`detached-<番号>`）。画面から受け取った文字をラベルにしない。内蔵ブラウザのタブ（`browser-…`）と
//!   同じ始まりにしない（capabilities/detached-window.json の `detached-*` が、タブのページに当たらないように）。
//! - 命令を呼んだのが Detached Window の画面かは、ラベルの形ではなく、ここが覚えているラベルの集合で確かめる（caller.rs）。
//! - Window が今持っているタブ（`Held` の並び）も、ここが覚える。Detached Window の画面からの命令は、呼んだ Window が持っている
//!   タブにだけ働き（画面がタブを指しても、持っていなければ断る）、ページからの知らせのうちキーは、そのタブを持っている Window の画面にだけ送る（#608）。
//! - Window は `get_window` で探す。Browser tab のページ（子の webview）を置いた Window は、tauri の `get_webview_window`
//!   では見つからない（webview が 1 つだけの Window しか返さない）。
//! - Main Window が閉じたら、全部閉じる（main.rs。残るとアプリが終わらない）。

use std::collections::BTreeMap;
use std::sync::{Mutex, MutexGuard, OnceLock};
use std::time::Duration;

use tauri::{
    AppHandle, Emitter, LogicalPosition, Manager, Runtime, Webview, WebviewUrl,
    WebviewWindowBuilder, Window,
};

use crate::caller::{from_detached, from_main, MAIN};
use crate::detached_place::{Place, SavedTab};

/// ラベルの始まり（画面側の app/desktop/src/features/workspaces/detached_window.ts・capabilities/detached-window.json と同じ）。
pub const LABEL_PREFIX: &str = "detached-";
/// Detached Window が閉じたことを、Main Window の画面に知らせるイベント。中身は閉じた Window のラベル。
const EVENT_CLOSED: &str = "detached-window-closed";
/// Detached Window の画面が、Main Window の画面に頼んだこと（`detached_request`）を知らせるイベント。中身は `{label, op}`。
const EVENT_REQUEST: &str = "detached-request";
/// 利用者が、種類の違う Pane を並べた Window を閉じようとしたことを、`EVENT_REQUEST` で知らせるときの `op`（画面からは頼めない）。
const CLOSE_OP: &str = "close";
/// 開き直した Window を見せ終えて、その画面がキーを受けられるようになったことを、Main Window の画面に知らせる名前（`restored`）。
/// これも画面からは頼めない
const READY_OP: &str = "ready";
/// Detached Window の画面が頼める操作（`detached_request` の `op`）。引数は取らない：どのタブについてかは、頼んだ Window が持っている
/// タブで決まる（画面から相手のタブを受け取らない）。
/// - `attach`：このタブを Main Window へ戻す（Detached Window は閉じる）。
/// - `workspace`・`tab`：Workspace switcher を、Main Window で開く（Detached Window でワークスペースやタブを切り替える操作）。
/// - `newTab`：Main Window に、空のタブを作る。
const REQUESTS: &[&str] = &["attach", "workspace", "tab", "newTab"];
/// 作るときの大きさ（論理ピクセル）。
const WIDTH: f64 = 1000.0;
const HEIGHT: f64 = 700.0;
/// 地の色（tauri.conf.json の Main Window と同じ。画面が描くまでの間に見える）。
#[cfg(not(target_os = "macos"))]
const BACKGROUND: tauri::window::Color = tauri::window::Color(0x0d, 0x11, 0x17, 0xff);
/// 画面の読み込みが終わらなくても Window を出すまでの時間（main.rs の SHOW_MAIN_WINDOW_DEADLINE と同じ考え）。
const SHOW_DEADLINE: Duration = Duration::from_secs(3);
/// 開き直した Window を見せてから、その画面がキーを受けられると知らせてこなくても、受けられることにするまでの時間
/// （つながらないマシンのターミナル・ほかの Window に隠れて、画面が描くのを止められた Window）。
const READY_DEADLINE: Duration = Duration::from_secs(1);

/// Detached Window が今持っているタブ。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Held {
    /// Browser tab（中身はタブの id。browser.rs）
    Browser(String),
    /// Terminal tab（マシンと、そのマシンの `kisui serve` のワークスペースの id。Main Window の画面が決めた文字で、
    /// native 側は中身を見ない。detached_term.rs。#609）
    Terminal { machine: String, workspace: String },
    /// Database tab（中身はタブの id。Main Window の画面が決めた文字で、native 側は中身を見ない。detached_db.rs。#611）
    Database(String),
}

/// native 側が作って、まだ閉じていない Detached Window のラベルと、それぞれが今持っているタブ。
#[derive(Default)]
pub struct DetachedWindows {
    inner: Mutex<Inner>,
    /// Window が持つタブが変わった・タブを持った Window を忘れたときに呼ぶもの（位置と大きさを書く。detached_place.rs。#616）
    changed: OnceLock<Box<dyn Fn() + Send + Sync>>,
    /// タブを持ったまま Window が閉じたときに、そのタブごとに呼ぶもの（タブの種類ごとの始末は、main.rs がつなぐ）
    orphan: OnceLock<Box<OnOrphan>>,
}

/// タブを持ったまま Window が閉じたときに呼ぶもの。
type OnOrphan = dyn Fn(&AppHandle, &Held) + Send + Sync;

#[derive(Default)]
struct Inner {
    /// 次に作るラベルの番号（使い回さない）
    next: u64,
    /// ラベル → 今持っているタブ（まだ持っていなければ空。2 つ以上なのは、1 つの Tab に並べた中身）
    windows: BTreeMap<String, Vec<Held>>,
    /// 前の起動の位置と大きさで開き直した Window のうち、まだ前に出せないもの（#616）
    restored: BTreeMap<String, Restored>,
}

/// 開き直した Window が、前に出せるようになるまでの様子。見せ終えて、画面がキーを受けられるようになったら、前に出せる
/// （受けられないうちに前に出すと、そこで打ったキーがどこにも届かない）。
struct Restored {
    /// 前の起動の位置と大きさ（見せるときに位置を合わせ直す）
    place: Place,
    shown: bool,
    ready: bool,
}

/// 開き直した Window が前に出せるようになるまでに、済むこと。
#[derive(Clone, Copy)]
enum Step {
    /// 見せ終えた
    Shown,
    /// 画面が、キーを受けられるようになった
    Ready,
}

impl DetachedWindows {
    fn lock(&self) -> MutexGuard<'_, Inner> {
        self.inner.lock().unwrap_or_else(|e| e.into_inner())
    }

    /// 持つタブが変わったときに呼ぶものを決める（起動のときに 1 回。detached_place.rs）。
    pub fn on_change(&self, f: impl Fn() + Send + Sync + 'static) {
        let _ = self.changed.set(Box::new(f));
    }

    /// タブを持ったまま Window が閉じたときに呼ぶものを決める（起動のときに 1 回。main.rs）。
    pub fn on_orphan(&self, f: impl Fn(&AppHandle, &Held) + Send + Sync + 'static) {
        let _ = self.orphan.set(Box::new(f));
    }

    fn changed(&self) {
        if let Some(f) = self.changed.get() {
            f();
        }
    }

    /// 新しいラベルを作って覚える。
    pub fn reserve(&self) -> String {
        let mut inner = self.lock();
        inner.next += 1;
        let label = format!("{LABEL_PREFIX}{}", inner.next);
        inner.windows.insert(label.clone(), Vec::new());
        label
    }

    /// ラベルを忘れる（Window が閉じた・作れなかった）。覚えていたら、そのとき持っていたタブ。
    pub fn forget(&self, label: &str) -> Option<Vec<Held>> {
        let was = {
            let mut inner = self.lock();
            inner.restored.remove(label);
            inner.windows.remove(label)
        };
        if was.as_ref().is_some_and(|h| !h.is_empty()) {
            self.changed();
        }
        was
    }

    /// Window `label` を、前の起動の位置と大きさ `place` で開き直した Window として覚える（見せるときに使う）。
    fn mark_restored(&self, label: &str, place: Place) {
        let restored = Restored {
            place,
            shown: false,
            ready: false,
        };
        self.lock().restored.insert(label.to_string(), restored);
    }

    /// Window `label` が、開き直して、まだ前に出せない Window か。
    fn is_restoring(&self, label: &str) -> bool {
        self.lock().restored.contains_key(label)
    }

    /// Window `label` が、開き直してまだ前に出せない Window なら、その位置と大きさ。
    fn restored_place(&self, label: &str) -> Option<Place> {
        self.lock().restored.get(label).map(|r| r.place)
    }

    /// 開き直した Window `label` の `step` が済んだ。これで前に出せるようになったら（1 回だけ）true。
    fn pass(&self, label: &str, step: Step) -> bool {
        let mut inner = self.lock();
        let Some(r) = inner.restored.get_mut(label) else {
            return false;
        };
        match step {
            Step::Shown => r.shown = true,
            Step::Ready => r.ready = true,
        }
        if !(r.shown && r.ready) {
            return false;
        }
        inner.restored.remove(label);
        true
    }

    /// native 側が作って、まだ閉じていない Detached Window のラベルか。
    pub fn contains(&self, label: &str) -> bool {
        self.lock().windows.contains_key(label)
    }

    /// 覚えているラベル。
    pub fn labels(&self) -> Vec<String> {
        self.lock().windows.keys().cloned().collect()
    }

    /// Window `label` に、タブ `held` を持たせる。1 つのタブを持てる Window は 1 つ（同じタブを 2 つの Window に出さない）。
    /// 知らないラベル・もう持たれているタブは断る。もうタブを持っている Window に足すのは、1 つの Tab に並べた中身だけで、
    /// どれを一緒に持たせるかは Main Window の画面が決める。
    pub fn hold(&self, label: &str, held: Held) -> Result<(), String> {
        self.hold_locked(label, held)?;
        self.changed();
        Ok(())
    }

    fn hold_locked(&self, label: &str, held: Held) -> Result<(), String> {
        let mut inner = self.lock();
        if inner.windows.values().flatten().any(|h| *h == held) {
            return Err("the tab is already in a detached window".into());
        }
        match inner.windows.get_mut(label) {
            None => Err(format!("no detached window: {label:?}")),
            Some(tabs) => {
                tabs.push(held);
                Ok(())
            }
        }
    }

    /// Window `label` に、タブ `held` を手放させる（Window は覚えたまま）。持っていなければ何もしない。
    /// ほかにも持っているタブがあれば false、もう何も持っていなければ true。
    pub fn release(&self, label: &str, held: &Held) -> bool {
        let (released, empty) = {
            let mut inner = self.lock();
            let Some(tabs) = inner.windows.get_mut(label) else {
                return true;
            };
            let before = tabs.len();
            tabs.retain(|h| h != held);
            (tabs.len() != before, tabs.is_empty())
        };
        if released {
            self.changed();
        }
        empty
    }

    /// Window `label` が今持っているタブ（無ければ空）。
    pub fn held(&self, label: &str) -> Vec<Held> {
        self.lock().windows.get(label).cloned().unwrap_or_default()
    }

    /// Window `label` が、タブ `held` を今持っているか。
    pub fn holds(&self, label: &str, held: &Held) -> bool {
        self.lock()
            .windows
            .get(label)
            .is_some_and(|tabs| tabs.contains(held))
    }

    /// タブ `held` を今持っている Window のラベル。
    pub fn holder(&self, held: &Held) -> Option<String> {
        self.lock()
            .windows
            .iter()
            .find(|(_, tabs)| tabs.contains(held))
            .map(|(label, _)| label.clone())
    }
}

/// `label` が、native 側が作ってまだ閉じていない Detached Window のラベルか（caller.rs の検査と、menu.rs の「閉じる」が使う）。
pub fn is_detached<R: Runtime>(app: &AppHandle<R>, label: &str) -> bool {
    app.try_state::<DetachedWindows>()
        .is_some_and(|d| d.contains(label))
}

/// 覚えているラベルの Window。画面から受け取ったラベルは、これで確かめてから使う（ほかの Window を指させない）。
pub fn window(app: &AppHandle, label: &str) -> Result<Window, String> {
    if !is_detached(app, label) {
        return Err(format!("no detached window: {label:?}"));
    }
    app.get_window(label)
        .ok_or_else(|| format!("no detached window: {label:?}"))
}

/// Window を見せる（作った時点では見えない。見えた状態で作ると、画面が最初に描くまで白く光る。#594）。
pub fn show(app: &AppHandle, label: &str) {
    let Ok(w) = window(app, label) else {
        return;
    };
    if w.is_visible().unwrap_or(false) {
        return;
    }
    let reopened = app
        .try_state::<DetachedWindows>()
        .and_then(|d| d.restored_place(label));
    let Some(place) = reopened else {
        let _ = w.show();
        let _ = w.set_focus();
        return;
    };
    // 次の起動で開き直した Window（#616）は、自分ではキーを取らない。キーを持っていた Window（先に見せた Detached Window のこともある）を、
    // 見せたあとで前に戻す。Main Window が持っていたなら、この Window の画面がキーを受けられるようになったときに、Main Window の画面が
    // 前に出すかを決める（`restored`）
    let had_focus = app
        .windows()
        .into_values()
        .find(|o| o.is_focused().unwrap_or(false));
    // macOS は、見せるだけでキーも移す（makeKeyAndOrderFront）。一瞬でもキーが外れると、押している途中のリーダーが閉じるので、
    // 見せる間だけ、キーを受けない Window にする。ほかのアプリを使っているときは、しない（戻ってきたときに、この Window に打てる）
    let keep_keys = cfg!(target_os = "macos") && had_focus.is_some();
    if keep_keys {
        let _ = w.set_focusable(false);
    }
    let _ = w.show();
    if keep_keys {
        let _ = w.set_focusable(true);
    }
    // macOS は、下の端が画面の外に出る Window を、初めて見せるときに画面の中へ動かす。見せたあとで、覚えていた位置に合わせ直す
    if cfg!(target_os = "macos") {
        let _ = w.set_position(LogicalPosition::new(place.x, place.y));
    }
    if let Some(had) = had_focus {
        let _ = had.set_focus();
    }
    restored(app, label, Step::Shown);
    let (app, label) = (app.clone(), label.to_string());
    std::thread::spawn(move || {
        std::thread::sleep(READY_DEADLINE);
        restored(&app, &label, Step::Ready);
    });
}

/// 開き直した Window `label` の `step` が済んだ。前に出せるようになり、Main Window がキーを持っていれば、Main Window の画面に
/// 知らせる。画面は、そのときに出しているタブの Window で、キーがペインにあれば、前に出すよう頼む。
fn restored(app: &AppHandle, label: &str, step: Step) {
    let passed = app
        .try_state::<DetachedWindows>()
        .is_some_and(|d| d.pass(label, step));
    let main_has_keys = || {
        app.get_window(MAIN)
            .is_some_and(|w| w.is_focused().unwrap_or(false))
    };
    if passed && main_has_keys() {
        let ready = serde_json::json!({ "label": label, "op": READY_OP });
        let _ = app.emit_to(MAIN, EVENT_REQUEST, ready);
    }
}

/// Detached Window の画面が、キーを受けられるようになった（中身を描いて、キーを向けた）。開き直した Window でなければ、何もしない。
#[tauri::command(async)]
pub fn detached_window_ready(webview: Webview, app: AppHandle) -> Result<(), String> {
    let label = from_detached(&webview)?;
    restored(&app, &label, Step::Ready);
    Ok(())
}

/// Detached Window を 1 つ作り、ラベルを返す。空の画面が出る。
/// メインスレッドの外で動かす（Window を作るのはメインスレッドで、そこで待つと止まる OS がある）。
#[tauri::command(async)]
pub fn detached_window_open(webview: Webview, app: AppHandle) -> Result<String, String> {
    from_main(&webview)?;
    open(&app)
}

/// Detached Window を 1 つ作り、ラベルを返す（命令の中身。タブを移す命令も使う）。メインスレッドの外で呼ぶ。
pub fn open(app: &AppHandle) -> Result<String, String> {
    open_at(app, None)
}

/// タブ `held` を移す Detached Window を 1 つ作り、ラベルを返す。前の起動でそのタブが Detached Window にあったなら、
/// そのときの位置と大きさで作る（detached_place.rs。#616）。メインスレッドの外で呼ぶ。
pub fn open_for(app: &AppHandle, held: &Held) -> Result<String, String> {
    open_at(app, crate::detached_place::take(app, held))
}

/// タブ `held` を移す先の Window のラベル。`into` があればその Window（1 つの Tab に並べた中身の、2 つめからを同じ Window に入れる。
/// native 側が作ったラベルでなければ断る）、無ければ新しく作る（`open_for`）。メインスレッドの外で呼ぶ。
pub fn place_for(app: &AppHandle, held: &Held, into: Option<String>) -> Result<String, String> {
    let Some(label) = into else {
        return open_for(app, held);
    };
    window(app, &label)?;
    // 前の起動の位置と大きさは、最初の中身で Window を作るときに使ってある。覚えていたものだけを外す
    let _ = crate::detached_place::take(app, held);
    Ok(label)
}

fn open_at(app: &AppHandle, place: Option<Place>) -> Result<String, String> {
    let state = app
        .try_state::<DetachedWindows>()
        .ok_or("no detached windows")?;
    // 画面が動き出す前に覚える（画面は起動のときに `ui_language` を呼び、そこでラベルを確かめる）
    let label = state.reserve();
    if let Some(p) = place {
        state.mark_restored(&label, p);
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
    // 地も Main Window と同じ（main.rs の context）：macOS は透かし、ほかの OS は画面が出るまで暗い色
    #[cfg(target_os = "macos")]
    let builder = builder.transparent(true);
    #[cfg(not(target_os = "macos"))]
    let builder = builder.background_color(BACKGROUND);
    let _window = builder
        // Main Window と同じ（tauri.conf.json）：OS からのドロップは画面が受ける
        .disable_drag_drop_handler()
        // 内蔵ブラウザのために tauri の feature `devtools` を入れている（#205）。kisui-terminal の画面では、release では使わせない
        .devtools(cfg!(debug_assertions))
        .visible(false)
        .build()?;
    // macOS：画面の大きさを、tauri ではなく AppKit で Window に合わせる（main.rs の fill_window）
    // 失敗したら、作った Window を閉じてから返す。残すと、呼んだ側がラベルを忘れたあとも見えない Window が残り、
    // Main Window を閉じてもアプリが終わらない（close_all は覚えているラベルの Window だけを閉じる）
    #[cfg(target_os = "macos")]
    if let Err(e) = crate::webview::fill_window(app, label)
        .and_then(|()| crate::first_responder::keep_in_web_view(app, label))
    {
        let _ = _window.destroy();
        return Err(e);
    }
    // Linux：画面の上に、内蔵ブラウザのページを重ねられるようにする（page_stage.rs）。失敗したら、上と同じに片付ける
    #[cfg(target_os = "linux")]
    if let Err(e) = crate::page_frame::prepare_screen(app, label) {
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

/// Detached Window を前に出す。開き直してまだ前に出せない Window（#616）なら、何もしない：見せる前なら、読み終える前の白い画面が出て、
/// 前の位置に合わせ直せない。見せた後でも、画面がキーを受けられないうちは、打ったキーがどこにも届かない。前に出せるようになったとき
/// （`restored`）に、Main Window の画面が、前に出すかを決め直す。
#[tauri::command(async)]
pub fn detached_window_focus(
    webview: Webview,
    app: AppHandle,
    label: String,
) -> Result<(), String> {
    from_main(&webview)?;
    let w = window(&app, &label)?;
    if app
        .try_state::<DetachedWindows>()
        .is_some_and(|d| d.is_restoring(&label))
    {
        return Ok(());
    }
    let _ = w.unminimize();
    let _ = w.show();
    w.set_focus().map_err(|e| e.to_string())
}

/// Detached Window の画面が、Main Window の画面に頼む（タブを Main Window へ戻す・ワークスペースやタブを切り替える）。
/// 頼める操作は `REQUESTS` のどれかだけで、引数は無い。native 側は、呼んだ Window のラベル（native 側が付ける。画面の言い分ではない）と操作を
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
        .is_some_and(|d| !d.held(label).is_empty())
    {
        return Err("the detached window has no tab".into());
    }
    app.emit_to(
        MAIN,
        EVENT_REQUEST,
        serde_json::json!({ "label": label, "op": op }),
    )
    .map_err(|e| e.to_string())?;
    raise_main(app)
}

/// 利用者が Window `label` を閉じようとした（main.rs の `WindowEvent::CloseRequested`。Window の閉じるボタンなど）。
/// タブを 2 つ以上持つ Window（種類の違う Pane を並べた Tab。#753）なら、ここでは閉じずに true を返し（呼んだ側が閉じるのを止める）、
/// Main Window の画面に Tab を閉じるよう頼む：中身が全部閉じる。ターミナルでプログラムが動いていれば、確認の Dialog が Main Window に
/// 出るので、Main Window を前に出す。最後の中身が閉じると、この Window も閉じる（`release_and_close`）。
/// Main Window の画面に知らせを送れなかったときは false（Window は閉じる）。
pub fn on_close_requested(app: &AppHandle, label: &str) -> bool {
    let Some(state) = app.try_state::<DetachedWindows>() else {
        return false;
    };
    let held = state.held(label);
    if held.len() < 2 {
        return false;
    }
    let asked = app.emit_to(MAIN, EVENT_REQUEST, close_ask(label, &held));
    if asked.is_err() {
        return false;
    }
    if held.iter().any(|h| matches!(h, Held::Terminal { .. })) {
        let _ = raise_main(app);
    }
    true
}

/// Main Window の画面に送る、Window `label` を閉じる頼み。持っているタブの並びも付ける：Main Window の画面が覚えていない
/// （読み込み直した・マシンとの接続が切れた）ものも、画面が閉じて、この Window から外せるように。
fn close_ask(label: &str, held: &[Held]) -> serde_json::Value {
    let tabs: Vec<SavedTab> = held.iter().map(SavedTab::of).collect();
    serde_json::json!({ "label": label, "op": CLOSE_OP, "tabs": tabs })
}

/// Main Window を前に出す。
fn raise_main(app: &AppHandle) -> Result<(), String> {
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
    raise_main(&app)
}

/// Window `label` にタブ `held` を手放させる（タブは閉じない。タブを Main Window へ戻した・タブだけを先に閉じたときに使う）。
/// ほかに持っているタブが無くなったら、その Window も閉じて true を返す（手放してから閉じるので、`on_destroyed` はタブを閉じない）。
pub fn release_and_close(app: &AppHandle, label: &str, held: &Held) -> bool {
    let empty = app
        .try_state::<DetachedWindows>()
        .is_none_or(|state| state.release(label, held));
    if !empty {
        return false;
    }
    if let Ok(w) = window(app, label) {
        let _ = w.destroy();
    }
    true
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
    crate::page_frame::forget_screen(app, label);
    crate::window_ground::forget(app, label);
    if let Some(orphan) = state.orphan.get() {
        for h in &held {
            orphan(app, h);
        }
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
        assert_eq!(d.forget(&a), Some(Vec::new()));
        assert_eq!(d.forget(&a), None);
        assert!(!d.contains(&a));
        assert!(d.contains(&b));
        // 閉じた Window の番号は使い回さない（閉じた Window 宛ての遅れた命令が、新しい Window に当たらない）
        assert_eq!(d.reserve(), "detached-3");
    }

    /// 内蔵ブラウザのタブ（子の webview）のラベルと取り違えない：どちらも、相手の始まりで始まらない。
    #[test]
    fn labels_never_look_like_a_browser_tab() {
        let tab = "browser-";
        assert!(!LABEL_PREFIX.starts_with(tab));
        assert!(!tab.starts_with(LABEL_PREFIX));
        assert_ne!(LABEL_PREFIX, MAIN);
        assert!(!crate::clipboard_popup::LABEL.starts_with(LABEL_PREFIX));
    }

    fn browser(tab: &str) -> Held {
        Held::Browser(tab.to_string())
    }

    /// 移動であって複製ではない：1 つのタブを持てる Window は 1 つ。1 つの Window は、並べた中身を 2 つ以上持てる。
    #[test]
    fn a_tab_is_in_one_window() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        let b = d.reserve();
        assert!(d.held(&a).is_empty());
        assert_eq!(d.holder(&browser("t1")), None);
        d.hold(&a, browser("t1")).unwrap();
        assert_eq!(d.held(&a), [browser("t1")]);
        assert_eq!(d.holder(&browser("t1")), Some(a.clone()));
        // もう持たれているタブを、別の Window にも、同じ Window にも持たせない
        assert!(d.hold(&b, browser("t1")).is_err());
        assert!(d.hold(&a, browser("t1")).is_err());
        assert!(d.held(&b).is_empty());
        // native 側が作っていないラベルには持たせない
        assert!(d.hold("detached-999", browser("t2")).is_err());
        assert_eq!(d.holder(&browser("t2")), None);
        // 並べた中身は、同じ Window が持つ
        let db = Held::Database("d1".into());
        d.hold(&a, db.clone()).unwrap();
        assert_eq!(d.held(&a), [browser("t1"), db.clone()]);
        assert_eq!(d.holder(&db), Some(a.clone()));
        assert!(d.holds(&a, &db));
        assert!(!d.holds(&b, &db));
    }

    /// Detached Window の画面が頼める操作は、決まったものだけ（引数を取らない。Window を閉じる・別のタブを動かす操作は無い）。
    #[test]
    fn a_detached_window_can_only_make_the_listed_requests() {
        assert_eq!(REQUESTS, ["attach", "workspace", "tab", "newTab"]);
        assert!(!REQUESTS.contains(&CLOSE_OP));
        assert!(!REQUESTS.contains(&READY_OP));
        for op in REQUESTS {
            assert!(op.chars().all(|c| c.is_ascii_alphabetic()), "{op}");
        }
    }

    /// 閉じる頼みには、Window が持っているタブが全部、画面の SavedTab の形で付く。
    #[test]
    fn the_close_request_lists_the_tabs_of_the_window() {
        let held = [
            browser("t1"),
            Held::Terminal {
                machine: "@local".into(),
                workspace: "w1".into(),
            },
            Held::Database("d1".into()),
        ];
        assert_eq!(
            close_ask("detached-1", &held),
            serde_json::json!({
                "label": "detached-1",
                "op": "close",
                "tabs": [
                    { "kind": "browser", "id": "t1" },
                    { "kind": "term", "machine": "@local", "workspace": "w1" },
                    { "kind": "db", "id": "d1" },
                ],
            })
        );
    }

    #[test]
    fn a_released_tab_can_be_held_again() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        let b = d.reserve();
        d.hold(&a, browser("t1")).unwrap();
        d.hold(&a, browser("t2")).unwrap();
        // ほかの中身が残っている間は、Window は空でない
        assert!(!d.release(&a, &browser("t2")));
        assert_eq!(d.held(&a), [browser("t1")]);
        // 手放しても、Window は覚えたまま（閉じるまで、その画面からの命令の検査は通る）
        assert!(d.release(&a, &browser("t1")));
        assert!(d.release(&a, &browser("t1")));
        assert!(d.contains(&a));
        assert_eq!(d.holder(&browser("t1")), None);
        d.hold(&b, browser("t1")).unwrap();
        assert_eq!(d.holder(&browser("t1")), Some(b));
    }

    /// 開き直した Window（#616）は、見せ終えて、画面がキーを受けられるようになったら（どちらが先でも）、1 回だけ前に出せるようになる。
    #[test]
    fn a_restored_window_can_come_forward_once_it_is_shown_and_ready() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        let b = d.reserve();
        let place = Place {
            x: 10.0,
            y: 20.0,
            width: 700.0,
            height: 500.0,
        };
        d.mark_restored(&a, place);
        d.mark_restored(&b, place);
        assert!(d.is_restoring(&a));
        assert_eq!(d.restored_place(&a), Some(place));
        assert!(!d.pass(&a, Step::Shown));
        assert!(d.is_restoring(&a));
        assert!(d.pass(&a, Step::Ready));
        assert!(!d.is_restoring(&a));
        // 知らせてこなかったときのための待ちが、あとから終わっても、もう一度は起きない
        assert!(!d.pass(&a, Step::Ready));
        assert!(!d.pass(&b, Step::Ready));
        assert!(d.pass(&b, Step::Shown));
        // 忘れた Window・開き直したのではない Window では、起きない
        let c = d.reserve();
        d.mark_restored(&c, place);
        d.forget(&c);
        assert!(!d.pass(&c, Step::Shown));
        assert!(!d.pass(&c, Step::Ready));
        assert_eq!(d.restored_place(&c), None);
    }

    /// Window を忘れるとき、持っていたタブが分かる（タブを持ったまま閉じた Window は、タブも閉じる）。
    #[test]
    fn forgetting_a_window_tells_the_tab_it_had() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        d.hold(&a, browser("t1")).unwrap();
        assert_eq!(d.forget(&a), Some(vec![browser("t1")]));
        assert_eq!(d.holder(&browser("t1")), None);
        assert!(d.held(&a).is_empty());
    }
}
