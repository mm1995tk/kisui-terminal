//! 内蔵ブラウザの App の、Tauri の native 側の部分：タブのページ・ダウンロード・ブックマーク・パスキーのログインなど。
//! 使うのは kisui の native 側（`app/desktop/native/`）だけで、ほかの App は使わない。命令を画面に出すのは、起動の入口（`app/desktop/src-tauri/`）。

pub mod bookmarks;
pub mod browser;
mod browser_capture;
pub mod browser_dialog;
mod browser_drag;
mod browser_load;
mod browser_progress;
mod browser_swipe;
mod browser_user_agent;
mod cookie_check;
pub mod download;
mod favicon;
pub mod machine_host;
#[cfg(target_os = "macos")]
mod page_keys;
pub mod passkey;
