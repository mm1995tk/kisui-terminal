//! 殻の crate の依存の向き：App の殻（`apps/<名前>/shell/`）が使ってよい殻の crate は、kisui の殻（`kisui-shell`）だけ。
//! kisui の殻は、App の殻を使わない（docs/design/frontend-structure.md の「App の置き場」）。

use std::path::{Path, PathBuf};

fn root() -> PathBuf {
    Path::new(env!("CARGO_MANIFEST_DIR")).join("../../..")
}

/// crate のフォルダ `dir` の Cargo.toml に書いた、このリポジトリの crate への依存。
fn own_deps(dir: &Path) -> Vec<String> {
    let text = std::fs::read_to_string(dir.join("Cargo.toml")).unwrap();
    text.lines()
        .filter_map(|l| l.split_once('='))
        .map(|(name, _)| name.trim().to_string())
        .filter(|name| name.starts_with("kisui-"))
        .collect()
}

#[test]
fn the_shell_of_kisui_knows_no_app() {
    assert!(own_deps(&root().join("ui/gui/shell")).is_empty());
}

#[test]
fn an_app_uses_only_the_shell_of_kisui() {
    let mut found = 0;
    for app in std::fs::read_dir(root().join("apps")).unwrap() {
        let dir = app.unwrap().path().join("shell");
        if dir.join("Cargo.toml").is_file() {
            assert_eq!(own_deps(&dir), ["kisui-shell"], "{}", dir.display());
            found += 1;
        }
    }
    assert!(found > 0, "no shell of an app");
}
