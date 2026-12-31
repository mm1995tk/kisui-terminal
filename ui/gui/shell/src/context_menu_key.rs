//! macOS：画面（ターミナル・エディタなど）で押した Ctrl+Enter を、ふつうのキーとして画面に届ける。
//!
//! macOS 15 からは、Ctrl+Enter が「右クリックのメニューを出す」キーで、AppKit は、キーの行き先の view に `keyDown:` ではなく
//! `contextMenuKeyDown:` を送る。WKWebView はそれを画面に伝えないので、Ctrl+Enter を使うターミナルのプログラムとエディタに
//! 何も届かない（#1016）。そこで、画面の webview では `contextMenuKeyDown:` を受けて、`keyDown:` に渡す。
//!
//! 内蔵ブラウザのページは、macOS の決まりのまま（メニューが出る）。

use std::cell::RefCell;

use objc2::rc::Weak;
use objc2::runtime::{AnyClass, AnyObject, Imp, Sel};
use objc2::{ffi, msg_send, sel, Message};
use objc2_web_kit::WKWebView;

thread_local! {
    /// Ctrl+Enter を受ける画面。AppKit はメインスレッドでだけキーを送るので、メインスレッドのものだけを使う
    static SCREENS: RefCell<Vec<Weak<WKWebView>>> = const { RefCell::new(Vec::new()) };
}

/// 画面の webview `screen` で押した Ctrl+Enter を、画面に届ける。画面ごとに 1 回、メインスレッドで呼ぶ。
pub fn give_to_screen(screen: &WKWebView) {
    let obj: &AnyObject = screen;
    if !add_handler(obj.class()) {
        eprintln!("kisui-terminal: Ctrl+Enter does not reach the screen: the webview handles it");
        return;
    }
    SCREENS.with_borrow_mut(|all| {
        all.retain(|s| s.load().is_some());
        all.push(Weak::from_retained(&screen.retain()));
    });
}

/// `class` に受け口を足す。`class` は wry の webview のクラスで、画面もページも同じ。もう足してあれば何もしない。
/// クラスが自分で受けていて足せなければ false（上書きしない）。
fn add_handler(class: &AnyClass) -> bool {
    let sel = sel!(contextMenuKeyDown:);
    // SAFETY: 関数の型は `- (void)contextMenuKeyDown:(NSEvent *)event` と同じ。`v@:@` は、戻り値が void、引数が self・_cmd と
    // オブジェクト 1 つ。class_addMethod は、クラスが自分でそのメソッドを持っていれば何もしない（親のクラスのものは覆う）
    let imp = unsafe {
        let imp = std::mem::transmute::<extern "C-unwind" fn(_, _, _), Imp>(
            context_menu_key_down as extern "C-unwind" fn(_, _, _),
        );
        ffi::class_addMethod(
            std::ptr::from_ref(class).cast_mut(),
            sel,
            imp,
            c"v@:@".as_ptr(),
        );
        imp
    };
    class
        .instance_method(sel)
        .is_some_and(|m| std::ptr::fn_addr_eq(m.implementation(), imp))
}

extern "C-unwind" fn context_menu_key_down(this: &AnyObject, _cmd: Sel, event: *mut AnyObject) {
    let screen = SCREENS.with_borrow(|all| {
        all.iter()
            .filter_map(Weak::load)
            .any(|s| std::ptr::eq(std::ptr::from_ref(&*s).cast(), this))
    });
    // SAFETY: AppKit がメインスレッドで渡した、生きている view と NSEvent（キーを押した知らせ）を、そのまま渡す
    unsafe {
        if screen {
            let () = msg_send![this, keyDown: event];
            return;
        }
        // ページ：足す前と同じに、親のクラスに任せる
        let class = objc2::class!(WKWebView);
        let () = msg_send![super(this, class), contextMenuKeyDown: event];
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use objc2::runtime::ClassBuilder;
    use objc2::ClassType;

    #[test]
    fn adds_the_handler_once_and_leaves_a_class_with_its_own() {
        let class = ClassBuilder::new(c"KisuiTestWebView", WKWebView::class())
            .expect("a new class")
            .register();
        assert!(add_handler(class));
        assert!(add_handler(class));
        let mut own =
            ClassBuilder::new(c"KisuiTestOwnWebView", WKWebView::class()).expect("a new class");
        extern "C-unwind" fn its_own(_: &AnyObject, _: Sel, _: *mut AnyObject) {}
        // SAFETY: 型は contextMenuKeyDown: と同じ
        unsafe {
            own.add_method(
                sel!(contextMenuKeyDown:),
                its_own as extern "C-unwind" fn(_, _, _),
            );
        }
        assert!(!add_handler(own.register()));
    }
}
