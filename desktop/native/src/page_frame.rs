//! 内蔵ブラウザのタブのページ（子の webview）を、Window のどこに置くか。座標の扱いは、すべてここで決める（#442）。
//!
//! 画面（タブを持っている Window の画面の DOM）は、ページを出す四角を「viewport の左上からの論理ピクセル」で測り、測ったときの
//! viewport の大きさと一緒に渡す（`Placement`。`browser_open`・`browser_bounds`・`detached_browser_bounds`）。ここは、それを
//! Window の中の場所に直して置く。
//!
//! タブを持っている Window は、Main Window か Detached Window（#608）。どの画面を基準に置くかは、ページごとに決まる
//! （`place` の `screen`。その Window の画面の webview のラベル）。
//!
//! macOS の決まり（`mac`）:
//! - **数える座標**は、Window の座標（原点は Window の左下、y は上向き。点）。画面の view の枠も、ページの view の枠も、いったん Window の座標に
//!   直してから比べる。view の親がどれか・親の高さがいくつか・親の向き（flipped か）には頼らない
//!   （wry の `set_position`・`set_size` は「親の view の高さ」から数えるので、macOS では使わない）。
//! - **DOM の原点**（viewport が Window のどこにあるか）は、画面の view の枠と、画面が測った viewport の大きさから決める。
//!   viewport は view の左下に付いていて、view の方が大きい分（`Excess`）は、上と右の余白と見る（WebKit が中身を下げるのは
//!   上からだけ。タイトルバーの下に入った分など）。大きさが同じなら、viewport は view の枠そのもの。
//!   view の安全な領域（`safeAreaInsets`）は、WebKit が中身を下げるとは限らないので、決めるのには使わない（ログに出すだけ）。
//! - **ページの四角**は、viewport の 4 辺からの余白で持つ（`page_in_window`）。Window の形が変わって画面の view の枠が変わると、
//!   viewport も同じだけ変わるものとして、余白を保ったまま置き直す。置き直すのは、画面の view の枠が変わったという AppKit の
//!   知らせ（`NSViewFrameDidChangeNotification`）を受けたとき。画面からの送り直しも、待ち時間も要らない。
//!   画面が測り直した場所は、そのあとで届いて、同じ決まりで置き直される。
//!   Window の端をドラッグしている間に届いた場所では、余白を決め直さない（測ってから届くまでに view が大きくなった分を、
//!   余白と取り違えないように）。
//! - ページの view は、AppKit に動かさせない（自動リサイズを切る）。ページを動かすのは、ここだけ。
//!
//! - ページの角（Main Window では、URL バーのある上を除いた、下の 2 つの角）は、画面が渡した半径（`Placement::r`）で丸める
//!   （Pane の角に沿わせる）。
//!
//! - Window の大きさを変える間、ページの中身は、枠より 1〜2 コマ遅れて描かれる（WebKit は、ページを別のプロセスで描く）。まだ描かれて
//!   いない所には、WebKit が塗る地（ライトでは白、ダークでは黒）が見える。そこが目立たないように、ページの中身の後ろに、
//!   ページの地と同じ色の view を敷く（`mac::back`）。
//!
//! Window の地のリキッドグラスの view（window_ground.rs）も、同じ決まりで置く。
//!
//! Linux は、画面の上に重ねて置く（page_stage.rs）。画面の左上から数えるので、画面の測り方とそのまま合う。Window の形が変わったら、
//! 画面が測り直して送る。
//!
//! ほかの OS は、wry の数え方（Window の中身の左上から）がそのまま画面の測り方と合うので、wry に渡すだけ。

use tauri::{AppHandle, Webview};

/// 画面（タブを持っている Window の画面の DOM）が測った、ページを出す四角（論理ピクセル。viewport の左上が原点、y は下向き）と、
/// そのときの viewport の大きさ（`vw`×`vh`）。
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Placement {
    pub x: f64,
    pub y: f64,
    pub w: f64,
    pub h: f64,
    pub vw: f64,
    pub vh: f64,
    /// 角の丸み（macOS だけ）。`new` は 0 にする
    pub r: f64,
    /// 画面の view の大きさが変わったときの変わり方。`new` は、4 辺からの余白を保つ形にする
    pub grow: Grow,
    /// 画面の中身（DOM）の後ろに敷くものか（Window の地のリキッドグラスの view）。画面の描き直しが追いつくまで、画面の中身より
    /// 外に出ないように置く（`behind_in_window`）。`new` は false にする
    pub behind: bool,
}

/// 画面の view の大きさが変わったとき、置いたものの場所と大きさが、変わった分のどれだけの割合で変わるか。
#[derive(Debug, Clone, Copy, PartialEq, serde::Deserialize)]
pub struct Grow {
    pub x: f64,
    pub y: f64,
    pub w: f64,
    pub h: f64,
}

impl Grow {
    /// 4 辺からの余白を保つ（内蔵ブラウザのページ）
    const FILL: Grow = Grow {
        x: 0.0,
        y: 0.0,
        w: 1.0,
        h: 1.0,
    };

    /// 画面から来た割合を受ける。0〜1 でないものは断る。
    pub fn valid(self) -> Result<Self, String> {
        if [self.x, self.y, self.w, self.h]
            .iter()
            .all(|n| (0.0..=1.0).contains(n))
        {
            Ok(self)
        } else {
            Err("invalid growth".into())
        }
    }
}

