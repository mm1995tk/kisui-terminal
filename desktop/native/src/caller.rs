//! 命令（`#[tauri::command]`）を呼んだ webview が、どの画面かの検査。設計は docs/design/detached-window.md。
//!
//! kisui-terminal の webview は 4 種類ある。
//! - Main Window の画面（ラベル `main`）。ワークスペースとタブの状態と、`kisui serve` への接続を持つ。
//! - Detached Window の画面（detached_window.rs。ラベルは native 側が作る）。タブを 1 つ表示する。
//! - クリップボードの履歴の Window の画面（clipboard_popup.rs）。
//! - 内蔵ブラウザのタブのページ（browser.rs。子の webview。ラベルは `browser-…`）。外のページなので、何も許さない。
//!
//! 検査は 4 つ。どの命令も、どれか（履歴の Window だけの命令は clipboard_popup.rs の `from_popup`）で確かめる。
//! - `from_main`：Main Window の画面だけ。既定はこちら。
//! - `from_app_screen`：Main Window と Detached Window の画面。Detached Window で要る命令だけに使う
//!   （どれかは、tools/checks/native/tests/commands.rs の `every_command_checks_its_caller` の表にある）。
//! - `from_ground_screen`：上の 2 つに、履歴の Window の画面を足したもの。地が透けるかを聞く命令（`window_ground`）だけに使う。
//! - `from_detached`：Detached Window の画面だけ。その Window が今持っているタブについての命令に使う。呼んだ Window の
//!   ラベルを返すので、命令はそのラベルから相手のタブを決める（画面からタブの id を受け取らない。#608・#609・#611）。
//!
//! Detached Window かどうかは、ラベルの形ではなく、native 側が作って覚えているラベルの集合（`DetachedWindows`）で確かめる。
//! 内蔵ブラウザのタブを Detached Window に置いても、その子の webview のラベルは `browser-…` のままで、集合に無いので断る。

use tauri::{Manager, Webview};

use crate::detached_window::is_detached;

/// Main Window と、その画面（webview）のラベル（tauri.conf.json の既定）。
pub const MAIN: &str = "main";

/// 命令を呼んだ webview の種類。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Caller {
    /// Main Window の画面
    Main,
    /// Detached Window の画面
    Detached,
    /// そのほか（内蔵ブラウザのタブのページ・履歴の Window など）
    Other,
}

impl Caller {
    /// ラベル `label` の webview の種類。`is_detached` は、native 側が作って覚えている Detached Window のラベルか。
    pub fn of(label: &str, is_detached: impl FnOnce(&str) -> bool) -> Self {
        if label == MAIN {
            Caller::Main
        } else if is_detached(label) {
            Caller::Detached
        } else {
            Caller::Other
        }
    }

    /// Main Window の画面だけを通す。
    pub fn main_only(self) -> Result<(), String> {
        match self {
            Caller::Main => Ok(()),
            _ => Err("not allowed".into()),
        }
    }

    /// Main Window と Detached Window の画面を通す。
    pub fn app_screen(self) -> Result<(), String> {
        match self {
            Caller::Main | Caller::Detached => Ok(()),
            Caller::Other => Err("not allowed".into()),
        }
    }

    /// Detached Window の画面だけを通す。
    pub fn detached_only(self) -> Result<(), String> {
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
pub fn from_main(w: &Webview) -> Result<(), String> {
    caller(w).main_only()
}

/// 命令を呼んだのが kisui-terminal の画面（Main Window か Detached Window）か（子の webview ではないか）。
pub fn from_app_screen(w: &Webview) -> Result<(), String> {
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
pub fn from_ground_screen(w: &Webview) -> Result<(), String> {
    ground_screen(w.label(), caller(w))
}

/// 命令を呼んだのが Detached Window の画面か。そうなら、その Window のラベル（native 側が作って覚えているもの）を返す。
pub fn from_detached(w: &Webview) -> Result<String, String> {
    caller(w).detached_only()?;
    Ok(w.label().to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::detached_window::DetachedWindows;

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
    /// ラベルの形が Detached Window に似ているだけのもの（native 側が作っていないもの）も断る。
    #[test]
    fn child_webviews_and_unknown_labels_are_refused() {
        let d = windows(2);
        let known = d.labels();
        for label in [
            "browser-t1".to_string(),
            // native 側が作っていない、形だけ同じラベル
            format!("{}999", crate::detached_window::LABEL_PREFIX),
            // Detached Window のラベルを中に含む、内蔵ブラウザのタブ
            format!("browser-{}", known[0]),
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
            "browser-t1".to_string(),
            format!("browser-{popup}"),
            format!("browser-{MAIN}"),
            format!("{popup}2"),
            format!("{}999", crate::detached_window::LABEL_PREFIX),
            String::new(),
        ] {
            assert!(ask(&label).is_err(), "{label}");
        }
    }
}
