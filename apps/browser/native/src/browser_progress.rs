//! 内蔵ブラウザのタブで、ページを読み込み中かと、その進み具合を画面に知らせ、読み込みを止める（#449）。
//!
//! 画面は、これで URL バーの下の端に進み具合の線を出し、↻ を「×」（読み込みを止める）に替える。
//!
//! wry（tauri が使う WebView の層）の `on_page_load` は、macOS では最初の応答が来てから（`didCommitNavigation`）しか「始まった」を
//! 知らせない。読み込みに時間がかかる（つながるまで・証明書の確認で待つ）間は、何も知らせない。そこで、OS の WebView が
//! 持っている「読み込み中か」（Linux は WebKitGTK の `is_loading`、macOS は WKWebView の `isLoading`）と
//! 進み具合（`estimated_load_progress`・`estimatedProgress`）を、遷移が始まったときから終わるまで一定の間隔で読む。
//! 遷移が始まった印は、`on_navigation`（リンク・URL バー・戻る・進む・リダイレクト）と、`browser_go`・`browser_nav`。
//!
//! - native 側は「読み込み中か」を覚えない。読んだ値が前と変わったときだけ `browser-loading` を送る（画面がタブに持つ）。
//! - 読み込みが始まらなかった遷移（ダウンロードに替わった・断った・同じページ内の移動）は、`GRACE` の間に読み込み中に
//!   ならなければ、何も知らせずにやめる。
//! - 止めるのは WebView の `stopLoading`（Linux は `stop_loading`）。打ち切りは、失敗として知らせない
//!   （browser_load.rs が `NSURLErrorCancelled`・`IOErrorEnum::Cancelled` を知らせない）。ページは前のまま残る。
//! - 戻る先・進む先があるか（Linux は `can_go_back`・`can_go_forward`、macOS は `canGoBack`・`canGoForward`）は、タブごとに 1 本の
//!   スレッド（`poll_history`。`watch_history` が始める）が一定の間隔で読み、変わったときだけ `browser-history` を送る（#450。URL バーの
//!   ←・→ を押せない見た目にする）。読み込みを見る間だけでなく、`pushState` のように読み込みも題の変化も伴わない履歴の変化にも
//!   追いつくため。タブごとに 1 本なので、読んだ順に送る。WebView が無くなったらやめる。
//! - 同じスレッドで、ページの地の色（macOS の `underPageBackgroundColor`）も読み、変わったら、そのタブを今持っている Window の画面に
//!   送る（`browser-ground`・`detached-window-browser-ground`）。Window の大きさを変える間、ページの枠が画面より 1 コマ遅れると、
//!   ページの後ろの、画面の側の地が見える。そこを同じ色で塗るため。ページを置き直したら、もう一度送る（画面が、聞き始める前に
//!   届いた分を取りこぼさないように。`resend_ground`）。
//! - ページの Esc は、ページのスクリプトが「Esc が押された」とだけ native 側に知らせる（browser_keys.js）。native 側はそれを画面に
//!   そのまま渡し、止めるかどうかは画面が決める（読み込み中のタブだけ止める）。

use std::collections::HashMap;
use std::sync::{mpsc, Mutex, OnceLock};
use std::time::{Duration, Instant};

use serde::Serialize;
use tauri::{AppHandle, Emitter, Manager, Webview};

/// 読み込み中か・進み具合が変わった知らせ（画面へ）。
const EVENT_LOADING: &str = "browser-loading";
/// 戻る先・進む先があるかの知らせ（画面へ）。
const EVENT_HISTORY: &str = "browser-history";
/// ページの地の色の知らせ（Main Window の画面へ・Detached Window の画面へ）。
const EVENT_GROUND: &str = "browser-ground";
const EVENT_DETACHED_GROUND: &str = "detached-window-browser-ground";
/// ページで Esc が押された知らせ（画面へ）。
pub const EVENT_ESCAPE: &str = "browser-escape";