impl Placement {
    /// 画面から来た数を受ける。数でないもの（NaN・無限大）と、負の大きさは断る。ページの大きさは 1 以上にする。
    pub fn new(x: f64, y: f64, w: f64, h: f64, vw: f64, vh: f64) -> Result<Self, String> {
        let ok = [x, y, w, h, vw, vh].iter().all(|n| n.is_finite());
        if !ok || vw < 0.0 || vh < 0.0 {
            return Err("invalid place".into());
        }
        Ok(Self {
            x,
            y,
            w: w.max(1.0),
            h: h.max(1.0),
            vw,
            vh,
            r: 0.0,
            grow: Grow::FILL,
            behind: false,
        })
    }
}

/// Window の座標（原点は Window の左下、y は上向き。点）での枠。`x`・`y` は枠の左下。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
#[derive(Debug, Clone, Copy, PartialEq)]
struct WindowRect {
    x: f64,
    y: f64,
    w: f64,
    h: f64,
}

/// 画面の view の大きさのうち、viewport に入っていない分（点）。viewport は view の左下に付いていると見るので、右と上。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
#[derive(Debug, Clone, Copy, PartialEq, Default)]
struct Excess {
    right: f64,
    top: f64,
}

/// これより小さい食い違いは、余白と見ない。画面が渡す viewport の大きさは、整数の CSS ピクセルに表示の大きさ（2 倍まで）を
/// 掛けて丸めた数なので、余白が無くても 2.5 ピクセルまでずれる。タイトルバー（28 以上）とは取り違えない。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
const EXCESS_MIN: f64 = 4.0;

/// 画面の view の大きさ（`view_w`×`view_h`）と、画面が測った viewport の大きさから、viewport に入っていない分を決める。
/// viewport の方が大きい・ほぼ同じなら、余白は無い。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
fn excess(view_w: f64, view_h: f64, p: &Placement) -> Excess {
    let part = |view: f64, viewport: f64| {
        let d = view - viewport;
        if d < EXCESS_MIN {
            0.0
        } else {
            d
        }
    };
    Excess {
        right: part(view_w, p.vw),
        top: part(view_h, p.vh),
    }
}

/// ページの枠（Window の座標）。`view` は画面の view の、今の枠（Window の座標）。`e` は、画面が場所を測ったときの余白。
///
/// viewport は、`view` から余白（上・右）を除いた所。ページは、viewport の 4 辺から、画面が測った余白だけ内側。
/// 画面が測ったあとで `view` の大きさが変わっていれば、変わった分を `p.grow` の割合で受ける（ページは、4 辺の余白を保って伸び縮みする）。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
fn page_in_window(view: WindowRect, e: Excess, p: &Placement) -> WindowRect {
    let area_h = view.h - e.top;
    let (dw, dh) = (view.w - e.right - p.vw, area_h - p.vh);
    let (left, top) = (p.x + dw * p.grow.x, p.y + dh * p.grow.y);
    let (w, h) = (p.w + dw * p.grow.w, p.h + dh * p.grow.h);
    WindowRect {
        x: view.x + left,
        y: view.y + area_h - top - h,
        w: w.max(1.0),
        h: h.max(1.0),
    }
}

/// 画面の描き直しが、画面の view の大きさに遅れる時間の見積もり。WebKit は、大きさが変わると、画面を 1〜3 コマあとに描き直す。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
const REDRAW: std::time::Duration = std::time::Duration::from_millis(60);

/// 画面の中身の後ろに敷くもの（`Placement::behind`）の枠（Window の座標）。`recent` は、`REDRAW` の間に画面の view がとった大きさ。
///
/// 見えている画面の中身は、そのどれかの大きさで描いたもの。どの大きさで描いた中身の後ろにも収まるように、それぞれの枠の重なる所だけに
/// 置く。大きさが変わる間、枠が中身より先に動いて、外にはみ出して見えないようにするため。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
fn behind_in_window(
    view: WindowRect,
    e: Excess,
    p: &Placement,
    recent: &[(f64, f64)],
) -> WindowRect {
    // 描き直す前の中身は、view の左上に付いたまま見えるので、上の端からの距離でそろえる
    let top_of = |v: &WindowRect, r: &WindowRect| v.y + v.h - (r.y + r.h);
    let now = page_in_window(view, e, p);
    let (mut left, mut top) = (now.x, top_of(&view, &now));
    let (mut right, mut bottom) = (now.x + now.w, top + now.h);
    for &(w, h) in recent {
        let was = WindowRect { w, h, ..view };
        let r = page_in_window(was, e, p);
        let t = top_of(&was, &r);
        left = left.max(r.x);
        top = top.max(t);
        right = right.min(r.x + r.w);
        bottom = bottom.min(t + r.h);
    }
    let h = (bottom - top).max(1.0);
    WindowRect {
        x: left,
        y: view.y + view.h - top - h,
        w: (right - left).max(1.0),
        h,
    }
}

