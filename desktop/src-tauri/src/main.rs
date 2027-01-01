// Windows の release で黒い Window を出さない（対応 OS ではないが、害は無い）。
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use std::sync::Arc;

use tauri::webview::PageLoadEvent;
use tauri::{Manager, RunEvent, WindowEvent};

use kisui_browser_native::{bookmarks, browser, browser_dialog, download, machine_host, passkey};
use kisui_db_native::{config_db, detached_db, export};
use kisui_native::askpass::AskpassServer;
use kisui_native::commands::AppState;
use kisui_native::connection::Connections;
use kisui_native::detached_window::Held;
#[cfg(target_os = "linux")]
use kisui_native::page_frame;
use kisui_native::{
    askpass, caller, clipboard_history, clipboard_popup, commands, config, detached_place,
    detached_tab, detached_term, detached_window, edit_keys, locate, mascot, media_permission,
    menu, notify, open_url, transfer, update, version, window_ground, workspace_context,
};
#[cfg(target_os = "macos")]
use kisui_native::{closed_window, first_responder, key_repeat, webview};

/// tauri の設定（tauri.conf.json）。内蔵ブラウザの DevTools（ブラウザのタブの Dialog の `i`。#205）のために tauri の feature `devtools` を入れて
/// いるので、release では、メイン Window（kisui-terminal の画面）の DevTools を切る（タブのページだけで使う。browser.rs の tab_builder）。
/// macOS では、Window を透かす（後ろのデスクトップを見せる。window_ground.rs）。
fn context() -> tauri::Context<tauri::Wry> {
    #[allow(unused_mut)]
    let mut ctx = tauri::generate_context!();
    #[cfg(not(debug_assertions))]
    for w in &mut ctx.config_mut().app.windows {
        w.devtools = Some(false);
    }
    #[cfg(target_os = "macos")]
    for w in &mut ctx.config_mut().app.windows {
        w.transparent = true;
        w.background_color = None;
    }
    ctx
}

/// メインの Window は見えない状態で作り（tauri.conf.json の `visible: false`）、画面の最初の読み込みが終わってから見せる。
/// 作った時点で見せると、WKWebView が最初に描くまでの間、Window が白く光る（#594）。
fn show_main_window(app: &tauri::AppHandle) {
    if let Some(w) = app.get_window(caller::MAIN) {
        if !w.is_visible().unwrap_or(false) {
            let _ = w.show();
            // macOS：クリップボードの履歴の Window を、隠したまま作っておく（#693。clipboard_popup.rs の `prepare`）
            clipboard_popup::prepare(app);
        }
    }
}

/// 画面の読み込みが終わらなくても Window を出すための安全策（読み込みの失敗で Window が出ないままにならないように）。
const SHOW_MAIN_WINDOW_DEADLINE: std::time::Duration = std::time::Duration::from_secs(3);

