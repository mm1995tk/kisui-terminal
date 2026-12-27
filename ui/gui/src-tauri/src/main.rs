// Windows の release で黒い Window を出さない（対応 OS ではないが、害は無い）。
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod askpass;
mod bookmarks;
mod browser;
mod browser_capture;
mod browser_dialog;
mod browser_frame;
mod browser_load;
mod browser_progress;
#[cfg(target_os = "linux")]
mod browser_stage;
mod browser_swipe;
mod browser_user_agent;
mod caller;
mod clipboard_history;
mod clipboard_popup;
#[cfg(target_os = "macos")]
mod closed_window;
mod config;
mod config_db;
mod config_list;
mod config_settings;
mod config_terminal;
mod connection;
mod context_rule;
mod context_rule_table;
mod cookie_check;
mod detached_db;
mod detached_place;
mod detached_tab;
mod detached_term;
mod detached_window;
mod download;
mod export;
mod favicon;
#[cfg(target_os = "macos")]
mod first_responder;
mod install;
mod locate;
mod machine_host;
mod mascot;
mod media_permission;
mod menu;
mod notify;
mod open_url;
mod passkey;
mod public_suffix;
mod relay;
mod ssh_config;
mod transfer;
mod update;
mod version;
mod window_ground;
mod workspace_context;

use std::path::PathBuf;
use std::sync::Arc;

use tauri::webview::PageLoadEvent;
use tauri::{Emitter, Manager, RunEvent, State, WindowEvent};

use askpass::AskpassServer;
use connection::Connections;

struct AppState {
    conns: Connections,
    askpass: Arc<AskpassServer>,
}

/// `~/.ssh/config` のホスト一覧（「ローカル」は含まない。画面側で足す）。
#[tauri::command]
fn list_ssh_hosts(webview: tauri::Webview) -> Result<Vec<String>, String> {
    crate::caller::from_main(&webview)?;
    Ok(std::env::var_os("HOME")
        .map(PathBuf::from)
        .map(|h| ssh_config::list_hosts(&h))
        .unwrap_or_default())
}

/// 手元の設定ファイル（config.toml に config.local.toml を重ねたもの）の `[[gui.machines]]` と `[gui.browser]`。
/// 間違いがあれば「ファイル:行: 理由」を返す（画面は起動しない）。
#[tauri::command]
fn config_gui(webview: tauri::Webview) -> Result<config::GuiConfig, String> {
    crate::caller::from_main(&webview)?;
    config::load_default()
}

/// Window が設定を書く・読むコマンドの、設定のフォルダ。決まらなければ（`$HOME` が無い）、画面に返す理由。
fn config_dir_or_err() -> Result<std::path::PathBuf, config_list::EditError> {
    config::default_dir().ok_or_else(|| {
        config_list::EditError::File("設定のフォルダが分かりません（$HOME がありません）".into())
    })
}

/// Window でマシンを足す・名前を変える・外す。`config.local.toml` の `[[gui.machines]]` に書き（`config.toml` には書かない）、
/// 書いたあとのマシンの一覧（`config_gui` の `machines` と同じ形）を返す。書けなければ `{ kind, detail }`（config_list.rs の EditError）。
#[tauri::command(async)]
fn config_machine_edit(
    webview: tauri::Webview,
    edit: config_list::MachineEdit,
) -> Result<Vec<config::ConfigMachine>, config_list::EditError> {
    crate::caller::from_main(&webview).map_err(config_list::EditError::File)?;
    let dir = config_dir_or_err()?;
    config_list::edit_machine(&dir, edit)
}

/// Window が知る、手元の DB の接続（`config.local.toml` の `[[db.connections]]` と、`config.toml` の接続の名前）。config_db.rs。
#[tauri::command(async)]
fn config_db_connections(
    webview: tauri::Webview,
) -> Result<config_db::DbConnections, config_list::EditError> {
    crate::caller::from_main(&webview).map_err(config_list::EditError::File)?;
    let dir = config_dir_or_err()?;
    config_db::list(&dir)
}

