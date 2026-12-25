//! Window の地。Window を透かして後ろのデスクトップを見せ、画面の「リキッドグラスの面」（ui/gui/src/ui/components/Glass.tsx の
//! plate）と同じ場所に、Apple のリキッドグラスの view を敷く。決まりは docs/design/design-system.md の「リキッドグラス」。
//!
//! - WebView の CSS（`backdrop-filter`）は、Window の後ろのデスクトップをぼかせない。そこで、面の後ろに OS の view を置く：
//!   macOS 26 からは `NSGlassEffectView`、それより前は `NSVisualEffectView`。どちらも公開の API。
//! - 重なりは、下から「リキッドグラスの view → 画面（メインの webview）か、内蔵ブラウザのページ」。view は、いつもいちばん下に入れる。
//! - リキッドグラスの view は、面の形に丸く切る入れ物に入れ、入れ物より大きくする。使うのは、ぼかしだけ。view が自分の縁に描く光と影は、
//!   入れ物の外になり、出ない（縁の光は、画面が描く。glass.css）。理由は 2 つ：
//!   - 縁の光は、後ろの絵が替わっても、前の絵から作ったものが残ることがある（タブを替えると、面の縁に灰色の線が残った）。
//!   - この view の大きさを変えるのは重く、Window の大きさを変える間、毎コマ変えると、内蔵ブラウザのページの描き直しが遅れて、
//!     ページの端に白い隙間が見える。大きめに作っておき、足りなくなったときだけ `STEP` 刻みで変える。
//! - 面の場所は、画面が測って渡す（`window_plates`）。Window の中の座標への直し方と、Window の形が変わったときの追従は、
//!   内蔵ブラウザのページと同じ（browser_frame.rs）。
//! - フルスクリーンでは、後ろにデスクトップが無い（macOS は、黒い地の上に Window を置く）。画面は、出入りの知らせ
//!   （`window-fullscreen`）を受けて、画像を敷いた地に替え、面を 1 つも渡さない。
//! - 透ける Window の影は、AppKit が見えている形から作る。何も塗らないと、面の形の影が、面と面の間や Window の端のすき間に入り、
//!   面の縁に沿って暗い線が出る。そこで、Window 全体に、目に見えない濃さの地を塗り、影を Window の形にする（`solid_shape`）。
//!   クリップボードの履歴の Window は、余白に自分で影を描くので、塗らず、Window の影も使わない（clipboard_popup.rs）。
//! - macOS のほかは、Window を透かさない。画面は、いつも画像を敷く。

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Webview};

/// フルスクリーンに入る・出たことの知らせ（その Window の画面へ。中身は、フルスクリーンか）。
#[cfg(target_os = "macos")]
const EVENT_FULLSCREEN: &str = "window-fullscreen";

/// 確認用（main には入れない）：環境変数 `KISUI_TRY`（`,` 区切り）に、`name` があるか。
pub fn trying(name: &str) -> bool {
    static NAMES: std::sync::OnceLock<Vec<String>> = std::sync::OnceLock::new();
    NAMES
        .get_or_init(|| {
            let v = std::env::var("KISUI_TRY").unwrap_or_default();
            eprintln!("kisui-terminal: KISUI_TRY={v}");
            v.split(',').map(|s| s.trim().to_string()).collect()
        })
        .iter()
        .any(|n| n == name)
}

/// 確認用：ページを出した少し後に、面を描き直させる。
#[cfg(target_os = "macos")]
pub fn nudge(app: &AppHandle, label: &str) {
    if !trying("nudge") {
        return;
    }
    let (app, label) = (app.clone(), label.to_string());
    std::thread::spawn(move || {
        for _ in 0..2 {
            std::thread::sleep(std::time::Duration::from_millis(120));
            let label = label.clone();
            let _ = app.run_on_main_thread(move || mac::nudge(&label));
        }
    });
}

/// Window の地の決まり。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
pub struct Ground {
    /// 後ろのデスクトップが透けて見えるか
    desktop: bool,
    /// 今、フルスクリーンか
    fullscreen: bool,
}

/// 画面が測った面 1 つ（論理ピクセル。viewport の左上が原点）。
#[derive(Debug, Clone, Copy, PartialEq, Deserialize)]
pub struct Plate {
    pub x: f64,
    pub y: f64,
    pub w: f64,
    pub h: f64,
    /// 角の丸み
    pub r: f64,
    /// 幅を保つか（サイドバーの面。Window の幅が変わっても伸びない）
    pub fixed: bool,
}

