//! OS の通知（ターミナルの kitty OSC 99）。
//!
//! 公式の通知プラグインはデスクトップで押された・閉じられたを返さないので、`notify-rust` を直接使う。
//! 通知を出したら専用のスレッドで利用者の操作を待ち、結果を `notify-response` のイベントで画面に返す。
//! 押されたときは Window も前に出す（欄を前に出すのは画面側）。
//!
//! OS ごとの違い（調べた結果。macOS と Windows は実機で確かめていない）:
//! - Linux: 押されたは、通知サーバーが `default` アクションに対応するときだけ来る。閉じられたはどのサーバーでも来る。
//! - Windows: 押されたも閉じられたも来る。インストール済みのアプリ（AppUserModelID あり）でないと押されたが戻らないことがある。
//! - macOS: NSUserNotification（Apple は非推奨）。押されたは来るが、閉じられたは取れない（期限切れと区別できない）。
//!   アプリが前に出ている間は、通知センターの delegate が「出してよい」と答えないとバナーを出さない。`notify-rust` の
//!   delegate はその問いに答えないので、答えるメソッドを足す（`mac::present_in_front`）。出すかどうかは画面が決める（OSC 99 の `o`）。
//!
//! 音: `notify-rust` は音を指定しないと、macOS と Windows では鳴らさない。なので鳴らすときは音を必ず指定する。
//! 設定（`[gui.notification] sound`）に名前があればそれを、無ければ OS ごとの既定の音を渡す。
//! Linux は freedesktop の音の名前を渡す（鳴らすかは通知サーバー次第）。

use notify_rust::{Notification, NotificationResponse};
use serde::Serialize;
use tauri::{AppHandle, Emitter, Manager};

/// 利用者の操作。画面には `activated` / `closed` で渡る。
#[derive(Clone, Copy, Serialize)]
#[serde(rename_all = "lowercase")]
enum Kind {
    /// 押された
    Activated,
    /// 閉じられた
    Closed,
}

#[derive(Clone, Serialize)]
struct Response {
    /// 画面が通知を出すときに付けた番号
    key: u64,
    kind: Kind,
}

/// 通知を出し、押された・閉じられたを待って `notify-response` で返す。
/// `key` は画面が欄との対応を引くための番号。`focus` が真のときだけ、押されたら Window を前に出す（kitty の `a=focus`）。
/// `silent` が真なら音を鳴らさない（kitty の `s=silent`）。偽なら設定の音（書いていなければ OS の既定の音）を鳴らす。
/// 出せなかったときはエラー。ただし macOS は通知を出すのが待つ側（`wait_for_response`）なので、出せなかったことはログに出るだけでエラーにならない。
#[tauri::command]
pub fn notify_show(
    webview: tauri::Webview,
    app: AppHandle,
    key: u64,
    title: String,
    body: Option<String>,
    focus: bool,
    silent: bool,
) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    let mut n = Notification::new();
    n.summary(&title);
    if let Some(body) = &body {
        n.body(body);
    }
    n.auto_icon();
    let configured =
        crate::config::default_dir().and_then(|d| crate::config::notification_sound(&d));
    sound(&mut n, silent, configured.as_deref());
    // Linux の通知サーバーに、押されたときの既定の動きを持たせる（これが無いと押されたが来ない）
    #[cfg(all(unix, not(target_os = "macos")))]
    n.action("default", "default");
    // 入れたアプリのときだけ AppUserModelID を付ける（開発中は付けない）
    #[cfg(windows)]
    if !tauri::is_dev() {
        n.app_id(&app.config().identifier);
    }
    #[cfg(target_os = "macos")]
    {
        let _ = notify_rust::set_application(if tauri::is_dev() {
            "com.apple.Terminal"
        } else {
            &app.config().identifier
        });
        mac::present_in_front();
    }
    let handle = n.show().map_err(|e| e.to_string())?;
    std::thread::spawn(move || {
        let mut kind = None;
        if let Err(e) = handle.wait_for_response(|r: &NotificationResponse| {
            kind = match r {
                NotificationResponse::Default | NotificationResponse::Action(_) => {
                    Some(Kind::Activated)
                }
                NotificationResponse::Reply(_) => None,
                NotificationResponse::Closed(_) => Some(Kind::Closed),
            };
        }) {
            eprintln!("notify: {e}");
        }
        let Some(kind) = kind else { return };
        if focus && matches!(kind, Kind::Activated) {
            front(&app);
        }
        let _ = app.emit("notify-response", Response { key, kind });
    });
    Ok(())
}