/// Window で手元の DB の接続を足す・直す・消す。`config.local.toml` の `[[db.connections]]` に書き（`config.toml` には書かない。パスワードは書かない）、
/// 書いたあとの `config_db_connections` と同じ形を返す。書けなければ `{ kind, detail }`（config_list.rs の EditError）。
#[tauri::command(async)]
fn config_db_connection_edit(
    webview: tauri::Webview,
    edit: config_db::DbEdit,
) -> Result<config_db::DbConnections, config_list::EditError> {
    crate::caller::from_main(&webview).map_err(config_list::EditError::File)?;
    let dir = config_dir_or_err()?;
    config_db::edit(&dir, edit)
}

/// Window で、手元のマシンの新しいターミナルが始まるフォルダとシェルを変える。`config.local.toml` の `[server]` に書き（無い項目は消す）、
/// 書いたあとの手元のマシンの分（`config_gui` の `localTerminal` と同じ形）を返す。書けなければ `{ kind, detail }`（config_list.rs の EditError）。
#[tauri::command(async)]
fn config_local_terminal_edit(
    webview: tauri::Webview,
    start_dir: Option<String>,
    shell: Option<String>,
) -> Result<config::TermDefaults, config_list::EditError> {
    crate::caller::from_main(&webview).map_err(config_list::EditError::File)?;
    let dir = config_dir_or_err()?;
    let (_, home, _) = config::env();
    config_terminal::edit_local(&dir, home.as_deref(), start_dir, shell)
}

/// 設定の画面（Cmd+,）に出す、2 つの設定ファイルに書いてある値と Shortcut。config_settings.rs。
#[tauri::command(async)]
fn config_settings(
    webview: tauri::Webview,
) -> Result<config_settings::Settings, config_settings::SettingError> {
    crate::caller::from_main(&webview)?;
    config_settings::read(&settings_dir()?)
}

/// 設定の画面で、設定 `id` を変える。`config.local.toml` に書き（`value` が無ければ、そこから消す）、書いたあとの `config_settings` と同じ形を返す。
/// 書けたら、kisui-terminal のほかの画面（Detached Window）にも `setting-written` で名前を知らせる（読み直して、その場で効かせる）。
/// 書けなければ `{ kind, detail }`（config_settings.rs の SettingError）。
#[tauri::command(async)]
fn config_setting_edit(
    webview: tauri::Webview,
    app: tauri::AppHandle,
    id: String,
    value: Option<config_settings::SettingValue>,
) -> Result<config_settings::Settings, config_settings::SettingError> {
    crate::caller::from_main(&webview)?;
    let (_, home, _) = config::env();
    let after = config_settings::write(&settings_dir()?, home.as_deref(), &id, value)?;
    let _ = app.emit("setting-written", id);
    Ok(after)
}

/// 設定の画面で、Shortcut `key` のコマンドを変える。`config.local.toml` の `[gui.shortcuts]` に書き（`command` が無ければ、そこから消す）、
/// 書いたあとの `config_settings` と同じ形を返す。
#[tauri::command(async)]
fn config_shortcut_edit(
    webview: tauri::Webview,
    key: String,
    command: Option<String>,
) -> Result<config_settings::Settings, config_settings::SettingError> {
    crate::caller::from_main(&webview)?;
    config_settings::write_shortcut(&settings_dir()?, &key, command)
}

/// 設定の画面が読み書きする設定のフォルダ。
fn settings_dir() -> Result<std::path::PathBuf, config_settings::SettingError> {
    config::default_dir().ok_or_else(|| {
        config_settings::SettingError::File(
            "設定のフォルダが分かりません（$HOME がありません）".into(),
        )
    })
}

/// 選べる通知の音の名前（設定の画面）。
#[tauri::command(async)]
fn notification_sounds(webview: tauri::Webview) -> Result<Vec<String>, String> {
    crate::caller::from_main(&webview)?;
    Ok(config_settings::sounds(config::env().1.as_deref()))
}

/// kisui-terminal を再起動する（設定の画面。起動のときだけ読む設定を効かせる）。`kisui serve` は止まらない。
#[tauri::command]
fn app_restart(webview: tauri::Webview, app: tauri::AppHandle) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    app.request_restart();
    Ok(())
}