/// タブのページ `v` を、画面 `screen`（タブを持っている Window の画面の webview のラベル）が測った場所 `p` に置く。
/// macOS では、その Window の形が変わったら自分で置き直すように覚える。
#[cfg(target_os = "macos")]
pub fn place(
    app: &AppHandle,
    v: &Webview,
    tab: &str,
    screen: &str,
    p: Placement,
) -> Result<(), String> {
    use tauri::Manager;

    let s = app
        .get_webview(screen)
        .ok_or_else(|| "no screen webview".to_string())?;
    // 閉包はメインスレッドで、頼んだ順に動く。先に画面の view を覚え、次にページを置く
    let label = screen.to_string();
    s.with_webview(move |pv| match crate::webview::wk_webview(&pv) {
        Some((sv, _)) => mac::set_screen(&label, sv),
        None => mac::log_skipped("the screen's view was not found"),
    })
    .map_err(|e| e.to_string())?;
    let (tab, label) = (tab.to_string(), screen.to_string());
    v.with_webview(move |pv| match crate::webview::wk_webview(&pv) {
        Some((cv, _)) => {
            // Main Window のページの上には、URL バーがある。Detached Window のページは、Pane いっぱいに出す
            let corners = if label == crate::caller::MAIN {
                mac::Corners::Bottom
            } else {
                mac::Corners::All
            };
            mac::round_corners(cv, p.r, corners);
            mac::back(cv);
            mac::place(&tab, &label, cv, p, Some(mac::tint_back));
        }
        None => mac::log_skipped("the page's view was not found"),
    })
    .map_err(|e| e.to_string())
}

/// タブのページ `v` を、画面が測った場所 `p` に重ねる（page_stage.rs）。ページは、タブを持っている Window の中にある
/// （`reparent` で移してある）。
#[cfg(target_os = "linux")]
pub fn place(_: &AppHandle, v: &Webview, tab: &str, _: &str, p: Placement) -> Result<(), String> {
    let tab = tab.to_string();
    v.with_webview(move |pv| {
        if let Err(e) = crate::page_stage::put(&pv.inner(), &p) {
            eprintln!("kisui-terminal: cannot place the page of the tab {tab}: {e}");
        }
    })
    .map_err(|e| e.to_string())
}

/// タブのページ `v` を、画面が測った場所 `p` に置く。wry の数え方（Window の中身の左上から）が、画面の測り方と合う。
/// ページは、タブを持っている Window の中にある（`reparent` で移してある）ので、どの画面かは要らない。
#[cfg(not(any(target_os = "linux", target_os = "macos")))]
pub fn place(_: &AppHandle, v: &Webview, _: &str, _: &str, p: Placement) -> Result<(), String> {
    use tauri::{LogicalPosition, LogicalSize};

    v.set_position(LogicalPosition::new(p.x, p.y))
        .map_err(|e| e.to_string())?;
    v.set_size(LogicalSize::new(p.w, p.h))
        .map_err(|e| e.to_string())
}

/// 画面が測った場所に、webview でない view を置く（Window の地のリキッドグラスの view。window_ground.rs）。
#[cfg(target_os = "macos")]
pub use mac::{forget as forget_view, place as place_view, round_corners, set_screen, Corners};

/// Linux：Window `label` の画面の上に、ページを重ねられるようにする。Window を作ったあと、見せる前に 1 回だけ呼ぶ。
#[cfg(target_os = "linux")]
pub fn prepare_screen(app: &AppHandle, label: &str) -> tauri::Result<()> {
    use tauri::Manager;

    let Some(screen) = app.get_webview(label) else {
        eprintln!("kisui-terminal: cannot lay pages over the screen: no webview {label}");
        return Ok(());
    };
    screen.with_webview(|pv| crate::page_stage::prepare(&pv.inner()))
}

/// 閉じた Window の画面を忘れる（macOS。その画面を基準に置いていたページも忘れる）。
pub fn forget_screen(app: &AppHandle, screen: &str) {
    #[cfg(target_os = "macos")]
    {
        let screen = screen.to_string();
        if let Err(e) = app.run_on_main_thread(move || mac::forget_screen(&screen)) {
            eprintln!("kisui-terminal: cannot forget the screen's view: {e}");
        }
    }
    #[cfg(not(target_os = "macos"))]
    let _ = (app, screen);
}

/// 閉じたタブ・ほかの Window へ移したタブを忘れる（macOS。Window の形が変わっても、もう置き直さない。次に置くまで）。
pub fn forget(app: &AppHandle, tab: &str) {
    #[cfg(target_os = "macos")]
    {
        let tab = tab.to_string();
        if let Err(e) = app.run_on_main_thread(move || mac::forget(&tab)) {
            eprintln!("kisui-terminal: cannot forget the page's place: {e}");
        }
    }
    #[cfg(not(target_os = "macos"))]
    let _ = (app, tab);
}

/// macOS：ページの view を置く。すべてメインスレッドで動く（覚えは、メインスレッドだけが持つ）。
#[cfg(target_os = "macos")]
mod mac {
    use std::cell::RefCell;
    use std::collections::HashMap;
    use std::ptr::NonNull;
    use std::sync::Mutex;
    use std::time::Instant;

    use block2::RcBlock;
    use objc2::rc::Retained;
    use objc2::runtime::{AnyObject, NSObjectProtocol, ProtocolObject};
    use objc2::{define_class, msg_send, MainThreadMarker, MainThreadOnly, Message};
    use objc2_app_kit::{
        NSAutoresizingMaskOptions, NSView, NSViewFrameDidChangeNotification, NSWindowOrderingMode,
    };
    use objc2_foundation::{NSNotification, NSNotificationCenter, NSPoint, NSRect, NSSize};
    use objc2_web_kit::WKWebView;

    use super::{behind_in_window, excess, page_in_window, Excess, Placement, WindowRect, REDRAW};

    /// view の枠を変えた後にすること（中身の大きさを、自分で決める view だけ）。
    pub type Moved = Option<fn(&NSView)>;

