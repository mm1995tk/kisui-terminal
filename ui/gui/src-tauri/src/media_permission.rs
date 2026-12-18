//! WebView がマイク・カメラを使おうとしたときの答え（`tauri::Builder::on_permission_request`）。
//!
//! 答えを決めないと、wry は macOS で何も聞かずに許す（`WKPermissionDecisionGrant`）。kisui-terminal はターミナルの中の
//! プログラム（Claude Code の /voice）のためにマイクの許可（entitlement と Info.plist）を持つので、内蔵ブラウザのタブの
//! ページも、黙ってマイクを使えてしまう。
//!
//! - 内蔵ブラウザのタブ（子の webview。`browser::is_tab_label`）：WebKit の既定どおり、ページのオリジンを出してユーザーに聞く
//!   （Safari と同じ）。
//! - kisui-terminal 自身の画面（Window・Detached Window など）：マイクは許す（ssh 先の Claude Code の /voice に Mac の
//!   マイクの音を送るため。#717）。カメラは使わないので断る。
use tauri::webview::{PermissionKind, PermissionResponse};

pub fn decide(label: &str, kind: &PermissionKind) -> PermissionResponse {
    if crate::browser::is_tab_label(label) {
        return PermissionResponse::Default;
    }
    match kind {
        PermissionKind::Microphone => PermissionResponse::Allow,
        PermissionKind::Camera => PermissionResponse::Deny,
        _ => PermissionResponse::Default,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn is_default(r: PermissionResponse) -> bool {
        matches!(r, PermissionResponse::Default)
    }

    #[test]
    fn browser_tabs_ask_the_user() {
        let tab = crate::browser::label("t1");
        assert!(is_default(decide(&tab, &PermissionKind::Microphone)));
        assert!(is_default(decide(&tab, &PermissionKind::Camera)));
    }

    #[test]
    fn app_pages_get_the_microphone_but_not_the_camera() {
        assert!(matches!(
            decide("main", &PermissionKind::Microphone),
            PermissionResponse::Allow
        ));
        assert!(matches!(
            decide("main", &PermissionKind::Camera),
            PermissionResponse::Deny
        ));
    }
}
