//! macOS の .app に付ける entitlement と Info.plist の鍵が tauri.conf.json から外れないようにする。
//! 要る理由は Entitlements.plist と Info.plist のコメントにある。

use std::path::Path;

fn read(name: &str) -> String {
    std::fs::read_to_string(Path::new(env!("CARGO_MANIFEST_DIR")).join(name)).unwrap()
}

fn entitlements() -> (String, String) {
    let conf: serde_json::Value = serde_json::from_str(&read("tauri.conf.json")).unwrap();
    let path = conf["bundle"]["macOS"]["entitlements"]
        .as_str()
        .expect("bundle.macOS.entitlements が tauri.conf.json に無い")
        .to_owned();
    let plist = read(&path);
    (path, plist)
}

/// `plist` の `key` の次の値（前後の空白を除く）
fn value_after<'a>(plist: &'a str, path: &str, key: &str) -> &'a str {
    plist
        .split_once(&format!("<key>{key}</key>"))
        .unwrap_or_else(|| panic!("{path} に {key} が無い"))
        .1
        .trim_start()
}

fn assert_entitlement(key: &str) {
    let (path, plist) = entitlements();
    assert!(
        value_after(&plist, &path, key).starts_with("<true/>"),
        "{path} の {key} が true でない"
    );
}

#[test]
fn macos_bundle_allows_unsigned_executable_memory() {
    assert_entitlement("com.apple.security.cs.allow-unsigned-executable-memory");
}

#[test]
fn macos_bundle_allows_microphone() {
    assert_entitlement("com.apple.security.device.audio-input");
    // entitlement だけでは足りず、許可を聞く文が無いと macOS は聞かずに断る
    let plist = read("Info.plist");
    let v = value_after(&plist, "Info.plist", "NSMicrophoneUsageDescription");
    assert!(
        v.starts_with("<string>") && !v.starts_with("<string></string>"),
        "Info.plist の NSMicrophoneUsageDescription が空でない文字列でない"
    );
}