    /// 置いているページ 1 つ。
    struct Page {
        view: Retained<NSView>,
        /// 基準にする画面（タブを持っている Window の画面の webview のラベル。`Placed::screens` の鍵）
        screen: String,
        place: Placement,
        /// 画面が場所を測ったときの、画面の view の余白（次に画面が測るまで、変わらないものとして使う）
        excess: Excess,
        moved: Moved,
    }

    /// ページを置く基準にする画面 1 つ。
    struct Screen {
        view: Retained<NSView>,
        /// 画面の view と、その親の view の枠の見張り
        _watches: Vec<Watch>,
    }

    /// view の枠の見張り。捨てると、外れる。
    struct Watch(Retained<ProtocolObject<dyn NSObjectProtocol>>);

    impl Drop for Watch {
        fn drop(&mut self) {
            let token: &ProtocolObject<dyn NSObjectProtocol> = &self.0;
            // SAFETY: `watch` が受け取った印を、1 度だけ返す
            unsafe { NSNotificationCenter::defaultCenter().removeObserver(token.as_ref()) };
        }
    }

    #[derive(Default)]
    struct Placed {
        /// 画面の webview のラベル（Main Window と、タブを置いた Detached Window）→ 画面
        screens: HashMap<String, Screen>,
        pages: HashMap<String, Page>,
        /// 画面の webview のラベル → 画面の view が近ごろとった大きさ（古い順。最後が今の大きさ）と、その大きさで
        /// なくなった時刻（今の大きさなら None）
        sizes: HashMap<String, Vec<(f64, f64, Option<Instant>)>>,
    }

    impl Placed {
        /// 画面 `label` の view の今の枠を覚え、`REDRAW` の間にとった、ほかの大きさを答える。
        fn recent(&mut self, label: &str, area: WindowRect) -> Vec<(f64, f64)> {
            let now = Instant::now();
            let sizes = self.sizes.entry(label.to_string()).or_default();
            sizes.retain(|(_, _, end)| end.is_none_or(|t| now.duration_since(t) < REDRAW));
            if sizes
                .last()
                .is_none_or(|s| (s.0, s.1) != (area.w, area.h) || s.2.is_some())
            {
                if let Some(last) = sizes.last_mut() {
                    last.2.get_or_insert(now);
                }
                sizes.push((area.w, area.h, None));
            }
            sizes[..sizes.len() - 1]
                .iter()
                .map(|s| (s.0, s.1))
                .collect()
        }
    }

    thread_local! {
        static PLACED: RefCell<Placed> = RefCell::default();
    }

    /// 画面 `label` の view を覚え、その枠（と、親の view の枠）が変わったら、ページを置き直すようにする。同じ view なら何もしない。
    pub fn set_screen(label: &str, view: &NSView) {
        let same = PLACED.with(|p| {
            p.borrow()
                .screens
                .get(label)
                .is_some_and(|s| std::ptr::eq(&*s.view, view))
        });
        if same {
            return;
        }
        let mut watches = vec![watch(view)];
        // SAFETY: メインスレッドで、生きている view の親を読むだけ
        if let Some(parent) = unsafe { view.superview() } {
            watches.push(watch(&parent));
        }
        let screen = Screen {
            view: view.retain(),
            _watches: watches,
        };
        // 前の画面の後始末は、覚えを書き換え終わってから
        let old = PLACED.with(|p| p.borrow_mut().screens.insert(label.to_string(), screen));
        drop(old);
    }

    /// view の枠が変わったら、ページを置き直す。見張りは、画面を忘れるとき（`forget_screen`）に外す。AppKit は、見張る相手を番地で
    /// 見分ける。外さないと、Window を閉じたあと、同じ番地に作られた別の view（内蔵ブラウザのページなど）の枠が変わったときにも呼ばれる。
    fn watch(view: &NSView) -> Watch {
        view.setPostsFrameChangedNotifications(true);
        let block = RcBlock::new(|_: NonNull<NSNotification>| follow());
        // SAFETY: メインスレッドで、生きている view を相手に見張りを足す。ブロックは、メインスレッドだけの覚えを読む
        // （queue が無いので、知らせを出したスレッド、つまり view の枠を変えたメインスレッドで呼ばれる）
        Watch(unsafe {
            NSNotificationCenter::defaultCenter().addObserverForName_object_queue_usingBlock(
                Some(NSViewFrameDidChangeNotification),
                Some(view),
                None,
                &block,
            )
        })
    }

    /// ページの view を、画面 `label` が測った場所に置き、覚える。
    pub fn place(tab: &str, label: &str, view: &NSView, p: Placement, moved: Moved) {
        // ページを動かすのは、ここだけにする（wry は、親の大きさが変わると上の端に付いて動くようにしている）
        view.setAutoresizingMask(NSAutoresizingMaskOptions::empty());
        let Some(screen) = PLACED.with(|pl| pl.borrow().screens.get(label).map(|s| s.view.clone()))
        else {
            log_skipped("the screen's view is not known");
            return;
        };
        let Some(area) = frame_in_window(&screen) else {
            log_skipped("the screen's view has no parent");
            return;
        };
        // Window の端をドラッグしている間は、余白を決め直さない。画面が測った viewport の大きさは、native 側に届くまでに古くなるので、
        // その間に view が大きくなった分を、上の余白と取り違える（ページと URL バーの間にすき間が空く）。
        // ドラッグでは余白（タイトルバーの分など）は変わらないので、覚えている余白を使う
        // ほかの Window から移ってきたページの余白は、前の Window のものなので使わない
        let kept = if screen.inLiveResize() {
            PLACED.with(|pl| {
                pl.borrow()
                    .pages
                    .get(tab)
                    .filter(|page| page.screen == label)
                    .map(|page| page.excess)
            })
        } else {
            None
        };
        let e = kept.unwrap_or_else(|| excess(area.w, area.h, &p));
        log_place(area, &p, e, &screen);
        let recent = PLACED.with(|pl| pl.borrow_mut().recent(label, area));
        // 動かす前に、覚える。動かしている間に `follow` が呼ばれても、前の場所に戻さないように
        PLACED.with(|pl| {
            pl.borrow_mut().pages.insert(
                tab.to_string(),
                Page {
                    view: view.retain(),
                    screen: label.to_string(),
                    place: p,
                    excess: e,
                    moved,
                },
            );
        });
        apply(view, area, e, &p, &recent, moved);
    }

