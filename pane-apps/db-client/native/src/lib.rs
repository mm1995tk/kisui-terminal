//! DB の App の、Tauri の native 側の部分：接続の設定・Detached Window に置いたタブの中継・結果の書き出し。
//! 使うのは kisui の native 側（`app/desktop/native/`）だけで、ほかの App は使わない。命令を画面に出すのは、起動の入口（`app/desktop/src-tauri/`）。

pub mod config_db;
pub mod detached_db;
pub mod export;
