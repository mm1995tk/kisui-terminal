//! macOS：Window のキーの行き先（first responder）が、いつも webview（画面か、内蔵ブラウザのページ）になるようにする。
//!
//! tao（tauri が使う Window の層）は、Window の中に自分の view を 1 枚置いている。次のとき、キーの行き先がその view になる。
//! その view は、キーを画面にもページにも渡さないので、Window のどこかを押すまで、どのキーも効かなくなる。
//!
//! - **Window を初めて見せるとき**：tao は、自分の view を、最初の行き先（`initialFirstResponder`）に決めている。Window を見せる前に
//!   ページにキーを向けていても（Detached Window へ移したページ。画面は、Window が見える前に動き出す）、AppKit が最初の行き先に戻す。
//! - **フルスクリーンを出たとき**：tao は、出たあとに Window の形（`styleMask`）を戻し、続けて自分の view にキーを向ける。
//!
//! そこで、最初の行き先を画面の webview に替え、上の 2 つのあとで、行き先が webview でなくなっていたら戻す。戻す先は、
//! フルスクリーンを出たときは、直前まで持っていた webview。分からなければ画面の webview で、画面は、キーが来たら、キーを向けている
//! Pane に向け直す（Detached Window の `page.tsx` の `focus`）。行き先が webview なら、何もしない。

use tauri::{AppHandle, Manager};

/// Window `label` の見張りを始める。Ctrl+Enter も画面に届くようにし（context_menu_key.rs）、
/// 変換の途中の Ctrl+Option のキーは捨てる（ctrl_option_keys.rs）。Window を作ったあと、見せる前に 1 回だけ呼ぶ。
pub fn keep_in_web_view(app: &AppHandle, label: &str) -> tauri::Result<()> {
    let Some(screen) = app.get_webview(label) else {
        eprintln!("kisui-terminal: cannot keep the keys in the screen: no webview {label}");
        return Ok(());
    };
    screen.with_webview(|pv| match crate::webview::wk_webview(&pv) {
        Some((v, _)) => {
            mac::watch(v);
            crate::context_menu_key::give_to_screen(v);
            crate::ctrl_option_keys::watch(v, |_| false);
        }
        None => eprintln!("kisui-terminal: cannot keep the keys in the screen: no WKWebView"),
    })
}

pub use mac::has_keys;

mod mac {
    use std::ptr::NonNull;

    use block2::RcBlock;
    use objc2::rc::{Retained, Weak};
    use objc2::Message;
    use objc2_app_kit::{
        NSResponder, NSView, NSWindow, NSWindowDidBecomeKeyNotification,
        NSWindowDidExitFullScreenNotification,
    };
    use objc2_foundation::{NSNotification, NSNotificationCenter, NSOperationQueue};
    use objc2_web_kit::WKWebView;

    /// 画面 `screen` の Window を見張る。見張りは外さない（Window が無くなれば、知らせは来ない。Window も webview も、弱く持つ）。
    pub fn watch(screen: &WKWebView) {
        let Some(window) = screen.window() else {
            return;
        };
        window.setInitialFirstResponder(Some(screen));
        let screen = Weak::from_retained(&screen.retain());
        let on_key = {
            let screen = screen.clone();
            RcBlock::new(move |_: NonNull<NSNotification>| {
                let screen = screen.clone();
                later(move || give_back(&screen, None));
            })
        };
        let on_exit = RcBlock::new(move |_: NonNull<NSNotification>| {
            let had = screen
                .load()
                .and_then(|s| s.window())
                .and_then(|w| web_view_in(w.firstResponder()))
                .map(|v| Weak::from_retained(&v));
            let screen = screen.clone();
            // tao が自分の view にキーを向けるのは、この知らせのあと（メインスレッドの、後の順番）。知らせがどちらに先に届いても、
            // そのあとになるように、2 回後に回す
            later(move || {
                let (screen, had) = (screen.clone(), had.clone());
                later(move || give_back(&screen, had.as_ref()));
            });
        });
        // SAFETY: AppKit の、決まった名前
        let names = unsafe {
            [
                (NSWindowDidBecomeKeyNotification, &on_key),
                (NSWindowDidExitFullScreenNotification, &on_exit),
            ]
        };
        for (name, block) in names {
            // SAFETY: メインスレッドで、生きている Window を相手に見張りを足す。知らせは、出したスレッド（メインスレッド）で届く
            let token = unsafe {
                NSNotificationCenter::defaultCenter().addObserverForName_object_queue_usingBlock(
                    Some(name),
                    Some(&window),
                    None,
                    block,
                )
            };
            std::mem::forget(token);
        }
    }

    /// webview `v` が、Window のキーの行き先か。
    pub fn has_keys(v: &WKWebView) -> bool {
        v.window()
            .and_then(|w| web_view_in(w.firstResponder()))
            .is_some_and(|r| std::ptr::eq(&*r, v))
    }

    /// メインスレッドの、後の順番で動かす。
    fn later(f: impl Fn() + 'static) {
        let block = RcBlock::new(f);
        // SAFETY: メインスレッドで頼み、メインスレッドで動く（ブロックがほかのスレッドに渡らない）
        unsafe { NSOperationQueue::mainQueue().addOperationWithBlock(&block) };
    }

    /// 画面 `screen` の Window のキーの行き先が、webview でなければ、`had`（まだその Window に見えていれば）か画面に戻す。
    fn give_back(screen: &Weak<WKWebView>, had: Option<&Weak<WKWebView>>) {
        let Some(screen) = screen.load() else {
            return;
        };
        let Some(window) = screen.window() else {
            return;
        };
        if web_view_in(window.firstResponder()).is_some() {
            return;
        }
        let to = had
            .and_then(Weak::load)
            .filter(|v| is_shown_in(v, &window))
            .unwrap_or(screen);
        window.makeFirstResponder(Some(&to));
    }

    fn is_shown_in(v: &WKWebView, window: &NSWindow) -> bool {
        v.window().is_some_and(|w| std::ptr::eq(&*w, window)) && !v.isHiddenOrHasHiddenAncestor()
    }

    /// キーの行き先 `r` の webview（webview そのものか、その中の view なら）。
    fn web_view_in(r: Option<Retained<NSResponder>>) -> Option<Retained<WKWebView>> {
        let mut view = r?.downcast::<NSView>().ok();
        while let Some(v) = view {
            match v.downcast::<WKWebView>() {
                Ok(web) => return Some(web),
                // SAFETY: メインスレッドで、生きている view の親を読むだけ
                Err(v) => view = unsafe { v.superview() },
            }
        }
        None
    }
}