/// 画面の言葉（設定ファイルの `ui-language`。`"en"` か `"ja"`。無い・分からない値は `"en"`）。画面は起動時に 1 度だけ読む。
/// kisui-terminal の画面（Main Window・Detached Window・クリップボードの履歴の Window）のどれもが呼ぶ。
#[tauri::command]
fn ui_language(webview: tauri::Webview) -> Result<&'static str, String> {
    if webview.label() != clipboard_popup::LABEL {
        caller::from_app_screen(&webview)?;
    }
    Ok(config::ui_language_default())
}

/// Pane のすき間（設定ファイルの `[gui.panes] gap`。px。書いていなければ None）。画面は、起動のときと、設定の画面で変えたときに読む。Pane を並べる画面（Main Window・Detached Window）が呼ぶ。
#[tauri::command]
fn pane_gap(webview: tauri::Webview) -> Result<Option<u8>, String> {
    caller::from_app_screen(&webview)?;
    Ok(config::pane_gap_default())
}

/// フルスクリーンの Window（macOS のほかは、いつも）に敷く画像（設定ファイルの `[gui.window] image`）の中身。書いていなければ空
/// （画面が、kisui-terminal に付いている絵を敷く）。
#[tauri::command(async)]
fn window_image(webview: tauri::Webview) -> Result<tauri::ipc::Response, String> {
    caller::from_app_screen(&webview)?;
    let bytes = match config::window_image_default() {
        Some(path) => config::read_window_image(&path)?,
        None => Vec::new(),
    };
    Ok(tauri::ipc::Response::new(bytes))
}

/// kisui につなぐ。`target` は ssh のホスト名か `@local`。`id` は画面側が決める（イベントの宛先）。
/// メインスレッドの外で動かす。「ローカル」は、ログインシェルが PATH を答えるのを待つことがある（locate.rs）
#[tauri::command(async)]
fn connect(
    webview: tauri::Webview,
    app: tauri::AppHandle,
    state: State<AppState>,
    id: String,
    target: String,
) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    state.conns.open(&app, &state.askpass, id, &target)
}

/// プロトコルの 1 メッセージを送る。
/// メインスレッドの外で動かす。ssh が詰まって読まなくなると、書き終わるまで待つことがある（メインスレッドで待つと Window が止まり、切ることもできない）。
/// 届ける順番は、前の send の答えを待ってから次を送る画面の側（connect.ts）が守る。
#[tauri::command(async)]
fn send(
    webview: tauri::Webview,
    state: State<AppState>,
    id: String,
    text: String,
) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    state.conns.send(&id, &text)
}

/// 接続を閉じる（待っている ssh の質問も取り消す）。リモートの kisui serve は止まらない。
#[tauri::command]
fn disconnect(webview: tauri::Webview, state: State<AppState>, id: String) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    state.askpass.cancel_conn(&id);
    state.conns.close(&id);
    Ok(())
}

/// リモートに入れるものの説明（ユーザーに聞くときに見せる）。
#[tauri::command]
fn install_plan(webview: tauri::Webview) -> Result<install::InstallPlan, String> {
    crate::caller::from_main(&webview)?;
    install::plan()
}

/// リモートに kisui を入れる。画面がユーザーに聞いたあとにだけ呼ぶ（ここでは聞かない）。
/// `id` は askpass の質問の宛先（接続の id と同じ形）。
#[tauri::command]
async fn install_remote(
    webview: tauri::Webview,
    state: State<'_, AppState>,
    id: String,
    target: String,
) -> Result<install::InstallResult, String> {
    crate::caller::from_main(&webview)?;
    if id.is_empty() || id.len() > 64 {
        return Err("invalid connection id".into());
    }
    let ask = Arc::clone(&state.askpass);
    tauri::async_runtime::spawn_blocking(move || install::install(&target, &ask, &id))
        .await
        .map_err(|e| e.to_string())?
}

/// 入れている最中の取り消し（「切る」）。待っている ssh の質問を消し、あとで来る質問（ssh のパスワードの聞き直し）も断り、
/// 転送中の ssh を殺す。入れる処理は `cancelled` で終わる（取得中の curl は終わるのを待つ）。
#[tauri::command]
fn install_cancel(
    webview: tauri::Webview,
    state: State<AppState>,
    id: String,
) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    state.askpass.abort_conn(&id);
    Ok(())
}