/// 読み込みの状態を読む間隔。
const POLL: Duration = Duration::from_millis(120);
/// 戻る先・進む先を読む間隔。
const HISTORY_POLL: Duration = Duration::from_millis(250);
/// 遷移が始まってから、読み込み中にならなければやめるまでの間。
const GRACE: Duration = Duration::from_millis(2500);
/// 1 回の読み取りを待つ上限（メインスレッドが詰まっているとき）。
const SAMPLE_TIMEOUT: Duration = Duration::from_secs(2);

#[derive(Serialize, Clone, Debug, PartialEq, Eq)]
struct Loading {
    tab: String,
    loading: bool,
    /// 進み具合（0〜100）。読み込み中でなければ 0
    progress: u8,
}

/// 戻る先・進む先があるかの知らせ（`browser-history`）の中身。
#[derive(Serialize, Clone, Debug, PartialEq, Eq)]
struct History {
    tab: String,
    back: bool,
    forward: bool,
}

/// ページの地の色の知らせの中身。
#[derive(Serialize, Clone, Debug, PartialEq, Eq)]
struct Ground {
    tab: String,
    /// `#rrggbb`
    color: String,
}

/// ページで Esc が押された知らせ（`browser-escape`）の中身。どのタブで押されたか。
#[derive(Serialize, Clone, Debug)]
pub struct Escape {
    pub tab: String,
}

/// 読み取りの結果。
#[derive(Debug, PartialEq, Eq)]
enum Sample {
    /// タブの webview が無い（作る前・閉じた）
    Missing,
    /// メインスレッドが詰まっていて、時間内に読めなかった（また読む）
    Busy,
    Read {
        loading: bool,
        progress: u8,
        back: bool,
        forward: bool,
        /// ページの地の色（`#rrggbb`）。読めない OS では None
        ground: Option<String>,
    },
}

/// 状態を見ているタブ → 見張りへの「遷移が始まった」の数。同じタブを 2 つ見ない。
/// 見張りが終わりかけているところに次の遷移が重なったときは、数が変わるので、見張りは終わらずに数え直す。
fn running() -> &'static Mutex<HashMap<String, u64>> {
    static RUNNING: OnceLock<Mutex<HashMap<String, u64>>> = OnceLock::new();
    RUNNING.get_or_init(|| Mutex::new(HashMap::new()))
}

fn lock<T>(m: &Mutex<T>) -> std::sync::MutexGuard<'_, T> {
    m.lock().unwrap_or_else(|e| e.into_inner())
}

/// 進み具合（0.0〜1.0）を百分率に。
fn percent(p: f64) -> u8 {
    if p.is_nan() {
        return 0;
    }
    (p.clamp(0.0, 1.0) * 100.0).round() as u8
}

/// タブの読み込みの状態を見始める（遷移が始まった）。もう見ていれば、見張りに遷移が増えたことを伝える。
/// どのスレッドから呼んでもよい。
pub fn watch(app: &AppHandle, tab: &str) {
    {
        let mut m = lock(running());
        if let Some(n) = m.get_mut(tab) {
            *n += 1;
            return;
        }
        m.insert(tab.to_string(), 0);
    }
    let (app, tab) = (app.clone(), tab.to_string());
    std::thread::spawn(move || poll(&app, &tab));
}

/// 見張りをやめてよいか。見張りが最後に見た遷移の数（`seen_count`）から増えていなければ、やめる（タブを外す）。
/// 増えていれば、やめずに数を更新して false を返す（次の遷移を、はじめから見る）。
fn finish(tab: &str, seen_count: &mut u64) -> bool {
    let mut m = lock(running());
    match m.get(tab) {
        Some(n) if n != seen_count => {
            *seen_count = *n;
            false
        }
        _ => {
            m.remove(tab);
            true
        }
    }
}

fn poll(app: &AppHandle, tab: &str) {
    let mut count = 0u64;
    let mut started = Instant::now();
    let mut seen = false;
    let mut last: Option<(bool, u8)> = None;
    loop {
        std::thread::sleep(POLL);
        let over = match sample(app, tab) {
            // 作る前なら待つ。閉じたなら、何も知らせずにやめる
            Sample::Missing => seen || started.elapsed() > GRACE,
            Sample::Busy => false,
            Sample::Read {
                loading, progress, ..
            } => {
                let now = (loading, if loading { progress } else { 0 });
                if loading {
                    seen = true;
                }
                if (loading || seen) && last != Some(now) {
                    last = Some(now);
                    crate::browser::tell_main(
                        app,
                        EVENT_LOADING,
                        Loading {
                            tab: tab.to_string(),
                            loading: now.0,
                            progress: now.1,
                        },
                    );
                }
                !loading && (seen || started.elapsed() > GRACE)
            }
        };
        if over {
            if finish(tab, &mut count) {
                return;
            }
            // やめる前に次の遷移が来た。はじめから見る
            started = Instant::now();
            seen = false;
        }
    }
}

