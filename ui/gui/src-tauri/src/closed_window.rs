//! macOS：閉じた Window の本体（NSWindow）を、閉じた知らせ（`WindowEvent::Destroyed`）を片付け終えるまで残す。
//!
//! tao は、Window を NSWindow のアドレスで見分け、閉じた知らせを、閉じたあとの順番で届ける。その間に本体が無くなると、続けて作った
//! Window が同じアドレスになることがあり、前の Window の知らせで、新しい Window が閉じたことにされる（tauri の #16717）。
//! tao 0.37.1 までは、閉じた本体がずっと残っていた（見えない Window が、閉じるたびに 1 つ増える）ので、起きなかった。

use std::cell::{Cell, RefCell};
use std::collections::HashMap;

use block2::RcBlock;
use objc2::rc::Retained;
use objc2::{MainThreadMarker, Message};
use objc2_app_kit::NSWindow;
use objc2_foundation::NSOperationQueue;
use tauri::plugin::{Builder, TauriPlugin};
use tauri::{RunEvent, Window, WindowEvent, Wry};

thread_local! {
    /// 開いている Window のラベル → 本体。メインスレッドだけが触る
    static OPEN: RefCell<HashMap<String, Retained<NSWindow>>> = RefCell::default();
}

/// すべての Window の本体を、作ってから、閉じた知らせを片付け終えるまで持つ。
pub fn init() -> TauriPlugin<Wry> {
    Builder::new("closed-window")
        .on_window_ready(|w| hold(&w))
        .on_event(|_, e| {
            if let RunEvent::WindowEvent {
                label,
                event: WindowEvent::Destroyed,
                ..
            } = e
            {
                let_go(label);
            }
        })
        .build()
}

fn hold(w: &Window) {
    if MainThreadMarker::new().is_none() {
        eprintln!("kisui-terminal: cannot hold the window: not on the main thread");
        return;
    }
    let Ok(ptr) = w.ns_window() else {
        return;
    };
    // SAFETY: ns_window は、この Window の生きている NSWindow を指す。メインスレッドで使う
    let window = unsafe { &*ptr.cast::<NSWindow>() }.retain();
    OPEN.with(|o| o.borrow_mut().insert(w.label().to_string(), window));
}

/// 閉じた Window `label` の本体を手放す。tauri は、この知らせを配り終えてから Window を忘れるので、そのあとの順番で手放す。
fn let_go(label: &str) {
    let Some(window) = OPEN.with(|o| o.borrow_mut().remove(label)) else {
        return;
    };
    // ブロックそのものは、ほかのスレッドで捨てられることがあるので、本体は、動いたとき（メインスレッド）に手放す
    let window = Cell::new(Some(window));
    let block = RcBlock::new(move || drop(window.take()));
    // SAFETY: メインスレッドで頼み、メインスレッドで動く
    unsafe { NSOperationQueue::mainQueue().addOperationWithBlock(&block) };
}
