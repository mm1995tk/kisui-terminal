//! クリップボードの履歴を、kisui-terminal の外から開く小さな Window（#95）。
//!
//! どのアプリを使っていても、全体のキー（Mac は Option+Space、Linux は Alt+Space）でこの Window を前に出す。1 件を選ぶと
//! その文字を OS のクリップボードに戻し、「コピーしました」を少し見せてから Window を隠す（前に使っていたアプリに戻る）。貼るのはユーザー（Cmd+V・Ctrl+V）で、
//! ここからは貼る操作を送らない（macOS のアクセシビリティの許可を要らないようにするため）。Esc は何もせずに隠す。
//!
//! - Window はメイン Window とは別の Window（ラベル `LABEL`）。中身はメイン Window と同じ画面（index.html）で、画面側は Window のラベルを見て
//!   履歴だけを出す（app/desktop/src/views/clipboard_window/page.tsx）。閉じても隠すだけで、次はそれを出し直す。
//! - macOS では、Window を起動時に隠したまま作っておき（`prepare`）、全体のキーでは出すだけにする（#693）。wry は webview を
//!   作るたびに、条件なしにアプリを前に出す（`NSApplication::activate`）。全体のキーで初めて出すときに作ると、その時
//!   kisui-terminal が前に出て、出している間メイン Window がほかのアプリの上に出る。起動時なら kisui-terminal はもともと前にいる。
//!   先に作れなかったとき（その時 kisui-terminal が前にいなかった、作るのに失敗した）は、従来どおり初めて出すときに作る。
//! - macOS では、Window を NSPanel（NonactivatingPanel）にする（#196）。アプリを前に出さずにキーの Window になれるので、
//!   全画面のアプリの Space から離れずにその上に出て（collectionBehavior の FullScreenAuxiliary と、高い window level）、
//!   メイン Window も前に出ない。前のアプリは前にいたまま（こちらはアプリを前に出していない）なので、隠すだけで戻る。
//!   ただし、Window を押すと kisui-terminal が前に出ることがあった（Window を作ってから NonactivatingPanel にしても、
//!   押したときにアプリを前に出さない印が Window Server に伝わらない）。そのまま隠すと、AppKit が kisui-terminal の
//!   メイン Window を前に出す。そこで、印を `_setPreventsActivation:` で付け直し、それでも前に出ていたときは、
//!   隠す前に、出す前に前にいたアプリを前に戻す。
//!   Linux も Window を隠すだけ（ウィンドウマネージャーが前の Window にフォーカスを戻す）。
//! - Window からフォーカスが外れたら（ほかのアプリを押したなど）、隠す。
//! - 全体のキーを取れなくても、kisui-terminal はそのまま動く。ウィンドウマネージャーが先に取っているときは標準エラーに
//!   書く。X11 につながらないとき（X の無い Wayland など）は何も出ない（global-hotkey は X11 につなげないと黙って
//!   何もせず、登録は成功を返す）。

use std::sync::{Mutex, MutexGuard};

use tauri::{
    AppHandle, Emitter, Manager, PhysicalPosition, PhysicalSize, Position, State, Webview,
    WebviewUrl, WebviewWindow, WebviewWindowBuilder, WindowEvent,
};
use tauri_plugin_clipboard_manager::ClipboardExt;
use tauri_plugin_global_shortcut::{Code, GlobalShortcutExt, Modifiers, Shortcut, ShortcutState};

use crate::clipboard_history::ClipboardHistory;

/// Window のラベル（画面側の app/desktop/src/features/clipboard/history.ts の POPUP_LABEL・capabilities/clipboard-history.json と同じ）。
pub const LABEL: &str = "clipboard-history";
/// Window を出し直したことを、Window の画面に知らせるイベント（画面は一覧を読み直し、絞り込みを空にする）。
const EVENT_SHOWN: &str = "clipboard-history-shown";
/// カードの大きさ（論理ピクセル）。
const WIDTH: f64 = 560.0;
const HEIGHT: f64 = 440.0;
/// カードのまわりの、透けた余白（論理ピクセル。tokens.css の `--popup-margin` と同じ。tools/checks/window/pane_gap.ts が確かめる）。画面が、
/// ここにカードの影を描く。Window の影（OS のもの）は使わない：Window の四角い端で切れた影が、カードの丸い角の外に四角く残るため。
#[cfg(target_os = "macos")]
const MARGIN: f64 = 48.0;
/// macOS のほかは、Window いっぱいにカードを出す（重ね合わせの無い X11 では、透けた余白が黒く見える）。
#[cfg(not(target_os = "macos"))]
const MARGIN: f64 = 0.0;