/// ssh の質問（askpass）への答え。`None` は取り消し。
#[tauri::command]
fn askpass_reply(
    webview: tauri::Webview,
    state: State<AppState>,
    request_id: u64,
    value: Option<String>,
) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    state.askpass.reply(request_id, value);
    Ok(())
}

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

/// macOS：Window `label` の画面（webview）の大きさを、tauri ではなく AppKit の自動リサイズで Window に合わせる。
/// メインの Window と、クリップボードの履歴の Window（clipboard_popup.rs）と、Detached Window（detached_window.rs）に使う。
///
/// tauri の feature `unstable` では、`WebviewWindow` の webview も子の webview として置かれ、Window の大きさが変わるたびに
/// tauri が大きさを当て直す。そのとき、tao の知らせた大きさ（物理ピクセル。知らせを作った時点の倍率で直したもの）を、知らせを
/// 受けた時点の倍率で論理ピクセルに戻す。その間に倍率が変わると（全画面の Window が、Retina の Mac と倍率の違う外部
/// ディスプレイの間で移るとき。外部ディスプレイが省電力から戻るときなど）、画面の大きさが 2 つの倍率の比だけずれたまま
/// 残る（大きくなれば右と下が Window からはみ出し、小さくなれば右と下が空く）。そこで tauri の当て直しを止め、webview を
/// 親の view いっぱいに置いて、親に合わせて伸び縮みさせる（点の単位なので、倍率に左右されない）。
#[cfg(target_os = "macos")]
pub(crate) fn fill_window(app: &tauri::AppHandle, label: &str) -> tauri::Result<()> {
    use objc2_app_kit::NSAutoresizingMaskOptions;

    let Some(webview) = app.get_webview(label) else {
        eprintln!(
            "kisui-terminal: the screen does not follow the Window's size: no webview {label}"
        );
        return Ok(());
    };
    webview.set_auto_resize(false)?;
    webview.with_webview(|pv| {
        // ここで抜けると、tauri の当て直しは止めたまま、webview は Window に合わなくなる。原因を追えるようにログに残す
        let Some((v, _)) = browser::wk_webview(&pv) else {
            eprintln!("kisui-terminal: the screen does not follow the Window's size: no WKWebView");
            return;
        };
        // SAFETY: with_webview の閉包はメインスレッドで動く。生きている view の親を読むだけ
        let Some(parent) = (unsafe { v.superview() }) else {
            eprintln!("kisui-terminal: the screen does not follow the Window's size: the view has no parent");
            return;
        };
        v.setFrame(parent.bounds());
        v.setAutoresizingMask(
            NSAutoresizingMaskOptions::ViewWidthSizable
                | NSAutoresizingMaskOptions::ViewHeightSizable,
        );
    })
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
        .on_permission_request(|webview, kind| media_permission::decide(webview.label(), &kind))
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
                // 殻が作った Detached Window のラベルでなければ、何もしない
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
                fill_window(app.handle(), caller::MAIN)?;
                first_responder::keep_in_web_view(app.handle(), caller::MAIN)?;
            }
            // Linux：メインの Window の画面の上に、内蔵ブラウザのページを重ねられるようにする（browser_stage.rs）
            #[cfg(target_os = "linux")]
            browser_frame::prepare_screen(app.handle(), caller::MAIN)?;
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
            list_ssh_hosts,
            ui_language,
            pane_gap,
            window_ground::window_ground,
            window_ground::window_plates,
            window_image,
            mascot::mascot_load,
            mascot::mascot_reload,
            mascot::mascot_commit,
            mascot::mascot_list,
            mascot::mascot_select,
            config_gui,
            config_machine_edit,
            config_local_terminal_edit,
            config_db_connections,
            config_db_connection_edit,
            config_settings,
            config_setting_edit,
            config_shortcut_edit,
            notification_sounds,
            app_restart,
            connect,
            send,
            disconnect,
            askpass_reply,
            install_plan,
            install_remote,
            install_cancel,
            menu::window_close,
            detached_window::detached_window_open,
            detached_window::detached_window_close,
            detached_window::detached_window_focus,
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
            open_url::browser_resolve_url,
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
