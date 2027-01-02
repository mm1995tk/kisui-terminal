//! kisui-terminal の native 側のうち、kisui 自身の部分：Window・設定・接続・クリップボード・通知・更新など。
//!
//! App（`pane-apps/<名前>/`）のことは知らない。App の native 側の部分は `pane-apps/<名前>/…/native/` の crate にあり、この crate を使う。
//! 両方をつないで動かすのは、起動の入口（`app/desktop/src-tauri/`）だけ。

pub mod askpass;
pub mod caller;
pub mod clipboard_history;
pub mod clipboard_popup;
#[cfg(target_os = "macos")]
pub mod closed_window;
pub mod commands;
pub mod config;
pub mod config_list;
pub mod config_settings;
pub mod config_terminal;
pub mod connection;
#[cfg(target_os = "macos")]
pub mod context_menu_key;
pub mod context_rule;
pub mod context_rule_table;
#[cfg(target_os = "macos")]
pub mod ctrl_option_keys;
pub mod detached_place;
pub mod detached_tab;
pub mod detached_term;
pub mod detached_window;
pub mod edit_keys;
#[cfg(target_os = "macos")]
pub mod first_responder;
pub mod install;
#[cfg(target_os = "macos")]
pub mod key_repeat;
pub mod locate;
pub mod mascot;
pub mod media_permission;
pub mod menu;
pub mod notify;
pub mod open_url;
pub mod page_frame;
#[cfg(target_os = "linux")]
pub mod page_stage;
pub mod private_file;
pub mod public_suffix;
pub mod relay;
pub mod ssh_config;
pub mod transfer;
pub mod update;
pub mod version;
pub mod webview;
pub mod window_ground;
pub mod workspace_context;
