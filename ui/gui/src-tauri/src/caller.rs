//! 命令（`#[tauri::command]`）を呼んだ webview が、どの画面かの検査。設計は docs/design/detached-window.md。
//!
//! kisui-terminal の webview は 4 種類ある。
//! - Main Window の画面（ラベル `main`）。ワークスペースとタブの状態と、`kisui serve` への接続を持つ。
//! - Detached Window の画面（detached_window.rs。ラベルは殻が作る）。タブを 1 つ表示する。
//! - クリップボードの履歴の Window の画面（clipboard_popup.rs）。
//! - 内蔵ブラウザのタブのページ（browser.rs。子の webview。ラベルは `browser-…`）。外のページなので、何も許さない。
//!
//! 検査は 4 つ。どの命令も、どれか（履歴の Window だけの命令は clipboard_popup.rs の `from_popup`）で確かめる。
//! - `from_main`：Main Window の画面だけ。既定はこちら。
//! - `from_app_screen`：Main Window と Detached Window の画面。Detached Window で要る命令だけに使う
//!   （どれかは、下のテスト `every_command_checks_its_caller` の表にある）。
//! - `from_ground_screen`：上の 2 つに、履歴の Window の画面を足したもの。地が透けるかを聞く命令（`window_ground`）だけに使う。
//! - `from_detached`：Detached Window の画面だけ。その Window が今持っているタブについての命令に使う。呼んだ Window の
//!   ラベルを返すので、命令はそのラベルから相手のタブを決める（画面からタブの id を受け取らない。#608・#609・#611）。
//!
//! Detached Window かどうかは、ラベルの形ではなく、殻が作って覚えているラベルの集合（`DetachedWindows`）で確かめる。
//! 内蔵ブラウザのタブを Detached Window に置いても、その子の webview のラベルは `browser-…` のままで、集合に無いので断る。

use tauri::{Manager, Webview};

use crate::detached_window::is_detached;

/// Main Window と、その画面（webview）のラベル（tauri.conf.json の既定）。
pub(crate) const MAIN: &str = "main";

/// 命令を呼んだ webview の種類。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Caller {
    /// Main Window の画面
    Main,
    /// Detached Window の画面
    Detached,
    /// そのほか（内蔵ブラウザのタブのページ・履歴の Window など）
    Other,
}

impl Caller {
    /// ラベル `label` の webview の種類。`is_detached` は、殻が作って覚えている Detached Window のラベルか。
    pub(crate) fn of(label: &str, is_detached: impl FnOnce(&str) -> bool) -> Self {
        if label == MAIN {
            Caller::Main
        } else if is_detached(label) {
            Caller::Detached
        } else {
            Caller::Other
        }
    }

    /// Main Window の画面だけを通す。
    pub(crate) fn main_only(self) -> Result<(), String> {
        match self {
            Caller::Main => Ok(()),
            _ => Err("not allowed".into()),
        }
    }

    /// Main Window と Detached Window の画面を通す。
    pub(crate) fn app_screen(self) -> Result<(), String> {
        match self {
            Caller::Main | Caller::Detached => Ok(()),
            Caller::Other => Err("not allowed".into()),
        }
    }

    /// Detached Window の画面だけを通す。
    pub(crate) fn detached_only(self) -> Result<(), String> {
        match self {
            Caller::Detached => Ok(()),
            _ => Err("not allowed".into()),
        }
    }
}

fn caller(w: &Webview) -> Caller {
    Caller::of(w.label(), |l| is_detached(w.app_handle(), l))
}

/// 命令を呼んだのが Main Window の画面か（Detached Window の画面でも、子の webview でもないか）。
pub(crate) fn from_main(w: &Webview) -> Result<(), String> {
    caller(w).main_only()
}

/// 命令を呼んだのが kisui-terminal の画面（Main Window か Detached Window）か（子の webview ではないか）。
pub(crate) fn from_app_screen(w: &Webview) -> Result<(), String> {
    caller(w).app_screen()
}

/// ラベル `label` の、種類 `c` の webview が、自分で Window の地を決める画面（Main Window・Detached Window・履歴の Window）か。
fn ground_screen(label: &str, c: Caller) -> Result<(), String> {
    if label == crate::clipboard_popup::LABEL {
        Ok(())
    } else {
        c.app_screen()
    }
}

/// 命令を呼んだのが、自分で Window の地を決める画面か（子の webview ではないか）。
pub(crate) fn from_ground_screen(w: &Webview) -> Result<(), String> {
    ground_screen(w.label(), caller(w))
}

