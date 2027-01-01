//! Detached Window に出している Tab の並び（どの中身が、どの場所にあるか）の中継（#753）。設計は docs/design/detached-window.md の
//! 「種類の違う Pane を並べた Tab を移す」。
//!
//! 並びの持ち主は Main Window の画面のまま。Detached Window の画面は、Main Window の画面が渡す並びのとおりに Pane を置き、そこでした
//! 操作（Pane border を動かす・入れ替える・ページの Pane を閉じる）を、ここを通して Main Window の画面に渡す。
//!
//! ```text
//! Detached Window の画面 ──detached_tab_send──▶ ここ（確かめる）──tab-from-detached──▶ Main Window の画面
//! Detached Window の画面 ◀──detached-window-tab── ここ（宛先を確かめる）◀──detached_tab_deliver── Main Window の画面
//! ```
//!
//! ここが確かめること：
//! - `detached_tab_send` を呼んだのが Detached Window の画面で、渡すのが決まった形の操作（`OPS`）だけであること。どのタブの並びかは、
//!   native 側が付ける Window のラベルから、Main Window の画面が決める。並びの中身（木に、その Window の Pane だけが並んでいるか）も、
//!   Main Window の画面が、自分の持つ並びと比べて確かめる。
//! - `detached_tab_deliver`（Main Window の画面だけ）は、宛先が、native 側の作った Detached Window であること。その Window の画面にだけ渡す。

use serde::Serialize;
use serde_json::Value;
use tauri::{AppHandle, Emitter, Webview};

use crate::caller::{from_detached, from_main, MAIN};
use crate::detached_window::is_detached;

/// Detached Window の画面でした操作を、Main Window の画面に渡すイベント（`FromDetached`）。
const EVENT_FROM_DETACHED: &str = "tab-from-detached";
/// Main Window の画面が渡した並びを、Detached Window の画面に渡すイベント。その Window の画面にだけ送る。
const EVENT_TO_DETACHED: &str = "detached-window-tab";

/// 操作の項目の形。
#[derive(Clone, Copy)]
enum Ty {
    /// 文字
    Str,
    /// 0 以上の整数
    Count,
    /// オブジェクト（中身は Main Window の画面が確かめる）
    Object,
}

/// Detached Window の画面から渡せるもの（`kind`）と、それぞれの項目（どれも省けない）。ここに無いもの・項目は断る。
/// `client` は、その画面（読み込み 1 回分）を見分ける文字。
/// - `hello`：画面が動き出した。並びを送ってほしい。
/// - `tree`：並び `id` の木を `tree` にする（`seq` は、その画面が変えた順）。
/// - `close`：ページ（ブラウザ・DB）の Pane `pane` を閉じる。
/// - `active`：キーを向けている中身が `pane` に替わった。
const OPS: &[(&str, &[(&str, Ty)])] = &[
    ("hello", &[("client", Ty::Str)]),
    (
        "tree",
        &[
            ("client", Ty::Str),
            ("seq", Ty::Count),
            ("id", Ty::Str),
            ("tree", Ty::Object),
        ],
    ),
    ("close", &[("client", Ty::Str), ("pane", Ty::Str)]),
    ("active", &[("client", Ty::Str), ("pane", Ty::Str)]),
];

fn type_ok(v: &Value, ty: Ty) -> bool {
    match ty {
        Ty::Str => v.is_string(),
        Ty::Count => v.is_u64(),
        Ty::Object => v.is_object(),
    }
}

/// Detached Window の画面からのもの `msg` を、Main Window の画面に渡してよいか（`OPS` の形か）。
fn check_from_detached(msg: &Value) -> Result<(), String> {
    let Value::Object(m) = msg else {
        return Err("invalid message".into());
    };
    let kind = m.get("kind").and_then(Value::as_str).ok_or("no kind")?;
    let fields = OPS
        .iter()
        .find(|(k, _)| *k == kind)
        .map(|(_, f)| *f)
        .ok_or_else(|| format!("not allowed: {kind}"))?;
    if let Some(k) = m
        .keys()
        .find(|k| *k != "kind" && !fields.iter().any(|(f, _)| f == k))
    {
        return Err(format!("not allowed: {kind} with {k}"));
    }
    for (f, ty) in fields {
        if !m.get(*f).is_some_and(|v| type_ok(v, *ty)) {
            return Err(format!("{kind}: invalid {f}"));
        }
    }
    Ok(())
}

/// Main Window の画面への知らせ：Detached Window `label` の画面でした操作。`label` は native 側が付ける（画面の言い分ではない）。
#[derive(Clone, Serialize)]
struct FromDetached {
    label: String,
    message: Value,
}

/// Detached Window の画面が、自分の Window に出している Tab の並びについての操作を、Main Window の画面に渡してもらう。
#[tauri::command]
pub fn detached_tab_send(webview: Webview, app: AppHandle, message: Value) -> Result<(), String> {
    let label = from_detached(&webview)?;
    check_from_detached(&message)?;
    app.emit_to(MAIN, EVENT_FROM_DETACHED, FromDetached { label, message })
        .map_err(|e| e.to_string())
}

/// Main Window の画面が、Detached Window `label` の画面に、そこに出している Tab の並びを渡す。
#[tauri::command]
pub fn detached_tab_deliver(
    webview: Webview,
    app: AppHandle,
    label: String,
    state: Value,
) -> Result<(), String> {
    from_main(&webview)?;
    if !is_detached(&app, &label) {
        return Err(format!("no detached window: {label:?}"));
    }
    app.emit_to(label.as_str(), EVENT_TO_DETACHED, state)
        .map_err(|e| e.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn the_operations_on_the_panes_pass() {
        for msg in [
            json!({ "kind": "hello", "client": "c1" }),
            json!({ "kind": "tree", "client": "c1", "seq": 1, "id": "m1", "tree": { "pane": "a" } }),
            json!({ "kind": "close", "client": "c1", "pane": "a" }),
            json!({ "kind": "active", "client": "c1", "pane": "a" }),
        ] {
            assert_eq!(check_from_detached(&msg), Ok(()), "{msg}");
        }
    }

    /// 決まった形の操作だけを通す。ほかの Window やタブを指す項目は書けない。
    #[test]
    fn anything_else_is_refused() {
        for msg in [
            json!("hello"),
            json!({ "client": "c1" }),
            json!({ "kind": "hello" }),
            json!({ "kind": "attach", "client": "c1" }),
            json!({ "kind": "hello", "client": "c1", "label": "detached-2" }),
            json!({ "kind": "tree", "client": "c1", "seq": -1, "id": "m1", "tree": { "pane": "a" } }),
            json!({ "kind": "tree", "client": "c1", "seq": 1, "id": "m1", "tree": "a" }),
            json!({ "kind": "tree", "client": "c1", "seq": 1, "tree": { "pane": "a" } }),
            json!({ "kind": "close", "client": "c1", "pane": 1 }),
            json!({ "kind": "close", "client": "c1", "pane": "a", "tab": "b" }),
        ] {
            assert!(check_from_detached(&msg).is_err(), "{msg}");
        }
    }
}
