//! webview を扱う小さな部品。

use tauri::AppHandle;

/// メインスレッドで f を動かし、答えを待つ。
pub fn on_main_thread<R: Send + 'static>(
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
pub fn wk_webview(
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

/// macOS：Window `label` の画面（webview）の大きさを、tauri ではなく AppKit の自動リサイズで Window に合わせる。
/// メインの Window と、クリップボードの履歴の Window（clipboard_popup.rs）と、Detached Window（detached_window.rs）に使う。
///
/// tauri の feature `unstable` では、`WebviewWindow` の webview も子の webview として置かれ、Window の大きさが変わるたびに
/// tauri が大きさを当て直す。そのとき、tao の知らせた大きさ（物理ピクセル。知らせを作った時点の倍率で直したもの）を、知らせを
/// 受けた時点の倍率で論理ピクセルに戻す。その間に倍率が変わると（全画面の Window が、Retina の Mac と倍率の違う外部
/// ディスプレイの間で移るとき。外部ディスプレイが省電力から戻るときなど）、画面の大きさが 2 つの倍率の比だけずれたまま
/// 残る（大きくなれば右と下が Window からはみ出し、小さくなれば右と下が空く）。そこで tauri の当て直しを止め、webview を
/// 親の view いっぱいに置いて、親に合わせて伸び縮みさせる（点の単位なので、倍率に左右されない）。
#[cfg(target_os = "macos")]
pub fn fill_window(app: &tauri::AppHandle, label: &str) -> tauri::Result<()> {
    use objc2_app_kit::NSAutoresizingMaskOptions;
    use tauri::Manager;

    let Some(webview) = app.get_webview(label) else {
        eprintln!(
            "kisui-terminal: the screen does not follow the Window's size: no webview {label}"
        );
        return Ok(());
    };
    webview.set_auto_resize(false)?;
    webview.with_webview(|pv| {
        // ここで抜けると、tauri の当て直しは止めたまま、webview は Window に合わなくなる。原因を追えるようにログに残す
        let Some((v, _)) = wk_webview(&pv) else {
            eprintln!("kisui-terminal: the screen does not follow the Window's size: no WKWebView");
            return;
        };
        // SAFETY: with_webview の閉包はメインスレッドで動く。生きている view の親を読むだけ
        let Some(parent) = (unsafe { v.superview() }) else {
            eprintln!("kisui-terminal: the screen does not follow the Window's size: the view has no parent");
            return;
        };
        v.setFrame(parent.bounds());
        v.setAutoresizingMask(
            NSAutoresizingMaskOptions::ViewWidthSizable
                | NSAutoresizingMaskOptions::ViewHeightSizable,
        );
    })
}