    define_class!(
        /// ページ（WKWebView）の中身の後ろに敷く view。いつも、ページの地と同じ色で塗る。
        ///
        /// 色は、AppKit が塗り直しを頼んできたとき（`updateLayer`）に決める。このときだけ、色を決めるのに使われる外観（ライト・ダーク）が、
        /// view の今の外観とそろう。ほかのときに決めると、アプリを起動したときの外観の色になる。外観が替わったときも、AppKit が頼んでくる。
        // SAFETY: NSView に、子クラスの決まりは無い。Drop は実装していない
        #[unsafe(super(NSView))]
        #[thread_kind = MainThreadOnly]
        #[name = "KisuiPageBack"]
        struct PageBack;

        impl PageBack {
            #[unsafe(method(wantsUpdateLayer))]
            fn wants_update_layer(&self) -> bool {
                true
            }

            #[unsafe(method(updateLayer))]
            fn update_layer(&self) {
                // SAFETY: メインスレッドで、生きている view の親と公開の値を読み、layer（CALayer）の公開の値を変えるだけ
                unsafe {
                    let Some(page) = self.superview() else {
                        return;
                    };
                    let layer: Option<Retained<AnyObject>> = msg_send![self, layer];
                    if let (Some(wk), Some(layer)) = (page.downcast_ref::<WKWebView>(), layer) {
                        let color = wk.underPageBackgroundColor().CGColor();
                        let _: () = msg_send![&*layer, setBackgroundColor: &*color];
                    }
                }
            }

            #[unsafe(method(viewDidChangeEffectiveAppearance))]
            fn appearance_changed(&self) {
                // SAFETY: 型どおりに、親のクラスのものを呼ぶ
                let _: () = unsafe { msg_send![super(self), viewDidChangeEffectiveAppearance] };
                self.setNeedsDisplay(true);
            }
        }
    );

    impl PageBack {
        fn new(mtm: MainThreadMarker) -> Retained<Self> {
            // SAFETY: `-[NSView init]` の型どおりに呼ぶ
            unsafe { msg_send![Self::alloc(mtm), init] }
        }
    }

    /// ページの中身の後ろに敷いてある view。
    fn backing(page: &NSView) -> Option<Retained<PageBack>> {
        page.subviews()
            .iter()
            .find_map(|v| v.downcast::<PageBack>().ok())
    }

    /// ページの中身の後ろに、ページの地と同じ色の view を敷く（まだ無ければ）。
    pub fn back(page: &NSView) {
        if backing(page).is_some() {
            return;
        }
        let v = PageBack::new(page.mtm());
        v.setWantsLayer(true);
        v.setFrame(page.bounds());
        v.setAutoresizingMask(
            NSAutoresizingMaskOptions::ViewWidthSizable
                | NSAutoresizingMaskOptions::ViewHeightSizable,
        );
        page.addSubview_positioned_relativeTo(&v, NSWindowOrderingMode::Below, None);
    }

    /// 後ろの view を、今のページの地の色で塗り直させる（ページを動かしたとき。ページの地の色は、読み込むたびに変わる）。
    pub fn tint_back(page: &NSView) {
        if let Some(v) = backing(page) {
            v.setNeedsDisplay(true);
        }
    }

    /// 丸める角。
    #[derive(Debug, Clone, Copy, PartialEq, Eq)]
    pub enum Corners {
        All,
        /// 上の 2 つ（Pane の上の端の帯の後ろに敷く、リキッドグラス）
        Top,
        /// 下の 2 つ（上には URL バーがある、内蔵ブラウザのページ）
        Bottom,
    }

    /// view の角を、半径 `r` で丸めて切る。もうその形なら、何もしない（場所が届くたびに呼ばれる）。
    pub fn round_corners(view: &NSView, r: f64, corners: Corners) {
        view.setWantsLayer(true);
        // SAFETY: メインスレッドで、生きている view の layer（CALayer）を読み、公開の値を変えるだけ
        unsafe {
            let layer: Option<Retained<AnyObject>> = msg_send![view, layer];
            let Some(layer) = layer else {
                return;
            };
            // CACornerMask：1 が (minX, minY)、2 が (maxX, minY)、4 が (minX, maxY)、8 が (maxX, maxY)。
            // 上下がひっくり返った layer（WKWebView は flipped な view）では、下が maxY
            let flipped: bool = msg_send![&*layer, contentsAreFlipped];
            let mask: usize = match corners {
                Corners::All => 0b1111,
                Corners::Top if flipped => 0b0011,
                Corners::Top => 0b1100,
                Corners::Bottom if flipped => 0b1100,
                Corners::Bottom => 0b0011,
            };
            // 面と、Detached Window のページは、丸みが 0 でも、枠で切る（面の中の view は、枠より大きい）
            let clip = r > 0.0 || corners != Corners::Bottom;
            let had: (usize, f64, bool) = (
                msg_send![&*layer, maskedCorners],
                msg_send![&*layer, cornerRadius],
                msg_send![&*layer, masksToBounds],
            );
            if had == (mask, r, clip) {
                return;
            }
            let _: () = msg_send![&*layer, setMaskedCorners: mask];
            let _: () = msg_send![&*layer, setCornerRadius: r];
            let _: () = msg_send![&*layer, setMasksToBounds: clip];
        }
    }

