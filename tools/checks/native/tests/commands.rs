//! 画面が呼べる命令（`#[tauri::command]`）の見張り。命令は、native 側の crate（kisui 自身と App ごと）に分かれているので、全部のソースを読む。

use std::collections::BTreeMap;
use std::path::{Path, PathBuf};

/// 命令を持つ crate のソースのフォルダ（リポジトリの根からの相対）。crate を足したら、ここにも足す。
const SOURCES: &[&str] = &[
    "app/desktop/src-tauri/src",
    "app/desktop/native/src",
    "pane-apps/browser/native/src",
    "pane-apps/db-client/native/src",
];

/// リポジトリの根
fn root() -> PathBuf {
    Path::new(env!("CARGO_MANIFEST_DIR")).join("../../..")
}

/// ソースの中の命令（`#[tauri::command]` の付いた fn）の名前と、その本文。
fn commands() -> BTreeMap<String, String> {
    let root = root();
    let mut out = BTreeMap::new();
    for path in SOURCES
        .iter()
        .flat_map(|dir| std::fs::read_dir(root.join(dir)).unwrap())
        .map(|e| e.unwrap().path())
    {
        if path.extension().is_none_or(|x| x != "rs") {
            continue;
        }
        let src = std::fs::read_to_string(&path).unwrap();
        // 属性を文字列として書いているこのファイルの中の説明に当たらないよう、行の頭の属性だけを見る
        let mut rest = src.as_str();
        while let Some(at) = rest.find("\n#[tauri::command") {
            rest = &rest[at + 1..];
            let f = rest.find("fn ").expect("a fn after #[tauri::command]");
            let name: String = rest[f + 3..]
                .chars()
                .take_while(|c| c.is_alphanumeric() || *c == '_')
                .collect();
            // 本文は、行の頭の `}` まで（rustfmt が、fn の終わりをそこに置く）
            let end = rest.find("\n}\n").expect("the end of the fn");
            out.insert(name, rest[..end].to_string());
            rest = &rest[end..];
        }
    }
    out
}

/// どの命令も、呼んだ webview を確かめる。Detached Window の画面から呼べるのは、下の表の命令だけ。
/// 命令を足したら、既定は `from_main`。Detached Window で要るものだけを、この表と一緒に `from_app_screen` にする。
#[test]
fn every_command_checks_its_caller() {
    // Detached Window の画面からも呼べる命令
    const APP_SCREEN: &[&str] = &[
        "ui_language",
        "pane_gap",
        // エディタは Detached Window にも置ける
        "edit_keys_to_screen",
        // Window の地の面と画像
        "window_plates",
        "window_image",
    ];
    // 履歴の Window の画面からも呼べる命令（どの Window も、自分の地が透けるかを知る）
    const GROUND: &[&str] = &["window_ground"];
    // Detached Window の画面だけが呼べる命令（その Window が今持っているタブについてのもの。Browser tab のページ #608 と、
    // Terminal tab の中継の頼み #609）
    const DETACHED: &[&str] = &[
        "detached_browser_bounds",
        "detached_browser_focus",
        // 1 つの Pane だけを出している間・Dialog の間に、ページを隠す（#753）
        "detached_browser_hide",
        // 案内をページの上に重ねる・やめる（#614）
        "detached_browser_layer",
        // 自分の Window にあるページの問い（alert・confirm・prompt）に答える
        "detached_browser_dialog_answer",
        "detached_term_send",
        // Database tab の操作を Main Window の画面に渡してもらう頼み（#611）
        "detached_db_send",
        // Tab の並びへの操作（Pane border・入れ替え・ページの Pane を閉じる）を Main Window の画面に渡してもらう頼み（#753）
        "detached_tab_send",
        // タブを Main Window へ戻す・Main Window でワークスペースやタブを切り替えてもらう頼み（#614）
        "detached_request",
        // 開き直した Window の画面が、キーを受けられるようになった知らせ（#616）
        "detached_window_ready",
    ];
    // クリップボードの履歴の Window の画面だけが呼べる命令
    const POPUP: &[&str] = &["clipboard_popup_copy", "clipboard_popup_dismiss"];

    let commands = commands();
    // 見つけ方が壊れていないこと
    assert!(commands.len() >= 60, "{}", commands.len());
    for (name, body) in &commands {
        let checks: Vec<&str> = [
            "from_main(&webview)",
            "from_app_screen(&webview)",
            "from_ground_screen(&webview)",
            "from_detached(&webview)",
            "from_popup(&webview)",
        ]
        .into_iter()
        .filter(|c| body.contains(c))
        .collect();
        let want = if APP_SCREEN.contains(&name.as_str()) {
            "from_app_screen(&webview)"
        } else if GROUND.contains(&name.as_str()) {
            "from_ground_screen(&webview)"
        } else if DETACHED.contains(&name.as_str()) {
            "from_detached(&webview)"
        } else if POPUP.contains(&name.as_str()) {
            "from_popup(&webview)"
        } else {
            "from_main(&webview)"
        };
        assert_eq!(checks, [want], "the caller check of the command {name}");
    }
    for name in [APP_SCREEN, GROUND, DETACHED, POPUP].into_iter().flatten() {
        assert!(commands.contains_key(*name), "no command {name}");
    }
    // Main Window だけと決めた命令（#606）が、表から外れていないこと
    for name in [
        "connect",
        "send",
        "disconnect",
        "detached_window_open",
        "detached_window_close",
        "detached_window_focus",
        // タブを Detached Window へ移す・Main Window へ戻す（#608）
        "browser_detach",
        "browser_attach",
        // ページだけ壊す（Detached Window のタブのページを、その Window の中に作り直すため。#614）
        "browser_discard",
        // Terminal tab を移す・戻す、Detached Window の画面に出力を渡す（#609）
        "term_detach",
        "term_attach",
        "detached_term_deliver",
        // Database tab を移す・戻す、Detached Window の画面に状態を渡す、Main Window を前に出す（#611）
        "db_detach",
        "db_attach",
        "detached_db_deliver",
        "main_window_focus",
        // Detached Window の画面に、Tab の並びを渡す（#753）
        "detached_tab_deliver",
        // 前の起動で Detached Window にあったタブを聞く・捨てる（#616）
        "detached_saved",
        "detached_saved_drop",
        "browser_bookmarks_load",
        "browser_bookmarks_save",
        "clipboard_history_list",
        "update_check",
        "update_install",
    ] {
        assert!(
            commands[name].contains("from_main(&webview)"),
            "the command {name} must be for the Main Window only"
        );
    }
}

