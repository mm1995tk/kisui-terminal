//! webview を扱う小さな部品。

use tauri::AppHandle;

/// メインスレッドで f を動かし、答えを待つ。
pub(crate) fn on_main_thread<R: Send + 'static>(
    app: &AppHandle,
    f: impl FnOnce() -> R + Send + 'static,
) -> Result<R, String> {
    let (tx, rx) = std::sync::mpsc::channel();
    app.run_on_main_thread(move || {
        let _ = tx.send(f());
    })
    .map_err(|e| e.to_string())?;
    rx.recv().map_err(|e| e.to_string())
}

/// macOS：`with_webview` の閉包に渡る webview から、ページの WKWebView と、メインスレッドの印を取り出す。
/// 閉包の外（メインスレッドでない所）や、WKWebView が無いときは None。返す WKWebView は `pv` が生きている間だけ使う。
#[cfg(target_os = "macos")]
pub(crate) fn wk_webview(
    pv: &tauri::webview::PlatformWebview,
) -> Option<(&objc2_web_kit::WKWebView, objc2::MainThreadMarker)> {
    // with_webview の中はメインスレッド
    let mtm = objc2::MainThreadMarker::new()?;
    let ptr = pv.inner() as *const objc2_web_kit::WKWebView;
    if ptr.is_null() {
        return None;
    }
    // SAFETY: tauri の PlatformWebview::inner は、生きている WKWebView を指す（with_webview の閉包の間。返す参照の
    // 寿命は pv に縛る）
    Some((unsafe { &*ptr }, mtm))
}
