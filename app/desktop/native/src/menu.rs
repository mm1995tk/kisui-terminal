//! macOS のメニューバー。Tauri 2.12.4 の `Menu::default` を写し、「閉じる」（Cmd+W）を差し替える（#111）。tauri を上げたときは、見比べる。
//! 既定との違いは 3 つ。
//! - 「閉じる」を、Window を閉じるものから、画面に任せるものに替えた（File に置く）。
//! - 既定の Window メニューの separator と「Close Window」は抜いた。残すと Cmd+W を持つ項目が 2 つになり、既定の「閉じる」が Window を閉じてしまう。
//! - About に copyright と authors を渡していない（kisui-terminal は設定していない）。
//!
//! PDF の欄は iframe で、欄の中を押すとキーが PDF の表示に取られ、親の画面の `keydown` に届かない。
//! そのまま Cmd+W を押すと、既定メニューの「閉じる」が動いて、アプリの Window が閉じてしまう。
//! 差し替えた「閉じる」は Window を閉じず、画面（`close-request` のイベント）に任せる。
//! 今の欄を閉じるか、Window を閉じるかは画面が決める（`app/desktop/src/features/commands/gui_keys.ts` の `closeTarget`）。

use tauri::{AppHandle, Emitter, Manager, Runtime};

use crate::caller::{Caller, MAIN};
use crate::detached_window::is_detached;

/// 差し替えた「閉じる」のメニューの id。
pub const CLOSE_ID: &str = "kisui-close";
/// 画面へ送るイベント名（`app/desktop/src/views/main_window/keys.ts` が受ける）。
pub const CLOSE_EVENT: &str = "close-request";

/// 既定のメニューの「閉じる」を差し替えたメニューを付ける（macOS だけ）。
#[cfg(target_os = "macos")]
pub fn install<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<()> {
    use tauri::menu::{
        AboutMetadata, Menu, MenuItem, PredefinedMenuItem, Submenu, HELP_SUBMENU_ID,
        WINDOW_SUBMENU_ID,
    };

    let info = app.package_info();
    let about = AboutMetadata {
        name: Some(info.name.clone()),
        version: Some(info.version.to_string()),
        ..Default::default()
    };
    let close = MenuItem::with_id(app, CLOSE_ID, "Close", true, Some("CmdOrCtrl+W"))?;
    let menu = Menu::with_items(
        app,
        &[
            &Submenu::with_items(
                app,
                info.name.clone(),
                true,
                &[
                    &PredefinedMenuItem::about(app, None, Some(about))?,
                    &PredefinedMenuItem::separator(app)?,
                    &PredefinedMenuItem::services(app, None)?,
                    &PredefinedMenuItem::separator(app)?,
                    &PredefinedMenuItem::hide(app, None)?,
                    &PredefinedMenuItem::hide_others(app, None)?,
                    &PredefinedMenuItem::separator(app)?,
                    &PredefinedMenuItem::quit(app, None)?,
                ],
            )?,
            &Submenu::with_items(app, "File", true, &[&close])?,
            &Submenu::with_items(
                app,
                "Edit",
                true,
                &[
                    &PredefinedMenuItem::undo(app, None)?,
                    &PredefinedMenuItem::redo(app, None)?,
                    &PredefinedMenuItem::separator(app)?,
                    &PredefinedMenuItem::cut(app, None)?,
                    &PredefinedMenuItem::copy(app, None)?,
                    &PredefinedMenuItem::paste(app, None)?,
                    &PredefinedMenuItem::select_all(app, None)?,
                ],
            )?,
            &Submenu::with_items(
                app,
                "View",
                true,
                &[&PredefinedMenuItem::fullscreen(app, None)?],
            )?,
            &Submenu::with_id_and_items(
                app,
                WINDOW_SUBMENU_ID,
                "Window",
                true,
                &[
                    &PredefinedMenuItem::minimize(app, None)?,
                    &PredefinedMenuItem::maximize(app, None)?,
                ],
            )?,
            &Submenu::with_id_and_items(app, HELP_SUBMENU_ID, "Help", true, &[])?,
        ],
    )?;
    app.set_menu(menu)?;
    Ok(())
}

/// 差し替えた「閉じる」が選ばれたときに、することの種類。
#[derive(Debug, PartialEq, Eq)]
enum CloseAction {
    /// Main Window の画面に任せる（`close-request`）
    AskMain,
    /// その Detached Window の画面に任せる（`detached-window-close-pane`。キーを向けているペインを閉じる）
    AskDetached,
    /// 何もしない
    Nothing,
    /// その Window を閉じる
    CloseWindow,
}