fn emit_history(app: &AppHandle, tab: &str, back: bool, forward: bool) {
    crate::browser::tell_main(
        app,
        EVENT_HISTORY,
        History {
            tab: tab.to_string(),
            back,
            forward,
        },
    );
}

/// 地の色を送ったタブ → 送った先の画面と、送った色。
fn ground_sent() -> &'static Mutex<HashMap<String, (String, String)>> {
    static SENT: OnceLock<Mutex<HashMap<String, (String, String)>>> = OnceLock::new();
    SENT.get_or_init(|| Mutex::new(HashMap::new()))
}

/// タブのページを置き直した。地の色を、次に読んだときに、もう一度送る。
pub fn resend_ground(tab: &str) {
    lock(ground_sent()).remove(tab);
}

/// ページの地の色 `color` を、タブを今持っている Window の画面に送る（前と同じ画面に、同じ色を送ってあれば、送らない）。
fn emit_ground(app: &AppHandle, tab: &str, color: String) {
    let screen = crate::browser::screen_of(app, tab);
    let now = (screen.clone(), color.clone());
    if lock(ground_sent()).insert(tab.to_string(), now.clone()) == Some(now) {
        return;
    }
    let event = if screen == kisui_native::caller::MAIN {
        EVENT_GROUND
    } else {
        EVENT_DETACHED_GROUND
    };
    let tab = tab.to_string();
    let _ = app.emit_to(screen.as_str(), event, Ground { tab, color });
}

/// 履歴を見ているタブ。同じタブを 2 つ見ない（見張りが 2 本あると、読んだ順に送れない）。
fn history_watched() -> &'static Mutex<std::collections::HashSet<String>> {
    static W: OnceLock<Mutex<std::collections::HashSet<String>>> = OnceLock::new();
    W.get_or_init(|| Mutex::new(std::collections::HashSet::new()))
}

/// 戻る先・進む先があるかを見始める（#450）。もう見ていれば何もしない。どのスレッドから呼んでもよい。
/// 見張りは、タブの webview が無くなったらやめる（作る前に呼ばないこと）。
pub fn watch_history(app: &AppHandle, tab: &str) {
    if !lock(history_watched()).insert(tab.to_string()) {
        return;
    }
    let (app, tab) = (app.clone(), tab.to_string());
    std::thread::spawn(move || poll_history(&app, &tab));
}

fn poll_history(app: &AppHandle, tab: &str) {
    let mut last: Option<(bool, bool)> = None;
    loop {
        match sample(app, tab) {
            Sample::Missing => {
                lock(history_watched()).remove(tab);
                resend_ground(tab);
                return;
            }
            Sample::Busy => {}
            Sample::Read {
                back,
                forward,
                ground,
                ..
            } => {
                if last != Some((back, forward)) {
                    last = Some((back, forward));
                    emit_history(app, tab, back, forward);
                }
                if let Some(color) = ground {
                    emit_ground(app, tab, color);
                }
            }
        }
        std::thread::sleep(HISTORY_POLL);
    }
}

fn sample(app: &AppHandle, tab: &str) -> Sample {
    let Some(v) = app.get_webview(&crate::browser::label(tab)) else {
        return Sample::Missing;
    };
    let (tx, rx) = mpsc::channel();
    let (a, t) = (app.clone(), tab.to_string());
    if v.with_webview(move |pv| {
        crate::browser_dialog::claim_keys(&a, &t, &pv);
        let _ = tx.send(read(&pv));
    })
    .is_err()
    {
        return Sample::Missing;
    }
    rx.recv_timeout(SAMPLE_TIMEOUT).unwrap_or(Sample::Busy)
}