/// `generate_handler!` に並べた命令が、ソースの中の命令と同じ（確かめていない命令を並べていない）。
#[test]
fn the_handler_lists_the_checked_commands() {
    let main = std::fs::read_to_string(root().join("app/desktop/src-tauri/src/main.rs")).unwrap();
    let at = main.find("generate_handler![").unwrap();
    let list = &main[at + "generate_handler![".len()..];
    let list = &list[..list.find(']').unwrap()];
    let mut listed: Vec<&str> = list
        .split(',')
        .map(|s| s.trim().rsplit("::").next().unwrap())
        .filter(|s| !s.is_empty())
        .collect();
    listed.sort_unstable();
    let commands = commands();
    let found: Vec<&str> = commands.keys().map(String::as_str).collect();
    assert_eq!(listed, found);
}

// Tauri の API を外の URL に渡さない：どの capability にも `remote`（外の URL に権限を渡す指定）を書かない。
#[test]
fn no_capability_for_remote_pages() {
    let dir = root().join("app/desktop/src-tauri/capabilities");
    for e in std::fs::read_dir(dir).unwrap() {
        let s = std::fs::read_to_string(e.unwrap().path()).unwrap();
        let v: serde_json::Value = serde_json::from_str(&s).unwrap();
        assert!(
            v.get("remote").is_none(),
            "a capability must not have remote"
        );
        // 権限を持つのは、Main Window の画面（webview の main）と、Detached Window の画面（detached_window.rs）と、
        // kisui-terminal の外から開く履歴の Window（clipboard_popup.rs）だけ。
        // Main Window と Detached Window は Window（windows）で指さない。Window で指すと、同じ Window に重ねる内蔵ブラウザのタブ
        // （子の webview。browser.rs）にも当たる。
        // ワイルドカードは、Detached Window のラベル（native 側が作る `detached-<番号>`）に当てる 1 つだけ
        let none = serde_json::json!([]);
        let windows = v.get("windows").unwrap_or(&none);
        let webviews = v.get("webviews").unwrap_or(&none);
        let detached = format!("{}*", kisui_native::detached_window::LABEL_PREFIX);
        assert!(
            (*windows == none
                && (*webviews == serde_json::json!([kisui_native::caller::MAIN])
                    || *webviews == serde_json::json!([detached])))
                || (*windows == serde_json::json!([kisui_native::clipboard_popup::LABEL])
                    && *webviews == none),
            "unexpected windows or webviews in a capability: {windows} {webviews}"
        );
        // どの指し方も、内蔵ブラウザのタブのページ（子の webview。ラベルは `browser-…`）には当たらない。
        // Detached Window に置いたタブでも、Window のラベルは windows で指していないので当たらない
        let tab = "browser-t1";
        for p in windows
            .as_array()
            .unwrap()
            .iter()
            .chain(webviews.as_array().unwrap())
        {
            let p = p.as_str().unwrap();
            assert!(!matches_label(p, tab), "{p} matches a browser tab");
            // 当たるのは、決めたラベルだけ
            for (label, want) in [
                (kisui_native::caller::MAIN, p == kisui_native::caller::MAIN),
                ("detached-1", p == detached),
                ("detached-27", p == detached),
                (
                    kisui_native::clipboard_popup::LABEL,
                    p == kisui_native::clipboard_popup::LABEL,
                ),
            ] {
                assert_eq!(matches_label(p, label), want, "{p} {label}");
            }
        }
    }
}

/// capability の `windows`・`webviews` の 1 つ `pattern` が、ラベルに当たるか。この試験が許す形（そのままの名前か、
/// 終わりに `*` が 1 つ）だけを読む。ほかのワイルドカードの字があれば、当たるとみなして落とす。
fn matches_label(pattern: &str, label: &str) -> bool {
    match pattern.strip_suffix('*') {
        Some(prefix) => {
            assert!(
                !prefix.is_empty() && !prefix.contains(['*', '?', '[', ']']),
                "unexpected wildcard in a capability: {pattern}"
            );
            label.starts_with(prefix)
        }
        None => {
            assert!(
                !pattern.contains(['*', '?', '[', ']']),
                "unexpected wildcard in a capability: {pattern}"
            );
            pattern == label
        }
    }
}