    /// 閉じたタブのページを忘れる（view を放し、もう置き直さない）。
    pub fn forget(tab: &str) {
        PLACED.with(|p| p.borrow_mut().pages.remove(tab));
    }

    /// 閉じた Window の画面を忘れる（view を放し、枠の見張りを外す）。その画面を基準に置いていたページも忘れる。
    pub fn forget_screen(label: &str) {
        let screen = PLACED.with(|p| {
            let mut p = p.borrow_mut();
            p.sizes.remove(label);
            p.pages.retain(|_, page| page.screen != label);
            p.screens.remove(label)
        });
        // 放した view の後始末は、覚えを書き換え終わってから
        drop(screen);
    }

    /// 画面の view の枠が変わった。覚えているページを、今の枠に合わせて置き直す。
    fn follow() {
        // AppKit から呼ばれるので、ここで panic させない。アプリが終わるとき（覚えを片付けたあと）に呼ばれたら、何もしない
        let _ = PLACED.try_with(|p| {
            // 覚えを書き換えている最中に呼ばれたら、何もしない（書き換えた側が、そのあとで置く）
            let areas: HashMap<String, (WindowRect, Vec<(f64, f64)>)> = {
                let Ok(mut p) = p.try_borrow_mut() else {
                    return;
                };
                let screens: Vec<(String, Retained<NSView>)> = p
                    .screens
                    .iter()
                    .map(|(label, s)| (label.clone(), s.view.clone()))
                    .collect();
                screens
                    .into_iter()
                    .filter_map(|(label, s)| {
                        let area = frame_in_window(&s)?;
                        let recent = p.recent(&label, area);
                        Some((label, (area, recent)))
                    })
                    .collect()
            };
            let Ok(p) = p.try_borrow() else {
                return;
            };
            // どの画面の枠が変わったかは見分けず、覚えているページを全部、それぞれの画面の今の枠で置き直す
            // （枠が変わっていないページは、apply が何もしない）
            for page in p.pages.values() {
                let Some((area, recent)) = areas.get(&page.screen) else {
                    continue;
                };
                apply(
                    &page.view,
                    *area,
                    page.excess,
                    &page.place,
                    recent,
                    page.moved,
                );
            }
        });
    }

    /// view の枠を、Window の座標で。親が無ければ（Window に載っていなければ）None。
    fn frame_in_window(view: &NSView) -> Option<WindowRect> {
        // SAFETY: メインスレッドで、生きている view の親を読むだけ
        let parent = unsafe { view.superview() }?;
        let f = parent.convertRect_toView(view.frame(), None);
        Some(WindowRect {
            x: f.origin.x,
            y: f.origin.y,
            w: f.size.width,
            h: f.size.height,
        })
    }

    /// ページの view の枠を決めて当てる。Window に載っていない view（閉じたあとなど）には何もしない。`recent` は `Placed::recent`。
    fn apply(
        view: &NSView,
        area: WindowRect,
        e: Excess,
        p: &Placement,
        recent: &[(f64, f64)],
        moved: Moved,
    ) {
        // SAFETY: メインスレッドで、生きている view の親を読むだけ
        let Some(parent) = (unsafe { view.superview() }) else {
            return;
        };
        let r = if p.behind {
            behind_in_window(area, e, p, recent)
        } else {
            page_in_window(area, e, p)
        };
        let want = parent.convertRect_fromView(
            NSRect::new(NSPoint::new(r.x, r.y), NSSize::new(r.w, r.h)),
            None,
        );
        if view.frame() != want {
            view.setFrame(want);
            if let Some(moved) = moved {
                moved(view);
            }
        }
    }

    /// Mac で確かめる手がかり：場所を決めるのに使った数を、決め方（余白）が変わったときだけログに出す（出す数には上限がある）。
    /// 安全な領域は、決めるのには使わないが、余白がそれで説明できるかを見るために出す。
    fn log_place(area: WindowRect, p: &Placement, e: Excess, screen: &NSView) {
        static LAST: Mutex<Option<(Excess, u32)>> = Mutex::new(None);
        let mut last = LAST.lock().unwrap();
        let n = match *last {
            Some((seen, n)) if seen == e || n >= 30 => return,
            Some((_, n)) => n + 1,
            None => 1,
        };
        *last = Some((e, n));
        let safe = if screen.respondsToSelector(objc2::sel!(safeAreaInsets)) {
            let i = screen.safeAreaInsets();
            format!(
                "top={} left={} bottom={} right={}",
                i.top, i.left, i.bottom, i.right
            )
        } else {
            "none".to_string()
        };
        eprintln!(
            "kisui-terminal: the page is placed in the screen \
             [the screen's view in the window: x={} y={} w={} h={}; the screen's viewport: w={} h={}; \
             outside the viewport: top={} right={}; the screen's safe area: {safe}; \
             the screen asked: x={} y={} w={} h={}]",
            area.x, area.y, area.w, area.h, p.vw, p.vh, e.top, e.right, p.x, p.y, p.w, p.h
        );
    }