#[cfg(target_os = "linux")]
fn read(pv: &tauri::webview::PlatformWebview) -> Sample {
    use webkit2gtk::WebViewExt;
    let w = pv.inner();
    Sample::Read {
        loading: w.is_loading(),
        progress: percent(w.estimated_load_progress()),
        back: w.can_go_back(),
        forward: w.can_go_forward(),
        ground: None,
    }
}

#[cfg(target_os = "macos")]
fn read(pv: &tauri::webview::PlatformWebview) -> Sample {
    use objc2::msg_send;
    let Some((w, _)) = kisui_native::webview::wk_webview(pv) else {
        return Sample::Missing;
    };
    // SAFETY: WKWebView の isLoading・canGoBack・canGoForward（BOOL）・estimatedProgress（double）。with_webview の中＝メインスレッド
    let (loading, progress, back, forward): (bool, f64, bool, bool) = unsafe {
        (
            msg_send![w, isLoading],
            msg_send![w, estimatedProgress],
            msg_send![w, canGoBack],
            msg_send![w, canGoForward],
        )
    };
    Sample::Read {
        loading,
        progress: percent(progress),
        back,
        forward,
        ground: ground(w),
    }
}

/// ページの地の色（ページの中身の後ろに見える色。ページが決めていなければ、WebKit の地の色で、ライト・ダークで変わる）。
#[cfg(target_os = "macos")]
fn ground(w: &objc2_web_kit::WKWebView) -> Option<String> {
    use objc2_app_kit::{NSAppearanceCustomization, NSColorSpace};

    let color = std::cell::Cell::new(None);
    let read = || {
        // SAFETY: WKWebView の公開の値を読むだけ。メインスレッド
        let c = unsafe { w.underPageBackgroundColor() }
            .colorUsingColorSpace(&NSColorSpace::sRGBColorSpace());
        color.set(c.map(|c| hex([c.redComponent(), c.greenComponent(), c.blueComponent()])));
    };
    // ライト・ダークで変わる色は、今の外観で決めさせる
    w.effectiveAppearance()
        .performAsCurrentDrawingAppearance(&block2::StackBlock::new(read));
    color.take()
}

/// 色（0.0〜1.0 の赤・緑・青）を `#rrggbb` に。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
fn hex(rgb: [f64; 3]) -> String {
    let [r, g, b] = rgb.map(|n| (n.clamp(0.0, 1.0) * 255.0).round() as u8);
    format!("#{r:02x}{g:02x}{b:02x}")
}

#[cfg(not(any(target_os = "linux", target_os = "macos")))]
fn read(_: &tauri::webview::PlatformWebview) -> Sample {
    Sample::Missing
}

/// タブの読み込みを止める。ページは前のまま残る。
pub fn stop(v: &Webview) -> Result<(), String> {
    v.with_webview(|pv| stop_native(&pv))
        .map_err(|e| e.to_string())
}

#[cfg(target_os = "linux")]
fn stop_native(pv: &tauri::webview::PlatformWebview) {
    use webkit2gtk::WebViewExt;
    pv.inner().stop_loading();
}

#[cfg(target_os = "macos")]
fn stop_native(pv: &tauri::webview::PlatformWebview) {
    use objc2::msg_send;
    if let Some((w, _)) = kisui_native::webview::wk_webview(pv) {
        // SAFETY: WKWebView の stopLoading。with_webview の中＝メインスレッド
        unsafe {
            let _: () = msg_send![w, stopLoading];
        }
    }
}

#[cfg(not(any(target_os = "linux", target_os = "macos")))]
fn stop_native(_: &tauri::webview::PlatformWebview) {}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_color_is_written_as_the_screen_reads_it() {
        assert_eq!(hex([1.0, 1.0, 1.0]), "#ffffff");
        assert_eq!(hex([0.11, 0.0, 1.2]), "#1c00ff");
    }

    #[test]
    fn percent_is_clamped() {
        assert_eq!(percent(0.0), 0);
        assert_eq!(percent(0.456), 46);
        assert_eq!(percent(1.7), 100);
        assert_eq!(percent(-1.0), 0);
        assert_eq!(percent(f64::NAN), 0);
    }
}