/// フォーカスのある Window（`focused` はそのラベル。無ければ None）で「閉じる」が選ばれたときに、すること。
/// - Main Window（と、フォーカスのある Window が分からないとき）：画面に任せる。
/// - Detached Window：Window を丸ごと閉じない（閉じるとタブも閉じる。何を閉じるかは、移すタブの種類ごとに決める。#606）。
///   Main Window の画面にも送らない（送ると、見えていない Main Window のペインが閉じる）。
///   Terminal tab を持つ Window と、種類の違う Pane を並べた Window（`has_panes`）は、その Window の画面に任せる（キーを向けているペインを閉じる。
///   Main Window の Cmd+W と同じ。#609）。ほかは何もしない。
/// - ほかの Window（クリップボードの履歴の Window）：その Window を閉じる。
fn close_action(
    focused: Option<&str>,
    is_detached: impl FnOnce(&str) -> bool,
    has_panes: impl FnOnce(&str) -> bool,
) -> CloseAction {
    match focused {
        None => CloseAction::AskMain,
        Some(l) => match Caller::of(l, is_detached) {
            Caller::Main => CloseAction::AskMain,
            Caller::Detached if has_panes(l) => CloseAction::AskDetached,
            Caller::Detached => CloseAction::Nothing,
            Caller::Other => CloseAction::CloseWindow,
        },
    }
}

/// 差し替えた「閉じる」が選ばれたとき（することは `close_action`）。
pub fn on_close<R: Runtime>(app: &AppHandle<R>) {
    // `webview_windows` ではなく `windows` で探す。Browser tab のページ（子の webview）を置いた Window は、
    // `webview_windows` に出てこない（webview が 1 つだけの Window しか返さない）。出てこないと、Browser tab を置いた
    // Detached Window での「閉じる」が、フォーカスのある Window が分からないものとして Main Window の画面に送られる（#608）
    let focused = app
        .windows()
        .into_values()
        .find(|w| w.is_focused().unwrap_or(false));
    let action = close_action(
        focused.as_ref().map(|w| w.label()),
        |l| is_detached(app, l),
        |l| crate::detached_term::has_panes(app, l),
    );
    match action {
        CloseAction::AskMain => {
            let _ = app.emit_to(MAIN, CLOSE_EVENT, ());
        }
        CloseAction::AskDetached => {
            if let Some(w) = focused {
                let _ = app.emit_to(w.label(), crate::detached_term::EVENT_CLOSE_PANE, ());
            }
        }
        CloseAction::Nothing => {}
        CloseAction::CloseWindow => {
            if let Some(w) = focused {
                let _ = w.close();
            }
        }
    }
}

/// Window を閉じる（画面が、欄ではなく Window を閉じると決めたとき）。
#[tauri::command]
pub fn window_close(webview: tauri::Webview, window: tauri::WebviewWindow) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    let _ = window.close();
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::detached_window::DetachedWindows;

    #[test]
    fn close_is_left_to_the_main_window_screen() {
        assert_eq!(
            close_action(Some("main"), |_| false, |_| false),
            CloseAction::AskMain
        );
        assert_eq!(
            close_action(None, |_| false, |_| false),
            CloseAction::AskMain
        );
    }

    /// Detached Window で Cmd+W を押しても、Window を丸ごと閉じない。Main Window のペインも閉じない。
    #[test]
    fn close_does_not_close_a_detached_window() {
        let d = DetachedWindows::default();
        let label = d.reserve();
        assert_eq!(
            close_action(Some(&label), |l| d.contains(l), |_| false),
            CloseAction::Nothing
        );
    }

    /// Terminal tab を持つ Detached Window で Cmd+W を押したら、その Window の画面に任せる（ペインを閉じる）。
    /// Main Window の画面には送らない。
    #[test]
    fn close_in_a_detached_window_with_a_terminal_tab_is_left_to_its_screen() {
        let d = DetachedWindows::default();
        let label = d.reserve();
        d.hold(
            &label,
            crate::detached_window::Held::Terminal {
                machine: "local".into(),
                workspace: "w1".into(),
            },
        )
        .unwrap();
        let has_panes = |l: &str| crate::detached_term::can_close_pane(&d.held(l));
        assert_eq!(
            close_action(Some(&label), |l| d.contains(l), has_panes),
            CloseAction::AskDetached
        );
    }

    /// 種類の違う Pane を並べた Window も同じ（#753）。Database tab だけの Window では、何もしない。
    #[test]
    fn close_in_a_detached_window_with_mixed_panes_is_left_to_its_screen() {
        use crate::detached_window::Held;
        let d = DetachedWindows::default();
        let label = d.reserve();
        let has_panes = |l: &str| crate::detached_term::can_close_pane(&d.held(l));
        d.hold(&label, Held::Database("d1".into())).unwrap();
        assert_eq!(
            close_action(Some(&label), |l| d.contains(l), has_panes),
            CloseAction::Nothing
        );
        d.hold(&label, Held::Browser("t1".into())).unwrap();
        assert_eq!(
            close_action(Some(&label), |l| d.contains(l), has_panes),
            CloseAction::AskDetached
        );
    }

    #[test]
    fn close_closes_the_other_windows() {
        let d = DetachedWindows::default();
        d.reserve();
        assert_eq!(
            close_action(
                Some(crate::clipboard_popup::LABEL),
                |l| d.contains(l),
                |_| false
            ),
            CloseAction::CloseWindow
        );
    }
}
