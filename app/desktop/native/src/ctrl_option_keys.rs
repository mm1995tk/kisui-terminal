//! macOS：Ctrl+Option のキーを、日本語入力より先に受ける。
//!
//! 日本語入力は、Ctrl+Option のキーでも制御文字を入れる。変換の途中なら、変換中の字が重なったり、改行や制御文字が
//! 混ざったりする。WKWebView は、画面やページの `keydown` より先に、キーを日本語入力に渡すので、画面やページのスクリプトでは
//! 止められない。そこで webview の `keyDown:` で受けて、次のようにする。
//!   - 変換の途中：捨てる（変換はそのまま続く）
//!   - それ以外：`watch` に渡された受け手に聞き、受け手が使わなければ、いつもどおり WKWebView に渡す
//!
//! 変換の途中かは、日本語入力が webview に送る `setMarkedText:` で知る。終わったこと（確定・取り消し・ほかの入力欄に移った）は
//! 全部は届かないので、途中のはずのときだけ、WebKit に確かめてから決める。

use std::cell::{Cell, RefCell};
use std::rc::Rc;

use block2::{Block, RcBlock};
use objc2::rc::{Retained, Weak};
use objc2::runtime::{AnyClass, AnyObject, Bool, Imp, Sel};
use objc2::{class, ffi, msg_send, sel, Message};
use objc2_app_kit::{NSEvent, NSEventModifierFlags};
use objc2_foundation::{NSAttributedString, NSRange, NSString};
use objc2_web_kit::WKWebView;

/// Ctrl+Option のキーの受け手。使ったら true。
type Take = Rc<dyn Fn(&NSEvent) -> bool>;

struct Watched {
    view: Weak<WKWebView>,
    /// 変換の途中のはずか
    composing: Rc<Cell<bool>>,
    take: Take,
}

thread_local! {
    // AppKit がキーを配るのも、日本語入力が字を送るのも、メインスレッド
    static WATCHED: RefCell<Vec<Watched>> = const { RefCell::new(Vec::new()) };
}

/// webview `view` の Ctrl+Option のキーを、変換の途中でなければ `take` に渡す。webview ごとに 1 回、メインスレッドで呼ぶ。
pub fn watch(view: &WKWebView, take: impl Fn(&NSEvent) -> bool + 'static) {
    let obj: &AnyObject = view;
    if !add_handlers(obj.class()) {
        eprintln!(
            "kisui-terminal: Ctrl+Option keys go to the input method: the webview handles its keys"
        );
        return;
    }
    WATCHED.with_borrow_mut(|all| {
        all.retain(|w| w.view.load().is_some());
        all.push(Watched {
            view: Weak::from_retained(&view.retain()),
            composing: Rc::new(Cell::new(false)),
            take: Rc::new(take),
        });
    });
}

/// `class`（wry の webview のクラス）に受け口を足す。もう足してあれば何もしない。クラスが自分で受けていれば false（上書きしない）。
fn add_handlers(class: &AnyClass) -> bool {
    // SAFETY: 関数の型は、足すメソッドの型と同じ（`v` は void、`@` はオブジェクト、`:` は _cmd、`{_NSRange=QQ}` は NSRange）
    unsafe {
        add(
            class,
            sel!(keyDown:),
            std::mem::transmute::<extern "C-unwind" fn(_, _, _), Imp>(
                key_down as extern "C-unwind" fn(_, _, _),
            ),
            c"v@:@",
        ) && add(
            class,
            sel!(setMarkedText:selectedRange:replacementRange:),
            std::mem::transmute::<extern "C-unwind" fn(_, _, _, _, _), Imp>(
                set_marked_text as extern "C-unwind" fn(_, _, _, _, _),
            ),
            c"v@:@{_NSRange=QQ}{_NSRange=QQ}",
        )
    }
}

/// # Safety
/// `imp` の型は、`types` と、親のクラスの `sel` の型と同じであること。
unsafe fn add(class: &AnyClass, sel: Sel, imp: Imp, types: &std::ffi::CStr) -> bool {
    // SAFETY: 呼ぶ側の約束。class_addMethod は、クラスが自分でそのメソッドを持っていれば何もしない
    unsafe {
        ffi::class_addMethod(
            std::ptr::from_ref(class).cast_mut(),
            sel,
            imp,
            types.as_ptr(),
        );
    }
    class
        .instance_method(sel)
        .is_some_and(|m| std::ptr::fn_addr_eq(m.implementation(), imp))
}