/// Window の状態。
#[derive(Default)]
pub struct Popup {
    inner: Mutex<Inner>,
}

#[derive(Default)]
struct Inner {
    /// 出してから、Window にフォーカスが来たか（来る前のフォーカスの外れでは隠さない）
    focused: bool,
    /// 全体のキーを取れたか（取れなければ Window は出ないので、先に作らない）
    armed: bool,
}

impl Popup {
    fn lock(&self) -> MutexGuard<'_, Inner> {
        self.inner.lock().unwrap_or_else(|e| e.into_inner())
    }

    /// Window を出した。まだフォーカスは来ていないことにする。
    fn opened(&self) {
        self.lock().focused = false;
    }

    /// Window にフォーカスが来た。
    fn focused(&self) {
        self.lock().focused = true;
    }

    /// 出してから、Window にフォーカスが来たか。
    fn was_focused(&self) -> bool {
        self.lock().focused
    }

    /// Window を隠した。
    fn closed(&self) {
        self.lock().focused = false;
    }

    /// 全体のキーを取れた。
    fn arm(&self) {
        self.lock().armed = true;
    }

    /// 全体のキーを取れたか。
    fn armed(&self) -> bool {
        self.lock().armed
    }
}

/// 全体のキー：Option+Space（macOS）・Alt+Space（Linux）。どちらも ALT の修飾。
fn shortcut() -> Shortcut {
    Shortcut::new(Some(Modifiers::ALT), Code::Space)
}

/// Window の状態を `app` に持たせ、全体のキーを取る。登録が失敗したとき（ウィンドウマネージャーが先に
/// 取っているなど）は標準エラーに書くだけ。
pub fn start(app: &AppHandle) {
    app.manage(Popup::default());
    let res = app
        .global_shortcut()
        .on_shortcut(shortcut(), |app, _, event| {
            if event.state == ShortcutState::Pressed {
                let a = app.clone();
                let _ = app.run_on_main_thread(move || show(&a));
            }
        });
    match res {
        Ok(()) => app.state::<Popup>().arm(),
        Err(e) => eprintln!(
            "kisui-terminal: cannot register the global key for the clipboard history: {e}"
        ),
    }
}

/// macOS：Window を、隠したまま先に作っておく（#693。理由はこのファイルの先頭）。メイン Window を見せたときと、メイン Window に
/// フォーカスが来たときに呼ぶ（main.rs）。何度呼んでもよい（作ってあれば何もしない）。
///
/// 作るのは、kisui-terminal が前にいるときだけ。wry は作るときにアプリを前に出すので、ほかのアプリを使っているときに作ると、
/// そのアプリの上に kisui-terminal が出てしまう（起動の途中でほかのアプリに移ったときなど）。そのときは、次にメイン Window に
/// フォーカスが来たときに作る。メイン Window を見せた後に、メインスレッドの次の番で作るので、メイン Window を出すのは遅れない。
pub fn prepare(app: &AppHandle) {
    if !platform::PREPARE || app.get_webview_window(LABEL).is_some() {
        return;
    }
    let a = app.clone();
    let _ = app.run_on_main_thread(move || {
        let armed = a.try_state::<Popup>().is_some_and(|p| p.armed());
        if !armed || a.get_webview_window(LABEL).is_some() || !platform::app_is_active() {
            return;
        }
        if let Err(e) = create(&a) {
            eprintln!("kisui-terminal: cannot prepare the clipboard history window: {e}");
        }
    });
}

