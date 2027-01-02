//! macOS：エディタに打っている間、Cmd+A・C・X・Z・Shift+Z を、メニューバーの Edit より先に、画面（webview）の `keydown` に渡す。
//!
//! 画面の webview は、tauri の feature `unstable` では、どれも子の webview として置かれる（webview.rs の `fill_window`）。wry は、
//! 子の webview では Cmd のキーを受けない（`performKeyEquivalent:` がいつも NO を返す）ので、メニューにあるキーはメニューが先に取り、
//! 画面には届かない。エディタと SQL の欄は、自分の文章を WebView の入力欄に入れていないので、Edit メニューの操作では何も起きない。
//!
//! いつも画面に先に渡すことはできない。画面が使わなかった（`preventDefault` しなかった）キーは、子の webview ではメニューに戻って
//! 来ず、ふつうの入力欄やターミナルのコピーが効かなくなる（VM で確かめた）。そこで、自分でこのキーを受ける入力欄に打っている間だけ
//! 渡す。それがいつかは、画面が知らせる（`support/ui/behaviors/edit_keys.ts`）。
//! Cmd+V は、メニューの Paste から `paste` が画面に届くので、変えない。内蔵ブラウザのページも変えない。

/// 呼んだ画面が、Edit メニューのキーをメニューより先に受けるか。macOS のほかでは、何もしない。
#[tauri::command]
pub fn edit_keys_to_screen(webview: tauri::Webview, on: bool) -> Result<(), String> {
    crate::caller::from_app_screen(&webview)?;
    #[cfg(target_os = "macos")]
    webview
        .with_webview(move |pv| match crate::webview::wk_webview(&pv) {
            Some((v, _)) => mac::set(v, on),
            None => eprintln!("kisui-terminal: the Edit menu keeps its keys: no WKWebView"),
        })
        .map_err(|e| e.to_string())?;
    #[cfg(not(target_os = "macos"))]
    let _ = on;
    Ok(())
}

#[cfg(target_os = "macos")]
mod mac {
    use std::cell::{Cell, RefCell};

    use objc2::rc::Weak;
    use objc2::runtime::{AnyClass, Bool, Imp, Sel};
    use objc2::{class, msg_send, sel, Message};
    use objc2_app_kit::{NSEvent, NSEventModifierFlags, NSEventType};
    use objc2_web_kit::WKWebView;

    type PerformKeyEquivalent = unsafe extern "C-unwind" fn(&WKWebView, Sel, &NSEvent) -> Bool;

    // AppKit がキーを配るのも、画面から知らせを受けるのも、メインスレッド
    thread_local! {
        /// 今、キーを先に渡す画面
        static SCREENS: RefCell<Vec<Weak<WKWebView>>> = const { RefCell::new(Vec::new()) };
        /// 差し替える前の、wry の `performKeyEquivalent:`
        static BEFORE: Cell<Option<PerformKeyEquivalent>> = const { Cell::new(None) };
    }

    pub fn set(screen: &WKWebView, on: bool) {
        if on && BEFORE.get().is_none() && !install(screen) {
            eprintln!("kisui-terminal: the Edit menu keeps its keys: cannot change the webview");
            return;
        }
        SCREENS.with_borrow_mut(|all| {
            all.retain(|s| s.load().is_some_and(|s| !std::ptr::eq(&*s, screen)));
            if on {
                all.push(Weak::from_retained(&screen.retain()));
            }
        });
    }

    /// wry の webview のクラス（WKWebView の子）の `performKeyEquivalent:` を差し替える。WKWebView そのものは変えない。
    fn install(screen: &WKWebView) -> bool {
        // SAFETY: `class` は、KVO が差し替えたクラスではなく元のクラスを返す
        let cls: &AnyClass = unsafe { msg_send![screen, class] };
        // wry が自分で持つものだけを差し替える（親から受け継いだものを替えると、WKWebView まで変わる）
        let methods = cls.instance_methods();
        let Some(method) = methods
            .iter()
            .find(|m| m.name() == sel!(performKeyEquivalent:))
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