fn main() {
    // ssh が SSH_ASKPASS としてこの実行ファイルを起動したときは、Window を出さず質問を本体に中継する。
    if std::env::var_os(askpass::ENV_SOCK).is_some() {
        let prompt = std::env::args().nth(1).unwrap_or_default();
        std::process::exit(askpass::run_helper(&prompt));
    }
    // 外のブラウザが native messaging の受け口として（登録のファイルの指すスクリプトから）起動したときは、Window を出さず、
    // 拡張機能のメッセージを動いている Window に中継する（passkey.rs）。
    let args: Vec<_> = std::env::args_os().collect();
    if args.len() >= 3 && args[1] == passkey::HOST_FLAG {
        std::process::exit(passkey::run_host(std::path::Path::new(&args[2])));
    }

    // macOS：押し続けたキーを繰り返す。AppKit が設定を読む前に決める（key_repeat.rs）
    #[cfg(target_os = "macos")]
    key_repeat::repeat_held_keys();

    let builder = tauri::Builder::default()
        .plugin(tauri_plugin_clipboard_manager::init())
        // クリップボードの履歴を kisui-terminal の外から開く全体のキー（clipboard_popup.rs）
        .plugin(tauri_plugin_global_shortcut::Builder::new().build());
    // 自動更新（AppImage と .dmg の版だけ。update.rs）
    #[cfg(feature = "updater")]
    let builder = builder.plugin(tauri_plugin_updater::Builder::new().build());
    #[cfg(target_os = "macos")]
    let builder = builder.plugin(closed_window::init());
    builder
        // リーダーの案内を運ぶキャラクターの画像（mascot.rs）。画面は `mascot_load` が付けた番号だけを渡す。
        // ファイルを読むので、メインスレッドの外で答える
        .register_asynchronous_uri_scheme_protocol(mascot::SCHEME, |ctx, req, responder| {
            let webview = ctx.webview_label().to_string();
            let path = req.uri().path().to_string();
            std::thread::spawn(move || responder.respond(mascot::respond(&webview, &path)));
        })
        // マイク・カメラを使おうとした WebView への答え（media_permission.rs）。決めないと wry は黙って許す
        .on_permission_request(|webview, kind| {
            media_permission::decide(browser::is_tab_label(webview.label()), &kind)
        })
        .on_menu_event(|app, event| {
            if event.id() == menu::CLOSE_ID {
                menu::on_close(app);
            }
        })
        // 画面の読み込みが終わったら Window を見せる（子の webview＝内蔵ブラウザのタブの読み込みでは見せない）。
        // Detached Window（detached_window.rs）も同じ
        .on_page_load(|webview, payload| {
            if !matches!(payload.event(), PageLoadEvent::Finished) {
                return;
            }
            if webview.label() == caller::MAIN {
                show_main_window(webview.app_handle());
            } else {
                // native 側が作った Detached Window のラベルでなければ、何もしない
                detached_window::show(webview.app_handle(), webview.label());
            }
        })
        .manage(update::Updates::default())
        .manage(transfer::Transfers::default())
        .manage(browser::Tabs::default())
        .manage(download::Downloads::default())
        .manage(detached_window::DetachedWindows::default())
        .manage(detached_term::DetachedTerms::default())
        .manage(detached_place::Places::default())
        .setup(|app| {
            // Detached Window がタブを持ったまま閉じたとき、タブの種類ごとの App に知らせる
            app.state::<detached_window::DetachedWindows>()
                .on_orphan(|app, held| match held {
                    Held::Browser(tab) => browser::on_holder_destroyed(app, tab),
                    Held::Database(tab) => detached_db::on_holder_destroyed(app, tab),
                    Held::Terminal { machine, workspace } => {
                        detached_term::on_holder_destroyed(app, machine, workspace)
                    }
                });
            version::init(app.package_info().version.to_string());
            let handle = app.handle().clone();
            std::thread::spawn(move || {
                std::thread::sleep(SHOW_MAIN_WINDOW_DEADLINE);
                let h = handle.clone();
                let _ = handle.run_on_main_thread(move || show_main_window(&h));
            });
            // macOS：メインの Window の画面の大きさを、Window の大きさに AppKit で合わせる（fill_window）
            #[cfg(target_os = "macos")]
            {
                webview::fill_window(app.handle(), caller::MAIN)?;
                first_responder::keep_in_web_view(app.handle(), caller::MAIN)?;
            }
            // Linux：メインの Window の画面の上に、内蔵ブラウザのページを重ねられるようにする（page_stage.rs）
            #[cfg(target_os = "linux")]
            page_frame::prepare_screen(app.handle(), caller::MAIN)?;
            // 「ローカル」の kisui のターミナルに渡す PATH を、先にログインシェルに聞いておく（locate.rs）
            locate::warm_up();
            // 前の起動で Detached Window にあったタブと、その位置と大きさを読む（detached_place.rs。#616）
            detached_place::start(app.handle());
            // クリップボードの履歴を読み込み、OS のクリップボードの見張りを始める（clipboard_history.rs）
            clipboard_history::start(app.handle());
            // 全体のキー（Option+Space・Alt+Space）で、履歴の小さな Window を出す（clipboard_popup.rs）
            clipboard_popup::start(app.handle());
            // Mac の「閉じる」（Cmd+W）を、今の欄を閉じる動きに差し替える（menu.rs）
            #[cfg(target_os = "macos")]
            menu::install(app.handle())?;
            let askpass = AskpassServer::start(app.handle().clone())?;
            // リモートのマシンの localhost の URL を開く中継（open_url.rs・relay.rs）
            app.manage(open_url::Forwards::new(Arc::clone(&askpass)));
            app.manage(machine_host::MachineHosts::default());
            // パスキーのときに外のブラウザへ移り、Cookie を写して戻る受け口（passkey.rs）
            passkey::setup(app.handle(), config::load_default().ok().as_ref());
            app.manage(AppState {
                conns: Connections::default(),
                askpass,
            });
            Ok(())
        })
        .invoke_handler(tauri::generate_handler![
            commands::list_ssh_hosts,
            commands::ui_language,
            commands::pane_gap,
            window_ground::window_ground,
            window_ground::window_plates,
            commands::window_image,
            mascot::mascot_load,
            mascot::mascot_reload,
            mascot::mascot_commit,
            mascot::mascot_list,
            mascot::mascot_select,
            commands::config_gui,
            commands::config_machine_edit,
            commands::config_local_terminal_edit,
            config_db::config_db_connections,
            config_db::config_db_connection_edit,
            commands::config_settings,
            commands::config_setting_edit,
            commands::config_shortcut_edit,
            commands::notification_sounds,
            commands::app_restart,
            commands::connect,
            commands::send,
            commands::disconnect,
            commands::askpass_reply,
            commands::install_plan,
            commands::install_remote,
            commands::install_cancel,
            menu::window_close,
            edit_keys::edit_keys_to_screen,
            detached_window::detached_window_open,
            detached_window::detached_window_close,
            detached_window::detached_window_focus,
            detached_window::detached_window_ready,
            detached_window::main_window_focus,
            detached_window::detached_request,
            detached_tab::detached_tab_send,
            detached_tab::detached_tab_deliver,
            detached_place::detached_saved,
            detached_place::detached_saved_drop,
            detached_db::db_detach,
            detached_db::db_attach,
            detached_db::detached_db_send,
            detached_db::detached_db_deliver,
            detached_term::term_detach,
            detached_term::term_attach,
            detached_term::detached_term_send,
            detached_term::detached_term_deliver,
            open_url::open_url_external,
            machine_host::browser_resolve_url,
            machine_host::browser_machine_hosts,
            browser::browser_open,
            browser::browser_bounds,
            browser::browser_visible,
            browser::browser_overlay_enable,
            browser::browser_layer,
            browser::browser_focus,
            browser::browser_go,
            browser::browser_nav,
            browser::browser_stop,
            browser::browser_close,
            browser::browser_discard,
            browser::browser_detach,
            browser::browser_attach,
            browser::detached_browser_bounds,
            browser::detached_browser_hide,
            browser::detached_browser_focus,
            browser::detached_browser_layer,
            browser::browser_tabs_load,
            browser::browser_tabs_save,
            browser::browser_zoom,
            browser::browser_find,
            browser::browser_devtools,
            browser_dialog::browser_dialog_answer,
            browser_dialog::detached_browser_dialog_answer,
            browser::browser_passkey_login,
            bookmarks::browser_bookmarks_load,
            bookmarks::browser_bookmarks_save,
            bookmarks::browser_firefox_bookmarks_load,
            workspace_context::workspace_context_load,
            workspace_context::workspace_context_save,
            workspace_context::workspace_context_fix,
            workspace_context::workspace_context_memo,
            download::download_open,
            download::download_reveal,
            export::export_save_text,
            clipboard_history::clipboard_history_list,
            clipboard_popup::clipboard_popup_copy,
            clipboard_popup::clipboard_popup_dismiss,
            notify::notify_show,
            transfer::transfer_dest,
            transfer::transfer_write_begin,
            transfer::transfer_write_open,
            transfer::transfer_write_chunk,
            transfer::transfer_write_end,
            transfer::transfer_write_close,
            transfer::transfer_read_list,
            transfer::transfer_read_approve,
            transfer::transfer_read_open,
            transfer::transfer_read_next,
            transfer::transfer_read_close,
            update::update_check,
            update::update_check_now,
            update::update_install
        ])
        .build(context())
        .expect("failed to build kisui-terminal")
        .run(|app, event| {
            // Main Window が閉じたら、隠れている履歴の Window と、Detached Window も全部閉じる（残るとアプリが終わらない）
            if let RunEvent::WindowEvent {
                label,
                event: WindowEvent::Destroyed,
                ..
            } = &event
            {
                if label == caller::MAIN {
                    clipboard_popup::close(app);
                    // Detached Window の位置と大きさを、閉じる前に書く（次の起動で開き直す。#616）
                    detached_place::on_quit(app);
                    detached_window::close_all(app);
                } else {
                    // Detached Window が閉じたら、忘れて Main Window の画面に知らせる
                    detached_window::on_destroyed(app, label);
                }
            }
            // macOS：起動時に kisui-terminal が前にいなくて、クリップボードの履歴の Window を作っておけなかったときは、
            // メイン Window にフォーカスが来た（kisui-terminal が前に出た）ときに作る（#693。clipboard_popup.rs の `prepare`）
            if let RunEvent::WindowEvent {
                label,
                event: WindowEvent::Focused(true),
                ..
            } = &event
            {
                if label == caller::MAIN {
                    clipboard_popup::prepare(app);
                }
            }
            // Terminal tab を持つ Detached Window を利用者が閉じようとしたら、閉じるのを止めて、Main Window の画面に
            // タブを閉じるよう頼む（確認の Dialog は Main Window に出る。#609）
            // Database tab を持つ Detached Window も同じ（タブを閉じてから、Main Window の画面が Window を閉じる。#611）
            // 種類の違う Pane を並べた Window は、中身を全部閉じるよう頼む（#753）
            if let RunEvent::WindowEvent {
                label,
                event: WindowEvent::CloseRequested { api, .. },
                ..
            } = &event
            {
                if detached_window::on_close_requested(app, label)
                    || detached_term::on_close_requested(app, label)
                    || detached_db::on_close_requested(app, label)
                {
                    api.prevent_close();
                }
            }
            // Detached Window が動いた・大きさが変わったら、位置と大きさを書き直す（#616）
            if let RunEvent::WindowEvent {
                label,
                event: WindowEvent::Moved(_) | WindowEvent::Resized(_),
                ..
            } = &event
            {
                detached_place::on_window_changed(app, label);
            }
            // アプリを終える頼み（Tauri の app.exit()・最後の Window が消えた）。Detached Window が閉じていく前に、位置と大きさを書く
            if let RunEvent::ExitRequested { .. } = &event {
                detached_place::on_quit(app);
            }
            if let RunEvent::Exit = event {
                // macOS の Cmd+Q（PredefinedMenuItem::quit）は、ExitRequested も Window の Destroyed も無く、ここにだけ来る。
                // 待っている書き込みのスレッドごと終わるので、ここで書く（ほかの終わり方では、もう書いてあるので何もしない）
                detached_place::on_quit(app);
                if let Some(s) = app.try_state::<AppState>() {
                    s.conns.close_all();
                    if let Some(b) = app.try_state::<open_url::Forwards>() {
                        b.close_all();
                    }
                    s.askpass.cleanup();
                }
            }
        });
}

#[cfg(test)]
mod tests {
    /// nightly の設定は `app.windows` を丸ごと置き換える（配列は重ねられない）ので、`title` のほかは普通の版と同じにしておく。
    /// 食い違うと、nightly だけ Window が見えた状態で作られ、白く光る（#594）。
    #[test]
    fn nightly_window_matches_stable_except_title() {
        let window = |f: &str| -> serde_json::Value {
            let p = std::path::Path::new(env!("CARGO_MANIFEST_DIR")).join(f);
            let v: serde_json::Value = serde_json::from_slice(&std::fs::read(p).unwrap()).unwrap();
            let mut w = v["app"]["windows"][0].clone();
            w.as_object_mut().unwrap().remove("title");
            w
        };
        let stable = window("tauri.conf.json");
        assert_eq!(stable["visible"], false);
        assert_eq!(stable, window("tauri.nightly.conf.json"));
    }
}