/// 命令を呼んだのが Detached Window の画面か。そうなら、その Window のラベル（殻が作って覚えているもの）を返す。
pub(crate) fn from_detached(w: &Webview) -> Result<String, String> {
    caller(w).detached_only()?;
    Ok(w.label().to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::detached_window::DetachedWindows;
    use std::collections::BTreeMap;

    fn windows(n: usize) -> DetachedWindows {
        let d = DetachedWindows::default();
        for _ in 0..n {
            d.reserve();
        }
        d
    }

    #[test]
    fn main_passes_both_checks() {
        let d = windows(1);
        let c = Caller::of(MAIN, |l| d.contains(l));
        assert_eq!(c, Caller::Main);
        assert!(c.main_only().is_ok());
        assert!(c.app_screen().is_ok());
        // Detached Window の画面だけの命令は、Main Window の画面からも呼べない
        assert!(c.detached_only().is_err());
    }

    /// Detached Window の画面は、Detached Window で要る命令の検査だけを通る。Main Window だけの命令は断る。
    #[test]
    fn detached_window_passes_only_the_app_screen_check() {
        let d = DetachedWindows::default();
        let label = d.reserve();
        let c = Caller::of(&label, |l| d.contains(l));
        assert_eq!(c, Caller::Detached);
        assert!(c.app_screen().is_ok());
        assert!(c.detached_only().is_ok());
        assert!(c.main_only().is_err());
        // 閉じたあとの同じラベルは、もう通らない
        d.forget(&label);
        let c = Caller::of(&label, |l| d.contains(l));
        assert_eq!(c, Caller::Other);
        assert!(c.app_screen().is_err());
        assert!(c.detached_only().is_err());
    }

    /// 内蔵ブラウザのタブを Detached Window に置いた形でも、その子の webview（`browser-…`）からの命令は断る。
    /// ラベルの形が Detached Window に似ているだけのもの（殻が作っていないもの）も断る。
    #[test]
    fn child_webviews_and_unknown_labels_are_refused() {
        let d = windows(2);
        let known = d.labels();
        for label in [
            crate::browser::label("t1"),
            // 殻が作っていない、形だけ同じラベル
            format!("{}999", crate::detached_window::LABEL_PREFIX),
            // Detached Window のラベルを中に含む、内蔵ブラウザのタブ
            crate::browser::label(&known[0]),
            crate::clipboard_popup::LABEL.to_string(),
            String::new(),
        ] {
            let c = Caller::of(&label, |l| d.contains(l));
            assert_eq!(c, Caller::Other, "{label}");
            assert!(c.main_only().is_err(), "{label}");
            assert!(c.app_screen().is_err(), "{label}");
            assert!(c.detached_only().is_err(), "{label}");
        }
    }

    /// 地が透けるかは、履歴の Window の画面も聞ける。内蔵ブラウザのタブのページは、id が似ていても断る。
    #[test]
    fn only_our_own_screens_may_ask_about_the_ground() {
        let d = DetachedWindows::default();
        let detached = d.reserve();
        let popup = crate::clipboard_popup::LABEL;
        let ask = |label: &str| ground_screen(label, Caller::of(label, |l| d.contains(l)));
        for label in [MAIN, detached.as_str(), popup] {
            assert!(ask(label).is_ok(), "{label}");
        }
        for label in [
            crate::browser::label("t1"),
            crate::browser::label(popup),
            crate::browser::label(MAIN),
            format!("{popup}2"),
            format!("{}999", crate::detached_window::LABEL_PREFIX),
            String::new(),
        ] {
            assert!(ask(&label).is_err(), "{label}");
        }
    }

    /// ソースの中の命令（`#[tauri::command]` の付いた fn）の名前と、その本文。
    fn commands() -> BTreeMap<String, String> {
        let dir = concat!(env!("CARGO_MANIFEST_DIR"), "/src");
        let mut out = BTreeMap::new();
        for e in std::fs::read_dir(dir).unwrap() {
            let path = e.unwrap().path();
            if path.extension().is_none_or(|x| x != "rs") {
                continue;
            }
            let src = std::fs::read_to_string(&path).unwrap();
            // 属性を文字列として書いているこのファイルの中の説明に当たらないよう、行の頭の属性だけを見る
            let mut rest = src.as_str();
            while let Some(at) = rest.find("\n#[tauri::command") {
                rest = &rest[at + 1..];
                let f = rest.find("fn ").expect("a fn after #[tauri::command]");
                let name: String = rest[f + 3..]
                    .chars()
                    .take_while(|c| c.is_alphanumeric() || *c == '_')
                    .collect();
                // 本文は、行の頭の `}` まで（rustfmt が、fn の終わりをそこに置く）
                let end = rest.find("\n}\n").expect("the end of the fn");
                out.insert(name, rest[..end].to_string());
                rest = &rest[end..];
            }
        }
        out
    }

    /// どの命令も、呼んだ webview を確かめる。Detached Window の画面から呼べるのは、下の表の命令だけ。
    /// 命令を足したら、既定は `from_main`。Detached Window で要るものだけを、この表と一緒に `from_app_screen` にする。
    #[test]
    fn every_command_checks_its_caller() {
        // Detached Window の画面からも呼べる命令
        const APP_SCREEN: &[&str] = &[
            "ui_language",
            "pane_gap",
            // Window の地の面と画像
            "window_plates",
            "window_image",
        ];
        // 履歴の Window の画面からも呼べる命令（どの Window も、自分の地が透けるかを知る）
        const GROUND: &[&str] = &["window_ground"];
        // Detached Window の画面だけが呼べる命令（その Window が今持っているタブについてのもの。Browser tab のページ #608 と、
        // Terminal tab の中継の頼み #609）
        const DETACHED: &[&str] = &[
            "detached_browser_bounds",
            "detached_browser_focus",
            // 1 つの Pane だけを出している間・Dialog の間に、ページを隠す（#753）
            "detached_browser_hide",
            // 案内をページの上に重ねる・やめる（#614）
            "detached_browser_layer",
            // 自分の Window にあるページの問い（alert・confirm・prompt）に答える
            "detached_browser_dialog_answer",
            "detached_term_send",
            // Database tab の操作を Main Window の画面に渡してもらう頼み（#611）
            "detached_db_send",
            // Tab の並びへの操作（Pane border・入れ替え・ページの Pane を閉じる）を Main Window の画面に渡してもらう頼み（#753）
            "detached_tab_send",
            // タブを Main Window へ戻す・Main Window でワークスペースやタブを切り替えてもらう頼み（#614）
            "detached_request",
        ];
        // クリップボードの履歴の Window の画面だけが呼べる命令
        const POPUP: &[&str] = &["clipboard_popup_copy", "clipboard_popup_dismiss"];

        let commands = commands();
        // 見つけ方が壊れていないこと
        assert!(commands.len() >= 60, "{}", commands.len());
        for (name, body) in &commands {
            let checks: Vec<&str> = [
                "from_main(&webview)",
                "from_app_screen(&webview)",
                "from_ground_screen(&webview)",
                "from_detached(&webview)",
                "from_popup(&webview)",
            ]
            .into_iter()
            .filter(|c| body.contains(c))
            .collect();
            let want = if APP_SCREEN.contains(&name.as_str()) {
                "from_app_screen(&webview)"
            } else if GROUND.contains(&name.as_str()) {
                "from_ground_screen(&webview)"
            } else if DETACHED.contains(&name.as_str()) {
                "from_detached(&webview)"
            } else if POPUP.contains(&name.as_str()) {
                "from_popup(&webview)"
            } else {
                "from_main(&webview)"
            };
            assert_eq!(checks, [want], "the caller check of the command {name}");
        }
        for name in [APP_SCREEN, GROUND, DETACHED, POPUP].into_iter().flatten() {
            assert!(commands.contains_key(*name), "no command {name}");
        }
        // Main Window だけと決めた命令（#606）が、表から外れていないこと
        for name in [
            "connect",
            "send",
            "disconnect",
            "detached_window_open",
            "detached_window_close",
            "detached_window_focus",
            // タブを Detached Window へ移す・Main Window へ戻す（#608）
            "browser_detach",
            "browser_attach",
            // ページだけ壊す（Detached Window のタブのページを、その Window の中に作り直すため。#614）
            "browser_discard",
            // Terminal tab を移す・戻す、Detached Window の画面に出力を渡す（#609）
            "term_detach",
            "term_attach",
            "detached_term_deliver",
            // Database tab を移す・戻す、Detached Window の画面に状態を渡す、Main Window を前に出す（#611）
            "db_detach",
            "db_attach",
            "detached_db_deliver",
            "main_window_focus",
            // Detached Window の画面に、Tab の並びを渡す（#753）
            "detached_tab_deliver",
            // 前の起動で Detached Window にあったタブを聞く・捨てる（#616）
            "detached_saved",
            "detached_saved_drop",
            "browser_bookmarks_load",
            "browser_bookmarks_save",
            "clipboard_history_list",
            "update_check",
            "update_install",
        ] {
            assert!(
                commands[name].contains("from_main(&webview)"),
                "the command {name} must be for the Main Window only"
            );
        }
    }

    /// `generate_handler!` に並べた命令が、ソースの中の命令と同じ（確かめていない命令を並べていない）。
    #[test]
    fn the_handler_lists_the_checked_commands() {
        let main = include_str!("main.rs");
        let at = main.find("generate_handler![").unwrap();
        let list = &main[at + "generate_handler![".len()..];
        let list = &list[..list.find(']').unwrap()];
        let mut listed: Vec<&str> = list
            .split(',')
            .map(|s| s.trim().rsplit("::").next().unwrap())
            .filter(|s| !s.is_empty())
            .collect();
        listed.sort_unstable();
        let commands = commands();
        let found: Vec<&str> = commands.keys().map(String::as_str).collect();
        assert_eq!(listed, found);
    }
}