/// Window を出す（無ければ作る）。メインスレッドで呼ぶ。
///
/// macOS では、ふつうは `prepare` が作ってある。無いのは、先に作れなかったときと、Window が壊されたとき（メイン Window が
/// 閉じたときだけ。閉じる操作は隠すだけにしている）。そのときはここで作る（作る時に kisui-terminal が前に出る。#693）。
fn show(app: &AppHandle) {
    let existing = app.get_webview_window(LABEL);
    // 前にいるアプリは、Window を作る前に覚える（初めて出すときは、Window を作ると kisui-terminal が前に出ることがあり、
    // 作った後では kisui-terminal 自身を覚えてしまう）
    let opening = existing
        .as_ref()
        .is_none_or(|w| !w.is_visible().unwrap_or(false));
    if opening {
        platform::remember_front_app();
    }
    let w = match existing {
        Some(w) => w,
        None => match create(app) {
            Ok(w) => w,
            Err(e) => {
                eprintln!("kisui-terminal: cannot open the clipboard history window: {e}");
                return;
            }
        },
    };
    if opening {
        app.state::<Popup>().opened();
        place(&w);
        let _ = w.emit_to(LABEL, EVENT_SHOWN, ());
        let _ = w.show();
    }
    platform::focus(&w);
}

/// カードの角の丸み（tokens.css の `--radius-plate` の元の値と同じ。tools/checks/window/pane_gap.ts が確かめる）。
#[cfg(target_os = "macos")]
const CARD_RADIUS: f64 = 24.0;

/// Window を作る（隠したまま）。
fn create(app: &AppHandle) -> tauri::Result<WebviewWindow> {
    let w = WebviewWindowBuilder::new(app, LABEL, WebviewUrl::App("index.html".into()))
        .title("クリップボードの履歴")
        .inner_size(WIDTH + 2.0 * MARGIN, HEIGHT + 2.0 * MARGIN)
        .shadow(false)
        .resizable(false)
        .decorations(false)
        // 角を丸く見せるため、Window は透明にして、画面側のカードが角を丸める（macOS は macOSPrivateApi が要る）
        .transparent(true)
        .always_on_top(true)
        .skip_taskbar(true)
        // macOS：今いるデスクトップ（Space）に出す（メイン Window のあるデスクトップに移らない）
        .visible_on_all_workspaces(true)
        // 内蔵ブラウザのために tauri の feature `devtools` を入れている（#205）。kisui-terminal の画面では、release では使わせない
        .devtools(cfg!(debug_assertions))
        .visible(false)
        // 作るときにはフォーカスを取らない（取るとアプリが前に出る）。キーの Window にするのは `show` の `platform::focus`
        .focused(false)
        .build()?;
    // macOS：画面の大きさを、tauri ではなく AppKit で Window に合わせる。カーソルのある画面に出すので、倍率の違う画面へ
    // 移ることがあり、tauri の当て直しでは大きさがずれる（main.rs の fill_window）
    #[cfg(target_os = "macos")]
    {
        crate::webview::fill_window(app, LABEL)?;
        // カードの後ろにも、Main Window の面と同じリキッドグラスを敷く
        if let Some(screen) = app.get_webview(LABEL) {
            crate::window_ground::fill(&screen, CARD_RADIUS, MARGIN)?;
        }
    }
    platform::make_panel(&w);
    let app = app.clone();
    w.on_window_event(move |e| match e {
        // 閉じる（macOS の Cmd+W など）は、隠すだけにする（次に出し直す）
        WindowEvent::CloseRequested { api, .. } => {
            api.prevent_close();
            hide(&app, Return::ToFrontApp);
        }
        WindowEvent::Focused(true) => {
            app.state::<Popup>().focused();
        }
        // ほかのアプリに移った。隠す
        // 移った先（kisui-terminal のメイン Window を押したときも）をそのまま前に置く
        WindowEvent::Focused(false) if app.state::<Popup>().was_focused() => {
            hide(&app, Return::Stay);
        }
        _ => {}
    });
    Ok(w)
}

/// Window を隠したあと、どこへ戻るか。
#[derive(Clone, Copy)]
enum Return {
    /// 出す前に前にいたアプリへ戻す（選んだ・Esc・閉じる）。
    ToFrontApp,
    /// ほかの Window に移ったので、そこに置いたままにする（フォーカスが外れた）。
    Stay,
}

/// Window を隠す。前に使っていたアプリへは、隠すだけで戻る（理由は `platform` の各 mod を参照）。
fn hide(app: &AppHandle, to: Return) {
    app.state::<Popup>().closed();
    let Some(w) = app.get_webview_window(LABEL) else {
        return;
    };
    let _ = app.run_on_main_thread(move || {
        platform::restore_front_app(matches!(to, Return::ToFrontApp));
        let _ = w.hide();
    });
}

