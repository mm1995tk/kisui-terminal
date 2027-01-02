//! 画面が呼ぶ命令のうち、設定の読み書き・`kisui serve` への接続・リモートに入れる・ssh の質問の答え。
//! ほかの命令は、それぞれの部品のファイルにある。

use std::path::PathBuf;
use std::sync::Arc;

use tauri::{Emitter, State};

use crate::askpass::AskpassServer;
use crate::connection::Connections;

/// native 側が持つもの：`kisui serve` への接続と、ssh の質問の受け口。
pub struct AppState {
    pub conns: Connections,
    pub askpass: Arc<AskpassServer>,
}

/// `~/.ssh/config` のホスト一覧（「ローカル」は含まない。画面側で足す）。
#[tauri::command]
pub fn list_ssh_hosts(webview: tauri::Webview) -> Result<Vec<String>, String> {
    crate::caller::from_main(&webview)?;
    Ok(std::env::var_os("HOME")
        .map(PathBuf::from)
        .map(|h| crate::ssh_config::list_hosts(&h))
        .unwrap_or_default())
}

/// 手元の設定ファイル（config.toml に config.local.toml を重ねたもの）の `[[gui.machines]]` と `[gui.browser]`。
/// 間違いがあれば「ファイル:行: 理由」を返す（画面は起動しない）。
#[tauri::command]
pub fn config_gui(webview: tauri::Webview) -> Result<crate::config::GuiConfig, String> {
    crate::caller::from_main(&webview)?;
    crate::config::load_default()
}

/// Window でマシンを足す・名前を変える・外す。`config.local.toml` の `[[gui.machines]]` に書き（`config.toml` には書かない）、
/// 書いたあとのマシンの一覧（`config_gui` の `machines` と同じ形）を返す。書けなければ `{ kind, detail }`（config_list.rs の EditError）。
#[tauri::command(async)]
pub fn config_machine_edit(
    webview: tauri::Webview,
    edit: crate::config_list::MachineEdit,
) -> Result<Vec<crate::config::ConfigMachine>, crate::config_list::EditError> {
    crate::caller::from_main(&webview).map_err(crate::config_list::EditError::File)?;
    let dir = crate::config_list::default_dir()?;
    crate::config_list::edit_machine(&dir, edit)
}

/// Window で、手元のマシンの新しいターミナルが始まるフォルダとシェルを変える。`config.local.toml` の `[server]` に書き（無い項目は消す）、
/// 書いたあとの手元のマシンの分（`config_gui` の `localTerminal` と同じ形）を返す。書けなければ `{ kind, detail }`（config_list.rs の EditError）。
#[tauri::command(async)]
pub fn config_local_terminal_edit(
    webview: tauri::Webview,
    start_dir: Option<String>,
    shell: Option<String>,
) -> Result<crate::config::TermDefaults, crate::config_list::EditError> {
    crate::caller::from_main(&webview).map_err(crate::config_list::EditError::File)?;
    let dir = crate::config_list::default_dir()?;
    let (_, home, _) = crate::config::env();
    crate::config_terminal::edit_local(&dir, home.as_deref(), start_dir, shell)
}

/// 設定の画面（Cmd+,）に出す、2 つの設定ファイルに書いてある値と Shortcut。config_settings.rs。
#[tauri::command(async)]
pub fn config_settings(
    webview: tauri::Webview,
) -> Result<crate::config_settings::Settings, crate::config_settings::SettingError> {
    crate::caller::from_main(&webview)?;
    crate::config_settings::read(&settings_dir()?)
}

/// 設定の画面で、設定 `id` を変える。`config.local.toml` に書き（`value` が無ければ、そこから消す）、書いたあとの `config_settings` と同じ形を返す。
/// 書けたら、kisui-terminal のほかの画面（Detached Window）にも `setting-written` で名前を知らせる（読み直して、その場で効かせる）。
/// 書けなければ `{ kind, detail }`（config_settings.rs の SettingError）。
#[tauri::command(async)]
pub fn config_setting_edit(
    webview: tauri::Webview,
    app: tauri::AppHandle,
    id: String,
    value: Option<crate::config_settings::SettingValue>,
) -> Result<crate::config_settings::Settings, crate::config_settings::SettingError> {
    crate::caller::from_main(&webview)?;
    let (_, home, _) = crate::config::env();
    let after = crate::config_settings::write(&settings_dir()?, home.as_deref(), &id, value)?;
    let _ = app.emit("setting-written", id);
    Ok(after)
}

/// 設定の画面で、Shortcut `key` のコマンドを変える。`config.local.toml` の `[gui.shortcuts]` に書き（`command` が無ければ、そこから消す）、
/// 書いたあとの `config_settings` と同じ形を返す。
#[tauri::command(async)]
pub fn config_shortcut_edit(
    webview: tauri::Webview,
    key: String,
    command: Option<String>,
) -> Result<crate::config_settings::Settings, crate::config_settings::SettingError> {
    crate::caller::from_main(&webview)?;
    crate::config_settings::write_shortcut(&settings_dir()?, &key, command)
}