/// 1 つの Window に置ける面の数の上限（サイドバーとグリッドの 2 つ。余裕を見ておく）。
const MAX_PLATES: usize = 8;

/// この Window の地の決まりを答え、フルスクリーンの出入りを知らせ始める。画面が、起動のときに 1 度だけ呼ぶ。
#[tauri::command]
pub fn window_ground(app: AppHandle, webview: Webview) -> Result<Ground, String> {
    crate::caller::from_ground_screen(&webview)?;
    #[cfg(target_os = "macos")]
    {
        let fullscreen = webview.window().is_fullscreen().unwrap_or(false);
        let label = webview.label().to_string();
        webview
            .with_webview(move |pv| {
                if let Some((v, _)) = crate::browser::wk_webview(&pv) {
                    if label != crate::clipboard_popup::LABEL {
                        mac::solid_shape(v);
                    }
                    mac::watch_fullscreen(app, label, v);
                }
            })
            .map_err(|e| e.to_string())?;
        Ok(Ground {
            desktop: true,
            fullscreen,
        })
    }
    #[cfg(not(target_os = "macos"))]
    {
        let _ = app;
        Ok(Ground {
            desktop: false,
            fullscreen: false,
        })
    }
}

/// 画面が測った面 `plates` に、リキッドグラスの view を合わせる（足りなければ足し、余れば外す）。`vw`×`vh` は、測ったときの
/// viewport の大きさ。macOS のほかは、何もしない。
#[tauri::command]
pub fn window_plates(webview: Webview, plates: Vec<Plate>, vw: f64, vh: f64) -> Result<(), String> {
    crate::caller::from_app_screen(&webview)?;
    if plates.len() > MAX_PLATES {
        return Err("too many plates".into());
    }
    place(&webview, &plates, vw, vh)
}

#[cfg(target_os = "macos")]
fn place(webview: &Webview, plates: &[Plate], vw: f64, vh: f64) -> Result<(), String> {
    use crate::browser_frame::Placement;

    let places = plates
        .iter()
        .map(|p| {
            Ok(Placement {
                r: valid_radius(p.r)?,
                fixed_w: p.fixed,
                ..Placement::new(p.x, p.y, p.w, p.h, vw, vh)?
            })
        })
        .collect::<Result<Vec<_>, String>>()?;
    let label = webview.label().to_string();
    webview
        .with_webview(move |pv| {
            if let Some((v, mtm)) = crate::browser::wk_webview(&pv) {
                mac::place(&label, v, mtm, &places);
            }
        })
        .map_err(|e| e.to_string())
}

#[cfg(not(target_os = "macos"))]
fn place(_: &Webview, plates: &[Plate], _: f64, _: f64) -> Result<(), String> {
    for p in plates {
        valid_radius(p.r)?;
    }
    Ok(())
}

/// 画面から来た角の丸み。数でないもの・負の数は断る。
pub fn valid_radius(r: f64) -> Result<f64, String> {
    if r.is_finite() && r >= 0.0 {
        Ok(r)
    } else {
        Err("invalid radius".into())
    }
}

/// `n` を下回らない、いちばん小さい `step` の倍数。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
fn stepped(n: f64, step: f64) -> f64 {
    (n / step).ceil() * step
}

/// Window の端から `margin` 空けて、面を 1 つ敷く（クリップボードの履歴の Window。clipboard_popup.rs）。`r` は角の丸み。
#[cfg(target_os = "macos")]
pub fn fill(webview: &Webview, r: f64, margin: f64) -> tauri::Result<()> {
    webview.with_webview(move |pv| {
        if let Some((v, mtm)) = crate::browser::wk_webview(&pv) {
            mac::fill(v, mtm, r, margin);
        }
    })
}

#[cfg(target_os = "macos")]
mod mac {
    use std::cell::RefCell;
    use std::collections::HashMap;
    use std::ptr::NonNull;