fn watched(view: &WKWebView) -> Option<(Rc<Cell<bool>>, Take)> {
    WATCHED.with_borrow(|all| {
        all.iter()
            .find(|w| w.view.load().is_some_and(|v| std::ptr::eq(&*v, view)))
            .map(|w| (w.composing.clone(), w.take.clone()))
    })
}

extern "C-unwind" fn key_down(this: &WKWebView, _: Sel, event: &NSEvent) {
    let flags = event.modifierFlags();
    let ctrl_option = flags.contains(NSEventModifierFlags::Control | NSEventModifierFlags::Option);
    let Some((composing, take)) = ctrl_option.then(|| watched(this)).flatten() else {
        return pass_on(this, event);
    };
    let asks = sel!(hasMarkedTextWithCompletionHandler:);
    if !composing.get() || !this.class().responds_to(asks) {
        if !take(event) {
            pass_on(this, event);
        }
        return;
    }
    let (view, event): (Retained<WKWebView>, Retained<NSEvent>) = (this.retain(), event.retain());
    let answer = RcBlock::new(move |marked: Bool| {
        composing.set(marked.as_bool());
        if !marked.as_bool() && !take(&event) {
            pass_on(&view, &event);
        }
    });
    let answer: &Block<dyn Fn(Bool)> = &answer;
    // SAFETY: WKWebView が持つことを上で確かめた。型は `(void (^)(BOOL))` を 1 つ受ける。答えはメインスレッドで届く
    let () = unsafe { msg_send![this, hasMarkedTextWithCompletionHandler: answer] };
}

fn pass_on(view: &WKWebView, event: &NSEvent) {
    // SAFETY: view は WKWebView の子のクラス。足す前と同じに、親のクラスに任せる
    let () = unsafe { msg_send![super(view, class!(WKWebView)), keyDown: event] };
}

extern "C-unwind" fn set_marked_text(
    this: &WKWebView,
    _: Sel,
    text: &AnyObject,
    selected: NSRange,
    replaced: NSRange,
) {
    if let (Some((composing, _)), Some(text)) = (watched(this), string_of(text)) {
        composing.set(is_composition(&text));
    }
    // SAFETY: 受けたものを、そのまま親のクラスに渡す
    let () = unsafe {
        msg_send![
            super(this, class!(WKWebView)),
            setMarkedText: text,
            selectedRange: selected,
            replacementRange: replaced
        ]
    };
}

/// 日本語入力が送った字（NSString か NSAttributedString）。
fn string_of(text: &AnyObject) -> Option<String> {
    text.downcast_ref::<NSString>()
        .map(NSString::to_string)
        .or_else(|| {
            text.downcast_ref::<NSAttributedString>()
                .map(|s| s.string().to_string())
        })
}

/// 変換中の字か。Ctrl+Option のキーが始める、制御文字だけの変換は数えない（続けて押したキーを捨てないため）。
fn is_composition(text: &str) -> bool {
    text.chars().any(|c| !c.is_control())
}

#[cfg(test)]
mod tests {
    use super::*;
    use objc2::runtime::ClassBuilder;
    use objc2::ClassType;

    #[test]
    fn adds_the_handlers_once_and_leaves_a_class_with_its_own() {
        let class = ClassBuilder::new(c"KisuiTestKeysWebView", WKWebView::class())
            .expect("a new class")
            .register();
        assert!(add_handlers(class));
        assert!(add_handlers(class));
        let mut own =
            ClassBuilder::new(c"KisuiTestOwnKeysWebView", WKWebView::class()).expect("a new class");
        extern "C-unwind" fn its_own(_: &AnyObject, _: Sel, _: *mut AnyObject) {}
        // SAFETY: 型は keyDown: と同じ
        unsafe {
            own.add_method(sel!(keyDown:), its_own as extern "C-unwind" fn(_, _, _));
        }
        assert!(!add_handlers(own.register()));
    }

    // WebKit が無くした・型を変えたら、変換の途中のキーを捨てられなくなる
    #[test]
    fn webkit_can_tell_whether_it_is_composing() {
        for sel in [
            sel!(hasMarkedTextWithCompletionHandler:),
            sel!(setMarkedText:selectedRange:replacementRange:),
        ] {
            assert!(WKWebView::class().responds_to(sel), "{sel:?}");
        }
    }

    #[test]
    fn a_control_character_is_not_a_composition() {
        assert!(is_composition("あ"));
        assert!(!is_composition("\u{e}"));
        assert!(!is_composition(""));
    }
}
