//! 隠しているページが、Finder などからのドラッグを横取りしないようにする（macOS）。
//!
//! 内蔵ブラウザのページは、画面（メインの webview）の上に重なる兄弟の view で、ほかのタブを見せる間は隠すだけで残す。
//! AppKit は、ドラッグの行き先を view の `_hitTest:dragTypes:` に聞いて決める。WKWebView のこの実装
//! （WebKit の `WebViewImpl::hitTestForDragTypes`）は、マウスが自分の四角の中にあるかだけを見て、隠れているかも、受けると
//! 登録したデータの種類も見ずに自分を返す。そのままだと、隠したページがある所に落としたファイルは、そのページが受け取り、下の
//! ターミナルに届かない。そこで、隠れている間は「ここには無い」と答えさせる。

use tauri::Webview;

/// 隠れている webview がドラッグの行き先にならないようにする。クラスに 1 度入れれば、どの webview にも効く。
pub fn skip_hidden(v: &Webview) {
    #[cfg(target_os = "macos")]
    if let Err(e) = v.with_webview(|pv| mac::install(&pv)) {
        eprintln!("kisui-terminal: cannot keep hidden pages out of drags: {e}");
    }
    #[cfg(not(target_os = "macos"))]
    let _ = v;
}

#[cfg(target_os = "macos")]
mod mac {
    use std::sync::Once;

    use objc2::runtime::{AnyClass, AnyObject, Bool, Imp, Sel};
    use objc2::{class, msg_send, sel};
    use objc2_foundation::NSPoint;

    static INSTALL: Once = Once::new();

    /// wry の webview のクラス（WKWebView の子）に、`_hitTest:dragTypes:` を足す。WKWebView そのものは変えない。
    pub fn install(pv: &tauri::webview::PlatformWebview) {
        let Some((w, _)) = kisui_native::webview::wk_webview(pv) else {
            return;
        };
        INSTALL.call_once(|| {
            let sel = sel!(_hitTest:dragTypes:);
            // 公開されていないメソッドなので、WebKit から無くなっていたら何もしない（足した側が、無いものを呼ばないように）
            if class!(WKWebView).instance_method(sel).is_none() {
                eprintln!("kisui-terminal: WKWebView has no _hitTest:dragTypes:");
                return;
            }
            // SAFETY: メインスレッドで呼ぶ（wk_webview）。`class` は、KVO が差し替えたクラスではなく元のクラスを返す。
            // 足す関数の型は、元のメソッドの型（id を返し、NSPoint のポインタと NSSet を受ける）と同じ
            let added = unsafe {
                let cls: &AnyClass = msg_send![w, class];
                let imp = std::mem::transmute::<
                    unsafe extern "C-unwind" fn(
                        &AnyObject,
                        Sel,
                        *mut NSPoint,
                        *mut AnyObject,
                    ) -> *mut AnyObject,
                    Imp,
                >(hit_test);
                objc2::ffi::class_addMethod(
                    std::ptr::from_ref(cls).cast_mut(),
                    sel,
                    imp,
                    c"@@:^{CGPoint=dd}@".as_ptr(),
                )
            };
            // wry が自分で持つようになっていたら、上書きしない
            if !added.as_bool() {
                eprintln!("kisui-terminal: the webview already has _hitTest:dragTypes:");
            }
        });
    }

    unsafe extern "C-unwind" fn hit_test(
        this: &AnyObject,
        _: Sel,
        point: *mut NSPoint,
        types: *mut AnyObject,
    ) -> *mut AnyObject {
        let hidden: Bool = msg_send![this, isHiddenOrHasHiddenAncestor];
        if hidden.as_bool() {
            return std::ptr::null_mut();
        }
        msg_send![super(this, class!(WKWebView)), _hitTest: point, dragTypes: types]
    }
}