    use block2::RcBlock;
    use objc2::rc::Retained;
    use objc2::runtime::AnyClass;
    use objc2::MainThreadMarker;
    use objc2_app_kit::{
        NSAutoresizingMaskOptions, NSColor, NSGlassEffectView, NSGlassEffectViewStyle, NSView,
        NSVisualEffectBlendingMode, NSVisualEffectMaterial, NSVisualEffectState,
        NSVisualEffectView, NSWindowDidExitFullScreenNotification, NSWindowOrderingMode,
        NSWindowWillEnterFullScreenNotification,
    };
    use objc2_foundation::{
        NSInsetRect, NSNotification, NSNotificationCenter, NSPoint, NSRect, NSSize,
    };
    use tauri::{AppHandle, Emitter};

    use crate::browser_frame::{self, Placement};

    thread_local! {
        /// 画面の webview のラベル → その Window に敷いた view（面の順）。メインスレッドだけが触る
        static PLATES: RefCell<HashMap<String, Vec<Retained<NSView>>>> = RefCell::default();
    }

    /// 面 `i` を、browser_frame.rs が覚えるときの名前（タブの id と重ならない形）。
    fn key(label: &str, i: usize) -> String {
        format!("plate {label} {i}")
    }

    /// リキッドグラスの view を、入れ物の外へはみ出させる幅（点）。view が縁に描く光と影が、入れ物の中に入らない広さ。
    const BLEED: f64 = 32.0;
    /// リキッドグラスの view の大きさの刻み（点）。
    const STEP: f64 = 256.0;

    pub fn place(label: &str, screen: &NSView, mtm: MainThreadMarker, places: &[Placement]) {
        if super::trying("noglass") {
            return;
        }
        // SAFETY: メインスレッドで、生きている view の親を読むだけ
        let Some(parent) = (unsafe { screen.superview() }) else {
            return;
        };
        let views = PLATES.with(|p| {
            let mut p = p.borrow_mut();
            let views = p.entry(label.to_string()).or_default();
            // 前に同じラベルだった Window の view が残っていたら、使わない
            views.retain(|v| {
                // SAFETY: メインスレッドで、生きている view の親を読むだけ
                unsafe { v.superview() }.is_some_and(|s| std::ptr::eq(&*s, &*parent))
            });
            for (i, v) in views.drain(places.len().min(views.len())..).enumerate() {
                browser_frame::forget_view(&key(label, places.len() + i));
                v.removeFromSuperview();
            }
            while views.len() < places.len() {
                let v = plate(mtm);
                parent.addSubview_positioned_relativeTo(&v, NSWindowOrderingMode::Below, None);
                views.push(v);
            }
            views.clone()
        });
        browser_frame::set_screen(label, screen);
        for (i, (v, p)) in views.iter().zip(places).enumerate() {
            round(v, p.r);
            browser_frame::place_view(&key(label, i), label, v, *p, Some(fit));
        }
    }

    /// Window 全体に、目に見えない濃さの地を塗る。影の形が、面の形ではなく Window の形になる（このファイルの先頭）。
    pub fn solid_shape(screen: &NSView) {
        let Some(window) = screen.window() else {
            return;
        };
        // 8 ビットの色で 0 に丸められない、いちばん薄い濃さ
        window.setBackgroundColor(Some(&NSColor::colorWithWhite_alpha(1.0, 1.0 / 255.0)));
        if super::trying("noshadow") {
            window.setHasShadow(false);
        }
        window.invalidateShadow();
    }

    pub fn fill(screen: &NSView, mtm: MainThreadMarker, r: f64, margin: f64) {
        // SAFETY: メインスレッドで、生きている view の親を読むだけ
        let Some(parent) = (unsafe { screen.superview() }) else {
            return;
        };
        let v = plate(mtm);
        round(&v, r);
        v.setFrame(NSInsetRect(parent.bounds(), margin, margin));
        fit(&v);
        v.setAutoresizingMask(
            NSAutoresizingMaskOptions::ViewWidthSizable
                | NSAutoresizingMaskOptions::ViewHeightSizable,
        );
        parent.addSubview_positioned_relativeTo(&v, NSWindowOrderingMode::Below, None);
    }

    /// 面 1 つの view を作る：丸く切る入れ物と、その中のリキッドグラスの view。明るさは、Window の外観（Mac のライト・ダーク）に
    /// 付いて変わる。
    fn plate(mtm: MainThreadMarker) -> Retained<NSView> {
        let clip = NSView::new(mtm);
        clip.setAutoresizesSubviews(false);
        clip.addSubview(&blur(mtm));
        clip
    }