/// カードが、マウスのある画面の、真ん中より少し上に来るように、Window を置く。画面が分からなければ、今の画面の真ん中。
fn place(w: &WebviewWindow) {
    let monitor = w
        .cursor_position()
        .ok()
        .and_then(|p| w.monitor_from_point(p.x, p.y).ok().flatten())
        .or_else(|| w.current_monitor().ok().flatten())
        .or_else(|| w.primary_monitor().ok().flatten());
    let Some(m) = monitor else {
        let _ = w.center();
        return;
    };
    let scale = m.scale_factor();
    let size = PhysicalSize::new((WIDTH * scale) as u32, (HEIGHT * scale) as u32);
    let margin = (MARGIN * scale) as i32;
    let card = upper_center(*m.position(), *m.size(), size);
    let pos = PhysicalPosition::new(card.x - margin, card.y - margin);
    let _ = w.set_position(Position::Physical(pos));
}

/// 画面（左上 `origin`・大きさ `screen`）の中で、`win` の大きさの Window を横は真ん中、縦は上から 1/3 の所に置く位置。
/// Window が画面より大きければ、画面の左上に合わせる。
fn upper_center(
    origin: PhysicalPosition<i32>,
    screen: PhysicalSize<u32>,
    win: PhysicalSize<u32>,
) -> PhysicalPosition<i32> {
    let free_w = i64::from(screen.width)
        .saturating_sub(i64::from(win.width))
        .max(0);
    let free_h = i64::from(screen.height)
        .saturating_sub(i64::from(win.height))
        .max(0);
    PhysicalPosition::new(
        origin.x.saturating_add((free_w / 2) as i32),
        origin.y.saturating_add((free_h / 3) as i32),
    )
}

/// 呼んだ webview が、この Window か。
fn from_popup(w: &Webview) -> Result<(), String> {
    if w.label() == LABEL {
        Ok(())
    } else {
        Err("not allowed".into())
    }
}

/// 選んだ文字をクリップボードに戻す。Window は隠さない（画面が「コピーしました」を見せてから `clipboard_popup_dismiss` で隠す）。
/// この Window の画面からだけ呼べる。戻せるのは履歴にある文字だけ。
#[tauri::command]
pub fn clipboard_popup_copy(
    webview: Webview,
    app: AppHandle,
    history: State<ClipboardHistory>,
    text: String,
) -> Result<(), String> {
    from_popup(&webview)?;
    if !history.contains(&text) {
        return Err("not in the clipboard history".into());
    }
    app.clipboard().write_text(text).map_err(|e| e.to_string())
}

/// Window を隠す（Esc・✕・戻したあと）。この Window の画面からだけ呼べる。
#[tauri::command]
pub fn clipboard_popup_dismiss(webview: Webview, app: AppHandle) -> Result<(), String> {
    from_popup(&webview)?;
    hide(&app, Return::ToFrontApp);
    Ok(())
}

/// メイン Window が閉じたら、この Window も閉じる（隠れたこの Window が残って、アプリが終わらなくなるのを避ける）。
pub fn close(app: &AppHandle) {
    if let Some(w) = app.get_webview_window(LABEL) {
        let _ = w.destroy();
    }
}

/// Window の見張り（KVO）の一覧（`observationInfo` の `description`）のうち、残っていてはいけない見張りが見ている値の名前。
/// 名前を 1 つも読み取れなければ、一覧をそのまま返す（見落とさないため）。
///
/// `_windowLayerContext` は数えない。macOS が、中身とは関係なく Window に付ける見張り（26.5 と 27.3 で確かめた）で、
/// 中身を外しても残る。Window のクラスを替えると外せなくなるが、この Window は手放さない（`make_panel`）ので、
/// Window の後始末で外されることは無い。Main Window を閉じて終わっても落ちないことも確かめた。
#[cfg(any(target_os = "macos", test))]
fn unexpected_watchers(info: &str) -> Vec<&str> {
    let mut keys = info
        .split("Key path: ")
        .skip(1)
        .map(|rest| rest.split(',').next().unwrap_or(rest))
        .peekable();
    if keys.peek().is_none() {
        return vec![info];
    }
    keys.filter(|k| *k != "_windowLayerContext").collect()
}