/// 設定の画面が読み書きする設定のフォルダ。
fn settings_dir() -> Result<std::path::PathBuf, crate::config_settings::SettingError> {
    crate::config::default_dir().ok_or_else(|| {
        crate::config_settings::SettingError::File(
            "設定のフォルダが分かりません（$HOME がありません）".into(),
        )
    })
}

/// 選べる通知の音の名前（設定の画面）。
#[tauri::command(async)]
pub fn notification_sounds(webview: tauri::Webview) -> Result<Vec<String>, String> {
    crate::caller::from_main(&webview)?;
    Ok(crate::config_settings::sounds(
        crate::config::env().1.as_deref(),
    ))
}

/// kisui-terminal を再起動する（設定の画面。起動のときだけ読む設定を効かせる）。`kisui serve` は止まらない。
#[tauri::command]
pub fn app_restart(webview: tauri::Webview, app: tauri::AppHandle) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    app.request_restart();
    Ok(())
}

/// 画面の言葉（設定ファイルの `ui-language`。`"en"` か `"ja"`。無い・分からない値は `"en"`）。画面は起動時に 1 度だけ読む。
/// kisui-terminal の画面（Main Window・Detached Window・クリップボードの履歴の Window）のどれもが呼ぶ。
#[tauri::command]
pub fn ui_language(webview: tauri::Webview) -> Result<&'static str, String> {
    if webview.label() != crate::clipboard_popup::LABEL {
        crate::caller::from_app_screen(&webview)?;
    }
    Ok(crate::config::ui_language_default())
}

/// Pane のすき間（設定ファイルの `[gui.panes] gap`。px。書いていなければ None）。画面は、起動のときと、設定の画面で変えたときに読む。Pane を並べる画面（Main Window・Detached Window）が呼ぶ。
#[tauri::command]
pub fn pane_gap(webview: tauri::Webview) -> Result<Option<u8>, String> {
    crate::caller::from_app_screen(&webview)?;
    Ok(crate::config::pane_gap_default())
}

/// フルスクリーンの Window（macOS のほかは、いつも）に敷く画像（設定ファイルの `[gui.window] image`）の中身。書いていなければ空
/// （画面が、kisui-terminal に付いている絵を敷く）。
#[tauri::command(async)]
pub fn window_image(webview: tauri::Webview) -> Result<tauri::ipc::Response, String> {
    crate::caller::from_app_screen(&webview)?;
    let bytes = match crate::config::window_image_default() {
        Some(path) => crate::config::read_window_image(&path)?,
        None => Vec::new(),
    };
    Ok(tauri::ipc::Response::new(bytes))
}

/// kisui につなぐ。`target` は ssh のホスト名か `@local`。`id` は画面側が決める（イベントの宛先）。
/// メインスレッドの外で動かす。「ローカル」は、ログインシェルが PATH を答えるのを待つことがある（locate.rs）
#[tauri::command(async)]
pub fn connect(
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
pub fn send(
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
pub fn disconnect(
    webview: tauri::Webview,
    state: State<AppState>,
    id: String,
) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    state.askpass.cancel_conn(&id);
    state.conns.close(&id);
    Ok(())
}

/// リモートに入れるものの説明（ユーザーに聞くときに見せる）。
#[tauri::command]
pub fn install_plan(webview: tauri::Webview) -> Result<crate::install::InstallPlan, String> {
    crate::caller::from_main(&webview)?;
    crate::install::plan()
}

/// リモートに kisui を入れる。画面がユーザーに聞いたあとにだけ呼ぶ（ここでは聞かない）。
/// `id` は askpass の質問の宛先（接続の id と同じ形）。
#[tauri::command]
pub async fn install_remote(
    webview: tauri::Webview,
    state: State<'_, AppState>,
    id: String,
    target: String,
) -> Result<crate::install::InstallResult, String> {
    crate::caller::from_main(&webview)?;
    if id.is_empty() || id.len() > 64 {
        return Err("invalid connection id".into());
    }
    let ask = Arc::clone(&state.askpass);
    tauri::async_runtime::spawn_blocking(move || crate::install::install(&target, &ask, &id))
        .await
        .map_err(|e| e.to_string())?
}

/// 入れている最中の取り消し（「切る」）。待っている ssh の質問を消し、あとで来る質問（ssh のパスワードの聞き直し）も断り、
/// 転送中の ssh を殺す。入れる処理は `cancelled` で終わる（取得中の curl は終わるのを待つ）。
#[tauri::command]
pub fn install_cancel(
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
pub fn askpass_reply(
    webview: tauri::Webview,
    state: State<AppState>,
    request_id: u64,
    value: Option<String>,
) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    state.askpass.reply(request_id, value);
    Ok(())
}