    /// 置けなかった理由を、理由ごとに 1 回だけログに出す（黙って戻ると、置けていないのかが分からない）。
    pub fn log_skipped(why: &'static str) {
        static SEEN: Mutex<Vec<&'static str>> = Mutex::new(Vec::new());
        let mut seen = SEEN.lock().unwrap();
        if !seen.contains(&why) {
            seen.push(why);
            eprintln!("kisui-terminal: the page was not placed: {why}");
        }
    }

    /// 本物の view で確かめる（Mac でだけ動く。CI では動かない）。覚えはスレッドごとなので、テストどうしは混ざらない。
    #[cfg(test)]
    mod tests {
        use super::*;

        fn view(w: f64, h: f64) -> Retained<NSView> {
            // SAFETY: テストの中だけ。Window に載せず、画面に描かない view を作って、枠を読み書きするだけ
            let v = NSView::new(unsafe { MainThreadMarker::new_unchecked() });
            v.setFrame(NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(w, h)));
            v
        }

        /// 親の view の中に並べた、画面とページ。
        fn window() -> (Retained<NSView>, Retained<NSView>, Retained<NSView>) {
            let (parent, screen, page) =
                (view(1200.0, 800.0), view(1200.0, 800.0), view(100.0, 100.0));
            parent.addSubview(&screen);
            parent.addSubview(&page);
            (parent, screen, page)
        }

        fn put(page: &NSView, x: f64) {
            let p = Placement::new(x, 40.0, 1200.0 - x, 760.0, 1200.0, 800.0).unwrap();
            place("t", "main", page, p, None);
        }

        #[test]
        fn a_page_moves_even_if_its_own_frame_is_watched() {
            let (_parent, screen, page) = window();
            set_screen("main", &screen);
            // 閉じた Window の画面と同じ番地に、ページが作られた形
            let _stale = watch(&page);
            put(&page, 300.0);
            put(&page, 700.0);
            assert_eq!(page.frame().origin.x, 700.0);
            assert_eq!(page.frame().size.width, 500.0);
        }