/// macOS：Window を NSPanel（NonactivatingPanel）にして、アプリを前に出さずにキーの Window にする。
#[cfg(target_os = "macos")]
mod platform {
    use std::cell::RefCell;
    use std::sync::OnceLock;

    use objc2::rc::Retained;
    use objc2::runtime::{AnyClass, AnyObject, Bool, ClassBuilder, Sel};
    use objc2::{ffi, msg_send, sel, ClassType};
    use objc2_app_kit::{
        NSPanel, NSStatusWindowLevel, NSWindow, NSWindowCollectionBehavior, NSWindowStyleMask,
    };
    use objc2_foundation::NSString;
    use tauri::WebviewWindow;

    extern "C" fn yes(_this: &AnyObject, _cmd: Sel) -> Bool {
        Bool::YES
    }

    /// NSPanel の子クラス。NonactivatingPanel の Window は、アプリが前にいなくてもキーの Window になれるように
    /// `canBecomeKeyWindow` を真にする。
    fn panel_class() -> &'static AnyClass {
        static CLASS: OnceLock<&'static AnyClass> = OnceLock::new();
        CLASS.get_or_init(|| {
            let mut b = ClassBuilder::new(c"KisuiClipboardPanel", NSPanel::class())
                .expect("KisuiClipboardPanel is declared once");
            // 型を `_` で書くのは、`extern "C" fn(&AnyObject, Sel) -> Bool` と書くと
            // `for<'a>` の型になり、`MethodImplementation` が実装されていないため（objc2 のテストも同じ書き方）
            let imp: extern "C" fn(_, _) -> _ = yes;
            // SAFETY: メソッドの型は `- (BOOL)canBecomeKeyWindow` と同じ
            unsafe {
                b.add_method(sel!(canBecomeKeyWindow), imp);
            }
            b.register()
        })
    }

    /// Window の中身（webview の入った view）を外している間に `swap`（Window のクラスを替える）を行い、中身を戻す。
    ///
    /// WebKit は、webview が Window に入っている間、Window の値を KVO で見張る。KVO は、見張られている物のクラスを、自分の作った
    /// 子クラスに替えて印にするので、そのまま別のクラスに替えると、見張りの登録が無かったことになる。すると、webview を壊すときに
    /// 見張りを外せず、例外（`NSRangeException`）でアプリが落ちる（Main Window を閉じたとき。`close`）。中身を外すと WebKit は見張りをやめ、
    /// 戻すと、替えたあとのクラスで見張り直す。
    fn without_content(win: &NSWindow, swap: impl FnOnce()) {
        let content = win.contentView();
        let first = win.firstResponder();
        win.setContentView(None);
        // まだ誰かが見張っていれば書く（替えると、その見張りも外せなくなる）。クラスの名前が `NSKVONotifying_` で始まるかでは
        // 分からない：見張りが 1 つも無くなったときに、名前が戻るとは決まっていない
        // SAFETY: `-[NSObject observationInfo]` の型どおりに呼ぶ。見張りが無ければ NULL、あれば生きている NSObject
        let info: *mut std::ffi::c_void = unsafe { msg_send![win, observationInfo] };
        if !info.is_null() {
            // SAFETY: 上のとおり NSObject なので `description` に答える
            let text: Retained<NSString> =
                unsafe { msg_send![info.cast::<AnyObject>(), description] };
            let text = text.to_string();
            let left = super::unexpected_watchers(&text);
            if !left.is_empty() {
                eprintln!(
                    "kisui-terminal: the clipboard history window is still observed: {}",
                    left.join(", ")
                );
            }
        }
        swap();
        win.setContentView(content.as_deref());
        // 外すと、キーを受ける view が Window に戻る
        win.makeFirstResponder(first.as_deref());
    }

    /// Window を NSPanel（NonactivatingPanel）に替え、全画面のアプリの上にも出せるようにする（#196）。
    /// tauri（tao）が作るのは NSWindow なので、実行時に NSPanel の子クラスへ替える。メインスレッドで呼ぶ。
    ///
    /// - `NonactivatingPanel`：キーの Window になってもアプリを前に出さない（Space が切り替わらず、メイン Window も出ない）。
    /// - `FullScreenAuxiliary`・`CanJoinAllSpaces`：全画面のアプリの Space に同席できる。
    /// - level を全画面のアプリの Window より上（NSStatusWindowLevel）に、`hidesOnDeactivate` は切る（パネルは既定で、
    ///   アプリが前にいないと隠れる）。
    pub fn make_panel(w: &WebviewWindow) {
        let Ok(ptr) = w.ns_window() else { return };
        // SAFETY: ns_window は、この Window の生きている NSWindow を指す。メインスレッドで使う。tao が作る Window のクラスは
        // NSWindow の子クラス `TaoWindow` で、替えると `TaoWindow` の `focusable` の答え方と `sendEvent:` の上書きを失う。
        // この Window に tao の `set_focusable` を呼んでも効かない。NSPanel は NSWindow に ivar を足さない
        // ので、替えたあとの大きさは確保済みの大きさを超えない（下の debug_assert で確かめる）。
        // この Window はアプリと同じだけ生きる。作ったときと違うクラスの後始末を動かさないよう、手放さない
        unsafe {
            debug_assert!(
                panel_class().instance_size() <= (*ptr.cast::<AnyObject>()).class().instance_size()
            );
            let win: &NSWindow = &*ptr.cast::<NSWindow>();
            without_content(win, || {
                ffi::object_setClass(ptr.cast::<AnyObject>(), panel_class());
            });
            win.setStyleMask(win.styleMask() | NSWindowStyleMask::NonactivatingPanel);
            std::mem::forget(objc2::Message::retain(win));
            let panel: &NSPanel = &*ptr.cast::<NSPanel>();
            panel.setFloatingPanel(true);
            panel.setHidesOnDeactivate(false);
            panel.setCollectionBehavior(
                panel.collectionBehavior()
                    | NSWindowCollectionBehavior::CanJoinAllSpaces
                    | NSWindowCollectionBehavior::FullScreenAuxiliary,
            );
            panel.setLevel(NSStatusWindowLevel);
            // 作ったあとで NonactivatingPanel にしても、Window Server の「押してもアプリを前に出さない」印は付かない
            // （Window を押すと kisui-terminal が前に出て、隠したときにメイン Window が前に出る）。印を付け直す。
            // 公開されていないメソッドなので、無い macOS では何もしない（隠すときの `restore_front_app` が戻す）
            let sel = sel!(_setPreventsActivation:);
            let responds: Bool = msg_send![win, respondsToSelector: sel];
            if responds.as_bool() {
                let _: () = msg_send![win, _setPreventsActivation: Bool::YES];
            }
        }
    }

    thread_local! {
        /// Window を出す前に前にいたアプリ（kisui-terminal 自身なら None）。メインスレッドだけで使う。
        static FRONT_APP: RefCell<Option<Retained<AnyObject>>> = const { RefCell::new(None) };
    }

    /// 前にいるアプリ（NSRunningApplication）。
    fn front_app() -> Option<Retained<AnyObject>> {
        let ws_class = AnyClass::get(c"NSWorkspace")?;
        // SAFETY: `+[NSWorkspace sharedWorkspace]` と `-[NSWorkspace frontmostApplication]` の型どおりに呼ぶ
        unsafe {
            let ws: Retained<AnyObject> = msg_send![ws_class, sharedWorkspace];
            msg_send![&*ws, frontmostApplication]
        }
    }

    /// Window を起動時に隠したまま作っておく（`prepare`。#693）。
    pub const PREPARE: bool = true;

    /// kisui-terminal が前にいるか（`-[NSApplication isActive]`）。メインスレッドで呼ぶ。
    pub fn app_is_active() -> bool {
        let Some(class) = AnyClass::get(c"NSApplication") else {
            return false;
        };
        // SAFETY: `+[NSApplication sharedApplication]` と `-[NSApplication isActive]` の型どおりに呼ぶ。メインスレッドで使う
        unsafe {
            let app: Retained<AnyObject> = msg_send![class, sharedApplication];
            let active: Bool = msg_send![&*app, isActive];
            active.as_bool()
        }
    }

    /// Window を出す前に、前にいるアプリを覚える。kisui-terminal 自身が前にいたときは覚えない（隠すとメイン Window に戻るのが正しい）。
    /// メインスレッドで呼ぶ。
    pub fn remember_front_app() {
        let front = front_app().filter(|a| {
            // SAFETY: `-[NSRunningApplication processIdentifier]`（pid_t）の型どおりに呼ぶ
            let pid: i32 = unsafe { msg_send![&**a, processIdentifier] };
            u32::try_from(pid).ok() != Some(std::process::id())
        });
        FRONT_APP.with(|f| *f.borrow_mut() = front);
    }

    /// Window を隠す前に呼ぶ。`restore` が真で、Window を出している間に kisui-terminal が前に出ていたら、出す前に前にいた
    /// アプリを前に戻す（そのまま隠すと、AppKit が kisui-terminal のメイン Window を前に出す）。フォーカスが外れて隠すとき
    /// （ほかのアプリや kisui-terminal のほかの Window を押した）は `restore` を偽にし、移った先をそのままにする。
    /// メインスレッドで呼ぶ。
    pub fn restore_front_app(restore: bool) {
        let Some(front) = FRONT_APP.with(|f| f.borrow_mut().take()) else {
            return;
        };
        if !restore || !app_is_active() {
            return;
        }
        // SAFETY: `-[NSRunningApplication activateWithOptions:]`（NSApplicationActivationOptions は NSUInteger）の型どおりに呼ぶ。
        // 前にいるアプリ（kisui-terminal）からほかのアプリを前に出すので、macOS 14 からの協調的な切り替えでも通る
        let _: Bool = unsafe { msg_send![&*front, activateWithOptions: 0usize] };
    }

    /// Window をキーの Window にする。アプリは前に出さない（前に出すと、全画面のアプリの Space から Window のある Space へ
    /// 切り替わる）。メインスレッドで呼ぶ。
    pub fn focus(w: &WebviewWindow) {
        if let Ok(ptr) = w.ns_window() {
            // SAFETY: ns_window は、この Window の生きている NSWindow を指す。メインスレッドで使う
            let win: &NSWindow = unsafe { &*ptr.cast::<NSWindow>() };
            win.makeKeyAndOrderFront(None);
        }
    }
}

