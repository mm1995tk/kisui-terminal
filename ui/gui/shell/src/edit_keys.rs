//! macOS：Cmd+A・C・X・Z・Shift+Z を、メニューバーの Edit より先に、画面（webview）の `keydown` に渡す。
//!
//! 画面の webview は、tauri の feature `unstable` では、どれも子の webview として置かれる（webview.rs の `fill_window`）。wry は、
//! 子の webview では Cmd のキーを受けない（`performKeyEquivalent:` がいつも NO を返す）ので、メニューにあるキーはメニューが先に取り、
//! 画面には届かない。エディタと SQL の欄は、自分の文章を WebView の入力欄に入れていないので、Edit メニューの操作では何も起きない。
//!
//! そこで、画面にキーが向いている間、この 5 つだけは WKWebView に渡す。画面が使わなかった（`preventDefault` しなかった）キーは、WebKit が
//! 同じ NSEvent をもう 1 度アプリに送る。2 度目は受けないので、メニューが動き、ふつうの入力欄のコピーや全選択は今までどおり効く。
//! Cmd+V は、メニューの Paste から `paste` が画面に届くので、変えない。内蔵ブラウザのページも変えない。

use tauri::{AppHandle, Manager};

/// Window `label` の画面に、メニューより先にキーを渡す。Window を作ったあとに 1 回だけ呼ぶ。
pub fn ask_screen_first(app: &AppHandle, label: &str) -> tauri::Result<()> {
    let Some(screen) = app.get_webview(label) else {
        eprintln!("kisui-terminal: the Edit menu takes the keys of the screen: no webview {label}");
        return Ok(());
    };
    screen.with_webview(|pv| match crate::webview::wk_webview(&pv) {
        Some((v, _)) => mac::add(v),
        None => {
            eprintln!("kisui-terminal: the Edit menu takes the keys of the screen: no WKWebView")
        }
    })
}

mod mac {
    use std::cell::{Cell, RefCell};

    use objc2::rc::{Retained, Weak};
    use objc2::runtime::{AnyClass, Bool, Imp, Sel};
    use objc2::{class, msg_send, sel, Message};
    use objc2_app_kit::{NSEvent, NSEventModifierFlags, NSEventType};
    use objc2_web_kit::WKWebView;

    type PerformKeyEquivalent = unsafe extern "C-unwind" fn(&WKWebView, Sel, &NSEvent) -> Bool;

    // AppKit がキーを配るのも、画面を足すのも、メインスレッド
    thread_local! {
        /// キーを先に渡す画面
        static SCREENS: RefCell<Vec<Weak<WKWebView>>> = const { RefCell::new(Vec::new()) };
        /// 差し替える前の、wry の `performKeyEquivalent:`
        static BEFORE: Cell<Option<PerformKeyEquivalent>> = const { Cell::new(None) };
        /// 最後に画面に渡したキー。同じものがもう 1 度来たら、画面が使わなかったということ。持っている間は、別のキーが同じ場所に作られない
        static GIVEN: RefCell<Option<Retained<NSEvent>>> = const { RefCell::new(None) };
    }

    pub fn add(screen: &WKWebView) {
        if BEFORE.get().is_none() && !install(screen) {
            eprintln!("kisui-terminal: the Edit menu takes the keys of the screen: the webview has no performKeyEquivalent:");
            return;
        }
        SCREENS.with_borrow_mut(|all| {
            all.retain(|s| s.load().is_some());
            all.push(Weak::from_retained(&screen.retain()));
        });
    }

    /// wry の webview のクラス（WKWebView の子）の `performKeyEquivalent:` を差し替える。WKWebView そのものは変えない。
    fn install(screen: &WKWebView) -> bool {
        let sel = sel!(performKeyEquivalent:);
        // SAFETY: `class` は、KVO が差し替えたクラスではなく元のクラスを返す
        let cls: &AnyClass = unsafe { msg_send![screen, class] };
        // wry が自分で持つものだけを差し替える（親から受け継いだものを替えると、WKWebView まで変わる）
        let Some(method) = cls
            .instance_methods()
            .iter()
            .copied()
            .find(|m| m.name() == sel)
        else {
            return false;
        };
        // SAFETY: 差し替える関数の型は、元のメソッドの型（NSEvent を受けて BOOL を返す）と同じ。メインスレッドで呼ぶので、差し替えの
        // 途中でキーは来ない
        unsafe {
            let ours = std::mem::transmute::<PerformKeyEquivalent, Imp>(perform_key_equivalent);
            let before = method.set_implementation(ours);
            BEFORE.set(Some(std::mem::transmute::<Imp, PerformKeyEquivalent>(
                before,
            )));
        }
        true
    }

    unsafe extern "C-unwind" fn perform_key_equivalent(
        this: &WKWebView,
        sel: Sel,
        event: &NSEvent,
    ) -> Bool {
        if is_screen(this) && is_edit_key(event) && crate::first_responder::has_keys(this) {
            let again =
                GIVEN.with_borrow(|e| e.as_ref().is_some_and(|e| std::ptr::eq(&**e, event)));
            if again {
                return Bool::NO;
            }
            GIVEN.set(Some(event.retain()));
            // SAFETY: wry が子でない webview でするのと同じ。this は WKWebView の子のクラス
            return unsafe {
                msg_send![super(this, class!(WKWebView)), performKeyEquivalent: event]
            };
        }
        match BEFORE.get() {
            // SAFETY: 差し替える前の、同じメソッドの実装を、受けたものそのままで呼ぶ
            Some(before) => unsafe { before(this, sel, event) },
            None => Bool::NO,
        }
    }

    fn is_screen(v: &WKWebView) -> bool {
        SCREENS.with_borrow(|all| {
            all.iter()
                .any(|s| s.load().is_some_and(|s| std::ptr::eq(&*s, v)))
        })
    }

    fn is_edit_key(event: &NSEvent) -> bool {
        if event.r#type() != NSEventType::KeyDown {
            return false;
        }
        let mods = event.modifierFlags()
            & (NSEventModifierFlags::Command
                | NSEventModifierFlags::Shift
                | NSEventModifierFlags::Control
                | NSEventModifierFlags::Option);
        let shift = mods == NSEventModifierFlags::Command | NSEventModifierFlags::Shift;
        if !shift && mods != NSEventModifierFlags::Command {
            return false;
        }
        let key = event
            .charactersIgnoringModifiers()
            .map(|s| s.to_string().to_lowercase());
        match key.as_deref() {
            Some("z") => true,
            Some("a" | "c" | "x") => !shift,
            _ => false,
        }
    }
}