    fn blur(mtm: MainThreadMarker) -> Retained<NSView> {
        // macOS 26 より前には、クラスが無い
        if AnyClass::get(c"NSGlassEffectView").is_some() && !super::trying("effect") {
            let v = NSGlassEffectView::new(mtm);
            // 後ろの形と色が、よく透ける方
            v.setStyle(NSGlassEffectViewStyle::Clear);
            v.setCornerRadius(0.0);
            return Retained::into_super(v);
        }
        let v = NSVisualEffectView::new(mtm);
        v.setMaterial(NSVisualEffectMaterial::HUDWindow);
        v.setBlendingMode(NSVisualEffectBlendingMode::BehindWindow);
        // Window にキーが無い間も、同じ見え方にする
        v.setState(NSVisualEffectState::Active);
        v.setWantsLayer(true);
        Retained::into_super(v)
    }

    pub fn nudge(label: &str) {
        PLATES.with(|p| {
            for v in p.borrow().get(label).into_iter().flatten() {
                for v in v.subviews() {
                    v.setAlphaValue(if v.alphaValue() == 1.0 { 0.99 } else { 1.0 });
                }
            }
        });
    }

    /// 面 `plate` の角を丸める。
    fn round(plate: &NSView, r: f64) {
        browser_frame::round_corners(plate, r, browser_frame::Corners::All);
        for v in plate.subviews() {
            if super::trying("osedge") {
                if let Some(g) = v.downcast_ref::<NSGlassEffectView>() {
                    g.setCornerRadius(r);
                }
            }
            if v.downcast_ref::<NSVisualEffectView>().is_some() {
                browser_frame::round_corners(&v, r, browser_frame::Corners::All);
            }
        }
    }

    /// 中の view の大きさを、面 `plate` の今の大きさに合わせる。
    fn fit(plate: &NSView) {
        let b = plate.bounds();
        for v in plate.subviews() {
            let want = if v.downcast_ref::<NSVisualEffectView>().is_some() {
                b
            } else {
                let bleed = if super::trying("osedge") { 0.0 } else { BLEED };
                let step = if super::trying("everyframe") || bleed == 0.0 {
                    1.0
                } else {
                    STEP
                };
                let over = |n: f64| super::stepped(n + 2.0 * bleed, step);
                NSRect::new(
                    NSPoint::new(-bleed, -bleed),
                    NSSize::new(over(b.size.width), over(b.size.height)),
                )
            };
            if v.frame() != want {
                v.setFrame(want);
            }
        }
    }

    /// 画面 `view` の Window が、フルスクリーンに入る・出たことを、その画面に知らせる。入るときは、動き出す前に知らせる
    /// （デスクトップが見えなくなる前に、画像の地に替えられるように）。見張りは外さない（Window が無くなれば、知らせは来ない）。
    pub fn watch_fullscreen(app: AppHandle, label: String, view: &NSView) {
        let Some(window) = view.window() else {
            return;
        };
        // SAFETY: AppKit の、決まった名前
        let names = unsafe {
            [
                (NSWindowWillEnterFullScreenNotification, true),
                (NSWindowDidExitFullScreenNotification, false),
            ]
        };
        for (name, on) in names {
            let (app, label) = (app.clone(), label.clone());
            let block = RcBlock::new(move |_: NonNull<NSNotification>| {
                let _ = app.emit_to(label.as_str(), super::EVENT_FULLSCREEN, on);
            });
            // SAFETY: メインスレッドで、生きている Window を相手に見張りを足す
            let token = unsafe {
                NSNotificationCenter::defaultCenter().addObserverForName_object_queue_usingBlock(
                    Some(name),
                    Some(&window),
                    None,
                    &block,
                )
            };
            std::mem::forget(token);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_radius_is_a_number_that_is_not_negative() {
        assert_eq!(valid_radius(18.0), Ok(18.0));
        assert_eq!(valid_radius(0.0), Ok(0.0));
        assert!(valid_radius(-1.0).is_err());
        assert!(valid_radius(f64::NAN).is_err());
    }

    #[test]
    fn the_blur_changes_its_size_only_in_steps() {
        assert_eq!(stepped(256.0, 256.0), 256.0);
        assert_eq!(stepped(256.5, 256.0), 512.0);
        assert_eq!(stepped(500.0, 256.0), 512.0);
    }
}