/// Linux など：Window を隠すと、ウィンドウマネージャーが前の Window にフォーカスを戻す。
#[cfg(not(target_os = "macos"))]
mod platform {
    use tauri::WebviewWindow;

    /// 先に作らない。webview を作ってもアプリは前に出ないので、初めて出すときに作れば足りる（常駐の webview を持たない）。
    pub const PREPARE: bool = false;

    pub fn app_is_active() -> bool {
        true
    }

    pub fn make_panel(_w: &WebviewWindow) {}

    pub fn remember_front_app() {}

    pub fn restore_front_app(_restore: bool) {}

    pub fn focus(w: &WebviewWindow) {
        let _ = w.set_focus();
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn tells_the_watcher_macos_keeps_from_the_others() {
        let line = |key: &str| {
            format!("<NSKeyValueObservance 0x1: Observer: 0x2, Key path: {key}, Options: <New: YES, Old: YES, Prior: NO> Context: 0x3, Property: 0x4>\n")
        };
        let info = |keys: &[&str]| {
            let lines: String = keys.iter().map(|k| line(k)).collect();
            format!("<NSKeyValueObservationInfo 0x5> (\n{lines})")
        };
        assert!(unexpected_watchers(&info(&["_windowLayerContext"])).is_empty());
        assert_eq!(
            unexpected_watchers(&info(&["_windowLayerContext", "contentLayoutRect"])),
            ["contentLayoutRect"]
        );
        // 書き方が変わって読めないときは、見落とさない
        assert_eq!(unexpected_watchers("something else"), ["something else"]);
    }

    #[test]
    fn places_the_window_in_the_upper_middle_of_the_screen() {
        let pos = upper_center(
            PhysicalPosition::new(1920, 0),
            PhysicalSize::new(1920, 1080),
            PhysicalSize::new(560, 440),
        );
        assert_eq!(pos, PhysicalPosition::new(1920 + 680, 213));
    }

    #[test]
    fn a_window_larger_than_the_screen_goes_to_its_top_left() {
        let pos = upper_center(
            PhysicalPosition::new(-800, 100),
            PhysicalSize::new(400, 300),
            PhysicalSize::new(560, 440),
        );
        assert_eq!(pos, PhysicalPosition::new(-800, 100));
    }

    #[test]
    fn the_key_is_alt_space() {
        assert!(shortcut().matches(Modifiers::ALT, Code::Space));
    }
}
