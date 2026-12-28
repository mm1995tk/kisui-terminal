//! macOS の view（リキッドグラスと WKWebView）を、GPUI の要素として置く。GPUI は、どちらも自分の描いたものの下に敷き、
//! 置いた所だけを空けて見せる。

use gpui_kit::{App, NativeView, Window};
use objc2::{
    class,
    encode::{Encode, Encoding},
    msg_send,
    rc::{Allocated, Retained},
    runtime::{AnyClass, AnyObject},
};
use std::{ffi::CString, ptr::NonNull};

#[link(name = "WebKit", kind = "framework")]
unsafe extern "C" {}

/// どの角を丸めるか（CACornerMask）。
#[derive(Clone, Copy)]
pub enum Corners {
    Top = 0b1100,
    Bottom = 0b0011,
    All = 0b1111,
}

#[repr(C)]
#[derive(Clone, Copy)]
struct Rect {
    x: f64,
    y: f64,
    w: f64,
    h: f64,
}

// SAFETY: CGRect と同じ並び
unsafe impl Encode for Rect {
    const ENCODING: Encoding = Encoding::Struct(
        "CGRect",
        &[
            Encoding::Struct("CGPoint", &[f64::ENCODING, f64::ENCODING]),
            Encoding::Struct("CGSize", &[f64::ENCODING, f64::ENCODING]),
        ],
    );
}

/// リキッドグラスの view が自分の縁に描く光と影を、面の外へ出す幅。kisui の window_ground.rs と同じ。
const BLEED: f64 = 32.0;

/// リキッドグラスの面。`clear` は、後ろがよく透ける方。
pub fn glass(
    radius: f64,
    corners: Corners,
    clear: bool,
    window: &mut Window,
    cx: &mut App,
) -> Option<NativeView> {
    let class = AnyClass::get(c"NSGlassEffectView")?;
    // SAFETY: Window を開くのはメインスレッド。view は作ったばかりで、どの親にも入っていない
    unsafe {
        let start = Rect {
            x: 0.0,
            y: 0.0,
            w: 256.0,
            h: 256.0,
        };
        let clip: Allocated<AnyObject> = msg_send![class!(NSView), alloc];
        let clip: Retained<AnyObject> = msg_send![clip, initWithFrame: start];
        round(&clip, radius, corners);
        let bleed = Rect {
            x: -BLEED,
            y: -BLEED,
            w: start.w + 2.0 * BLEED,
            h: start.h + 2.0 * BLEED,
        };
        let view: Allocated<AnyObject> = msg_send![class, alloc];
        let view: Retained<AnyObject> = msg_send![view, initWithFrame: bleed];
        let _: () = msg_send![&*view, setStyle: clear as isize];
        let _: () = msg_send![&*view, setCornerRadius: 0.0f64];
        // 幅と高さが、入れ物に付いて変わる（NSViewWidthSizable | NSViewHeightSizable）
        let _: () = msg_send![&*view, setAutoresizingMask: 0b10010usize];
        let _: () = msg_send![&*clip, addSubview: &*view];
        attach(&clip, window, cx)
    }
}

/// `url` を開いた WKWebView。
pub fn page(url: &str, radius: f64, window: &mut Window, cx: &mut App) -> Option<NativeView> {
    let url = CString::new(url).ok()?;
    // SAFETY: Window を開くのはメインスレッド。view は作ったばかりで、どの親にも入っていない
    unsafe {
        let view: Allocated<AnyObject> = msg_send![class!(WKWebView), alloc];
        let view: Retained<AnyObject> = msg_send![view, init];
        round(&view, radius, Corners::Bottom);
        let text: Retained<AnyObject> =
            msg_send![class!(NSString), stringWithUTF8String: url.as_ptr()];
        let url: Option<Retained<AnyObject>> = msg_send![class!(NSURL), URLWithString: &*text];
        let request: Retained<AnyObject> = msg_send![class!(NSURLRequest), requestWithURL: &*url?];
        let _: *mut AnyObject = msg_send![&*view, loadRequest: &*request];
        attach(&view, window, cx)
    }
}

/// # Safety
/// `view` は NSView で、メインスレッドで呼ぶ。
unsafe fn round(view: &AnyObject, radius: f64, corners: Corners) {
    unsafe {
        let _: () = msg_send![view, setWantsLayer: true];
        let layer: *mut AnyObject = msg_send![view, layer];
        let _: () = msg_send![layer, setCornerRadius: radius];
        let _: () = msg_send![layer, setMaskedCorners: corners as usize];
        let _: () = msg_send![layer, setMasksToBounds: true];
    }
}

/// # Safety
/// `view` は、どの親にも入っていない NSView で、メインスレッドで呼ぶ。
unsafe fn attach(view: &AnyObject, window: &mut Window, cx: &mut App) -> Option<NativeView> {
    match unsafe { NativeView::new(NonNull::from(view).cast(), window, cx) } {
        Ok(view) => Some(view),
        Err(e) => {
            eprintln!("cannot attach a native view: {e:#}");
            None
        }
    }
}
