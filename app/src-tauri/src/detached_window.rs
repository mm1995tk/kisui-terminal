//! Detached Window：Main Window から移したタブを 1 つ表示する、別の Window（#606）。設計は docs/design/detached-window.md。
//!
//! ここにあるのは土台だけ：Window を作る・閉じる・前に出す命令と、殻が作ったラベルの集合。タブを実際に移すのは、
//! タブの種類ごとの変更で足す。利用者に見える操作はまだ無く、命令は Main Window の画面からだけ呼べる
//! （`kisui` コマンド＝`window.run` の受け持ちには足さない。ペインのプログラムから Window を開けないようにするため）。
//!
//! - 中身は Main Window と同じ画面（index.html）。画面側は Window のラベルを見て、Detached Window の画面
//!   （app/src/ui/detached-window/page.tsx）を出す。
//! - ラベルは殻が作る（`detached-<番号>`）。画面から受け取った文字をラベルにしない。内蔵ブラウザのタブ（`browser-…`）と
//!   同じ始まりにしない（capabilities/detached-window.json の `detached-*` が、タブのページに当たらないように）。
//! - 命令を呼んだのが Detached Window の画面かは、ラベルの形ではなく、ここが覚えているラベルの集合で確かめる（caller.rs）。
//! - Main Window が閉じたら、全部閉じる（main.rs。残るとアプリが終わらない）。

use std::collections::BTreeSet;
use std::sync::{Mutex, MutexGuard};
use std::time::Duration;

use tauri::{
    AppHandle, Emitter, Manager, Runtime, State, Webview, WebviewUrl, WebviewWindow,
    WebviewWindowBuilder,
};

use crate::caller::{from_main, MAIN};

/// ラベルの始まり（画面側の app/src/features/workspaces/detachedWindow.ts・capabilities/detached-window.json と同じ）。
pub(crate) const LABEL_PREFIX: &str = "detached-";
/// Detached Window が閉じたことを、Main Window の画面に知らせるイベント。中身は閉じた Window のラベル。
const EVENT_CLOSED: &str = "detached-window-closed";
/// 作るときの大きさ（論理ピクセル）。
const WIDTH: f64 = 1000.0;
const HEIGHT: f64 = 700.0;
/// 地の色（tauri.conf.json の Main Window と同じ。画面が描くまでの間に見える）。
const BACKGROUND: tauri::window::Color = tauri::window::Color(0x0d, 0x11, 0x17, 0xff);
/// 画面の読み込みが終わらなくても Window を出すまでの時間（main.rs の SHOW_MAIN_WINDOW_DEADLINE と同じ考え）。
const SHOW_DEADLINE: Duration = Duration::from_secs(3);

/// 殻が作って、まだ閉じていない Detached Window のラベル。
#[derive(Default)]
pub struct DetachedWindows {
    inner: Mutex<Inner>,
}

#[derive(Default)]
struct Inner {
    /// 次に作るラベルの番号（使い回さない）
    next: u64,
    labels: BTreeSet<String>,
}

impl DetachedWindows {
    fn lock(&self) -> MutexGuard<'_, Inner> {
        self.inner.lock().unwrap_or_else(|e| e.into_inner())
    }

    /// 新しいラベルを作って覚える。
    pub(crate) fn reserve(&self) -> String {
        let mut inner = self.lock();
        inner.next += 1;
        let label = format!("{LABEL_PREFIX}{}", inner.next);
        inner.labels.insert(label.clone());
        label
    }

    /// ラベルを忘れる（Window が閉じた・作れなかった）。覚えていたら true。
    pub(crate) fn forget(&self, label: &str) -> bool {
        self.lock().labels.remove(label)
    }

    /// 殻が作って、まだ閉じていない Detached Window のラベルか。
    pub(crate) fn contains(&self, label: &str) -> bool {
        self.lock().labels.contains(label)
    }

    /// 覚えているラベル。
    pub(crate) fn labels(&self) -> Vec<String> {
        self.lock().labels.iter().cloned().collect()
    }
}

/// `label` が、殻が作ってまだ閉じていない Detached Window のラベルか（caller.rs の検査と、menu.rs の「閉じる」が使う）。
pub(crate) fn is_detached<R: Runtime>(app: &AppHandle<R>, label: &str) -> bool {
    app.try_state::<DetachedWindows>()
        .is_some_and(|d| d.contains(label))
}

/// 覚えているラベルの Window。画面から受け取ったラベルは、これで確かめてから使う（ほかの Window を指させない）。
fn window(app: &AppHandle, label: &str) -> Result<WebviewWindow, String> {
    if !is_detached(app, label) {
        return Err(format!("no detached window: {label:?}"));
    }
    app.get_webview_window(label)
        .ok_or_else(|| format!("no detached window: {label:?}"))
}

/// Window を見せる（作った時点では見えない。見えた状態で作ると、画面が最初に描くまで白く光る。#594）。
pub(crate) fn show(app: &AppHandle, label: &str) {
    if let Ok(w) = window(app, label) {
        if !w.is_visible().unwrap_or(false) {
            let _ = w.show();
            let _ = w.set_focus();
        }
    }
}

/// Detached Window を 1 つ作り、ラベルを返す。空の画面が出る。
/// メインスレッドの外で動かす（Window を作るのはメインスレッドで、そこで待つと止まる OS がある）。
#[tauri::command(async)]
pub fn detached_window_open(
    webview: Webview,
    app: AppHandle,
    state: State<DetachedWindows>,
) -> Result<String, String> {
    from_main(&webview)?;
    // 画面が動き出す前に覚える（画面は起動のときに `ui_language` を呼び、そこでラベルを確かめる）
    let label = state.reserve();
    if let Err(e) = create(&app, &label) {
        state.forget(&label);
        return Err(e.to_string());
    }
    Ok(label)
}

fn create(app: &AppHandle, label: &str) -> tauri::Result<()> {
    // 題名は Main Window と同じにする（nightly の版は名前が違う）
    let title = app
        .get_webview_window(MAIN)
        .and_then(|w| w.title().ok())
        .unwrap_or_else(|| app.package_info().name.clone());
    let _window = WebviewWindowBuilder::new(app, label, WebviewUrl::App("index.html".into()))
        .title(title)
        .inner_size(WIDTH, HEIGHT)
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

/// Window `label` が閉じた（main.rs の `WindowEvent::Destroyed`）。Detached Window なら、忘れて Main Window の画面に知らせる。
pub fn on_destroyed(app: &AppHandle, label: &str) {
    let Some(state) = app.try_state::<DetachedWindows>() else {
        return;
    };
    if state.forget(label) {
        let _ = app.emit_to(MAIN, EVENT_CLOSED, label);
    }
}

/// 全部閉じる（Main Window が閉じたとき）。
pub fn close_all(app: &AppHandle) {
    let Some(state) = app.try_state::<DetachedWindows>() else {
        return;
    };
    for label in state.labels() {
        if let Some(w) = app.get_webview_window(&label) {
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
        assert!(d.forget(&a));
        assert!(!d.forget(&a));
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
}
