//! 内蔵ブラウザのタブで、トラックパッドの 2 本指の左右のスワイプによる戻る・進む（#571）。
//!
//! OS の WebView が持つ設定を入れるだけで、Safari（macOS）や Epiphany（Linux）と同じ動きになる。
//! - macOS：WKWebView の `allowsBackForwardNavigationGestures`
//! - Linux：WebKitGTK の `enable-back-forward-navigation-gestures`
//!
//! wry は `with_back_forward_navigation_gestures` でこの設定を入れられるが、Tauri の `WebviewBuilder` からは渡せない。
//! そこで、タブを作ったあと `with_webview` で OS の WebView に直接入れる。
//! スワイプで戻ったときも、ページが替わった知らせと履歴の見張り（browser_progress.rs）が URL バーとボタンを替える。
//! 設定は作らない（いつも有効）。切りたい人は、macOS ではシステム設定の「ページ間をスワイプ」で切れる。

use tauri::Webview;

/// タブの OS の WebView に、スワイプで戻る・進むを入れる。
pub fn enable(v: &Webview) {
    let _ = v.with_webview(set);
}

#[cfg(target_os = "linux")]
fn set(pv: tauri::webview::PlatformWebview) {
    use webkit2gtk::{SettingsExt, WebViewExt};
    if let Some(s) = pv.inner().settings() {
        s.set_enable_back_forward_navigation_gestures(true);
    }
}

#[cfg(target_os = "macos")]
fn set(pv: tauri::webview::PlatformWebview) {
    if let Some((w, _)) = kisui_native::webview::wk_webview(&pv) {
        // SAFETY: wk_webview が返すのは、メインスレッドで使える生きている WKWebView。
        unsafe { w.setAllowsBackForwardNavigationGestures(true) };
    }
}

#[cfg(not(any(target_os = "linux", target_os = "macos")))]
fn set(_: tauri::webview::PlatformWebview) {}