        #[test]
        fn a_forgotten_screen_is_no_longer_watched() {
            let (_parent, screen, page) = window();
            let closed = view(1200.0, 800.0);
            set_screen("main", &screen);
            set_screen("detached-1", &closed);
            put(&page, 300.0);
            let moved_by_hand = NSRect::new(NSPoint::new(1.0, 2.0), NSSize::new(3.0, 4.0));

            // 覚えている間は、画面の枠が変わると、ページを置き直す
            page.setFrame(moved_by_hand);
            closed.setFrameSize(NSSize::new(1100.0, 800.0));
            assert_eq!(page.frame().origin.x, 300.0);

            forget_screen("detached-1");
            page.setFrame(moved_by_hand);
            closed.setFrameSize(NSSize::new(1000.0, 800.0));
            assert_eq!(page.frame(), moved_by_hand);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn rect(x: f64, y: f64, w: f64, h: f64) -> WindowRect {
        WindowRect { x, y, w, h }
    }

    fn at(x: f64, y: f64, w: f64, h: f64, vw: f64, vh: f64) -> Placement {
        Placement::new(x, y, w, h, vw, vh).unwrap()
    }

    #[test]
    fn rejects_numbers_that_are_not_a_place() {
        assert!(Placement::new(f64::NAN, 0.0, 1.0, 1.0, 1.0, 1.0).is_err());
        assert!(Placement::new(0.0, 0.0, f64::INFINITY, 1.0, 1.0, 1.0).is_err());
        assert!(Placement::new(0.0, 0.0, 1.0, 1.0, -1.0, 1.0).is_err());
        // ページの大きさは 1 以上にする
        let p = at(0.0, 0.0, 0.0, -5.0, 10.0, 10.0);
        assert_eq!((p.w, p.h), (1.0, 1.0));
    }

    #[test]
    fn no_excess_when_the_viewport_fills_the_view() {
        let p = at(300.0, 40.0, 900.0, 760.0, 1200.0, 800.0);
        assert_eq!(excess(1200.0, 800.0, &p), Excess::default());
        // 丸めの分（数ピクセル）の食い違いと、viewport の方が大きいときは、余白と見ない
        assert_eq!(excess(1203.0, 799.0, &p), Excess::default());
        assert_eq!(excess(1100.0, 700.0, &p), Excess::default());
    }

    #[test]
    fn excess_is_what_the_view_has_beyond_the_viewport() {
        // 画面の view が、viewport よりタイトルバーの高さ（28）だけ高い
        let p = at(300.0, 40.0, 900.0, 760.0, 1200.0, 800.0);
        assert_eq!(
            excess(1200.0, 828.0, &p),
            Excess {
                right: 0.0,
                top: 28.0
            }
        );
    }

    #[test]
    fn the_page_is_counted_down_from_the_top_of_the_view() {
        // 画面の view は Window の中身いっぱい（1200×800、左下が原点）。ページは左から 300、上から 40
        let p = at(300.0, 40.0, 900.0, 760.0, 1200.0, 800.0);
        assert_eq!(
            page_in_window(rect(0.0, 0.0, 1200.0, 800.0), Excess::default(), &p),
            rect(300.0, 0.0, 900.0, 760.0)
        );
        // 画面の view が Window の中でずれていれば、その分だけずれる
        assert_eq!(
            page_in_window(rect(10.0, 20.0, 1200.0, 800.0), Excess::default(), &p),
            rect(310.0, 20.0, 900.0, 760.0)
        );
    }

    #[test]
    fn the_page_stays_below_what_the_viewport_does_not_cover() {
        // 画面の view がタイトルバーの下まで広がっていて（高さ 828）、viewport は下の 800 だけ（#326 の形）。
        // ページの上の端は、view の上の端から 28 + 40 下
        let p = at(300.0, 40.0, 900.0, 700.0, 1200.0, 800.0);
        let view = rect(0.0, 0.0, 1200.0, 828.0);
        let e = excess(view.w, view.h, &p);
        let r = page_in_window(view, e, &p);
        assert_eq!(r, rect(300.0, 60.0, 900.0, 700.0));
        assert_eq!(view.y + view.h - (r.y + r.h), 28.0 + 40.0);
    }

    #[test]
    fn the_page_follows_the_view_when_the_window_changes() {
        // 画面が測ったあとで、Window が横に 100、縦に 50 大きくなった（画面はまだ測り直していない）。
        // 4 辺の余白（左 300・上 40・右 0・下 60）を保って、ページが伸びる
        let p = at(300.0, 40.0, 900.0, 700.0, 1200.0, 800.0);
        let e = excess(1200.0, 800.0, &p);
        assert_eq!(
            page_in_window(rect(0.0, 0.0, 1300.0, 850.0), e, &p),
            rect(300.0, 60.0, 1000.0, 750.0)
        );
        // 余白がある Window（タイトルバーの下まで広がった view）でも同じ。上の端は、余白と上からの距離を保つ
        let e = excess(1200.0, 828.0, &p);
        let r = page_in_window(rect(0.0, 0.0, 1300.0, 878.0), e, &p);
        assert_eq!(r, rect(300.0, 60.0, 1000.0, 750.0));
        assert_eq!(878.0 - (r.y + r.h), 28.0 + 40.0);
    }

    #[test]
    fn a_plate_that_keeps_its_width_follows_only_the_height() {
        // サイドバーの面。Window が横に 100、縦に 50 大きくなっても、幅は変わらず、高さだけ伸びる
        let p = Placement {
            grow: Grow {
                w: 0.0,
                ..Grow::FILL
            },
            ..at(4.0, 4.0, 300.0, 792.0, 1200.0, 800.0)
        };
        let e = excess(1200.0, 800.0, &p);
        assert_eq!(
            page_in_window(rect(0.0, 0.0, 1300.0, 850.0), e, &p),
            rect(4.0, 4.0, 300.0, 842.0)
        );
    }

    #[test]
    fn the_top_bar_of_a_pane_moves_by_the_share_of_the_pane() {
        // 右の欄（左から 316）を左右に半分・上下に半分に分けた、右下の Pane の帯（高さ 34）。Window が横に 100、縦に 50 大きくなる
        let p = Placement {
            grow: Grow {
                x: 0.5,
                y: 0.5,
                w: 0.5,
                h: 0.0,
            },
            ..at(759.0, 403.0, 437.0, 34.0, 1200.0, 800.0)
        };
        let e = excess(1200.0, 800.0, &p);
        assert_eq!(
            page_in_window(rect(0.0, 0.0, 1300.0, 850.0), e, &p),
            rect(809.0, 850.0 - 428.0 - 34.0, 487.0, 34.0)
        );
    }

    #[test]
    fn what_lies_behind_the_screen_stays_inside_what_is_still_drawn() {
        // 左右に半分に分けた右の Pane の帯。Window が 1200×800 から 1300×850 へ広がった直後で、画面はまだ前の大きさで描いてある
        let p = Placement {
            grow: Grow {
                x: 0.5,
                y: 0.0,
                w: 0.5,
                h: 0.0,
            },
            behind: true,
            ..at(759.0, 4.0, 437.0, 34.0, 1200.0, 800.0)
        };
        let e = excess(1200.0, 800.0, &p);
        let wide = rect(0.0, 0.0, 1300.0, 850.0);
        // 右の端は前の大きさのまま（1196）、左の端は今の大きさ（809）
        assert_eq!(
            behind_in_window(wide, e, &p, &[(1200.0, 800.0)]),
            rect(809.0, 850.0 - 4.0 - 34.0, 387.0, 34.0)
        );
        // 描き直しが追いついたら、今の大きさの枠
        assert_eq!(
            behind_in_window(wide, e, &p, &[]),
            page_in_window(wide, e, &p)
        );
        // 狭めるときは、今の大きさに収まる
        let narrow = rect(0.0, 0.0, 1100.0, 800.0);
        assert_eq!(
            behind_in_window(narrow, e, &p, &[(1200.0, 800.0)]),
            rect(759.0, 762.0, 337.0, 34.0)
        );
    }

    #[test]
    fn a_growth_is_a_share() {
        assert!(Grow::FILL.valid().is_ok());
        for x in [-0.1, 1.1, f64::NAN] {
            assert!(Grow { x, ..Grow::FILL }.valid().is_err());
        }
    }

    #[test]
    fn the_page_never_gets_an_empty_frame() {
        // Window が、測ったときの余白より小さくなっても、大きさは 1 以上
        let p = at(300.0, 40.0, 900.0, 700.0, 1200.0, 800.0);
        let r = page_in_window(rect(0.0, 0.0, 200.0, 50.0), Excess::default(), &p);
        assert_eq!((r.w, r.h), (1.0, 1.0));
    }
}