/// 音を付ける。`configured` は設定の音の名前（None は書いていない、空の文字列は鳴らさない）。
/// 鳴らさないときは、Linux だけ通知サーバーに鳴らさないよう頼む（macOS と Windows は指定しなければ鳴らない）。
fn sound(n: &mut Notification, silent: bool, configured: Option<&str>) {
    match sound_name(silent, configured) {
        Some(name) => {
            n.sound_name(name);
        }
        None => {
            #[cfg(all(unix, not(target_os = "macos")))]
            n.hint(notify_rust::Hint::SuppressSound(true));
        }
    }
}

/// OS に渡す音の名前。None は鳴らさない。
fn sound_name(silent: bool, configured: Option<&str>) -> Option<&str> {
    if silent {
        return None;
    }
    match configured {
        Some("") => None,
        Some(name) => Some(name),
        None => Some(DEFAULT_SOUND),
    }
}

/// OS の既定の音の名前。
#[cfg(target_os = "macos")]
const DEFAULT_SOUND: &str = "NSUserNotificationDefaultSoundName";
#[cfg(windows)]
const DEFAULT_SOUND: &str = "Default";
#[cfg(all(unix, not(target_os = "macos")))]
const DEFAULT_SOUND: &str = "message-new-instant";

/// Window を前に出す（最小化を戻し、フォーカスを移す）。
fn front(app: &AppHandle) {
    if let Some(w) = app.get_webview_window("main") {
        let _ = w.unminimize();
        let _ = w.show();
        let _ = w.set_focus();
    }
}

#[cfg(target_os = "macos")]
mod mac {
    use std::sync::Once;

    use objc2::runtime::{AnyClass, AnyObject, Bool, Imp, Sel};
    use objc2::{ffi, sel};

    /// `mac-notification-sys`（`notify-rust` の macOS の中身）が、通知センターに付ける delegate のクラス
    pub const DELEGATE: &std::ffi::CStr = c"NotificationCenterDelegate";

    /// `- (BOOL)userNotificationCenter:(NSUserNotificationCenter *)center
    /// shouldPresentNotification:(NSUserNotification *)notification`
    extern "C" fn should_present(
        _this: &AnyObject,
        _cmd: Sel,
        _center: *mut AnyObject,
        _notification: *mut AnyObject,
    ) -> Bool {
        Bool::YES
    }

    /// アプリが前に出ていても、macOS が通知のバナーを出すようにする。
    ///
    /// 通知センターは、delegate を付けたときに、答えるメソッドがあるかを調べて覚えることがある。delegate は最初の通知を
    /// 出すときに付くので、その前に呼ぶ。`mac-notification-sys` が自分で答えるようになっていたら、足さない（上書きしない）。
    pub fn present_in_front() {
        static ONCE: Once = Once::new();
        ONCE.call_once(|| {
            let Some(class) = AnyClass::get(DELEGATE) else {
                eprintln!(
                    "notify: no class {DELEGATE:?}; no banner while kisui-terminal is in front"
                );
                return;
            };
            // SAFETY: 関数の型は、上に書いたメソッドの型と同じ。`B@:@@` は、戻り値が BOOL（arm64 の macOS では C の bool）、
            // 引数が self・_cmd とオブジェクト 2 つ。class_addMethod は、クラスが自分でそのメソッドを持っていれば何もしない
            unsafe {
                let imp = std::mem::transmute::<extern "C" fn(_, _, _, _) -> _, Imp>(
                    should_present as extern "C" fn(_, _, _, _) -> _,
                );
                ffi::class_addMethod(
                    std::ptr::from_ref(class).cast_mut(),
                    sel!(userNotificationCenter:shouldPresentNotification:),
                    imp,
                    c"B@:@@".as_ptr(),
                );
            }
        });
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    /// `mac-notification-sys` を上げて delegate のクラスの名前が変わると、前に出ている間のバナーが黙って出なくなるので、ここで気づく
    #[cfg(target_os = "macos")]
    #[test]
    fn delegate_presents_in_front() {
        use objc2::runtime::AnyClass;
        use objc2::sel;

        mac::present_in_front();
        let class = AnyClass::get(mac::DELEGATE).expect("the delegate class of notify-rust");
        assert!(class
            .instance_method(sel!(userNotificationCenter:shouldPresentNotification:))
            .is_some());
    }

    #[test]
    fn sound_name_follows_silent_and_config() {
        assert_eq!(sound_name(false, None), Some(DEFAULT_SOUND));
        assert_eq!(sound_name(false, Some("Glass")), Some("Glass"));
        assert_eq!(sound_name(false, Some("")), None);
        // s=silent は設定より勝つ
        assert_eq!(sound_name(true, Some("Glass")), None);
        assert_eq!(sound_name(true, None), None);
    }
}
