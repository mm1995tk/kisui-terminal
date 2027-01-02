//! Detached Window に置いた Database tab の中継（#611）。設計は docs/design/detached-window.md の「Database tab を移す」。
//!
//! `kisui serve` への接続も、Database tab の状態（書きかけの SQL・結果のタブ・実行中の印）も、Main Window の画面が持ったまま。
//! Detached Window の画面は、Main Window の画面が渡す状態を描くだけで、そこでした操作（SQL を書く・実行する・取り消す・
//! 結果のタブやページを切り替える）は、ここを通して Main Window の画面に渡し、Main Window の画面が行う
//! （Main Window で、その画面の部品を操作したのと同じ）。
//!
//! ```text
//! Detached Window の画面 ──detached_db_send──▶ ここ（確かめ、タブの id を付ける）──db-from-detached──▶ Main Window の画面 ──▶ kisui serve
//! Detached Window の画面 ◀──detached-window-db── ここ（宛先とタブを確かめる）◀──detached_db_deliver── Main Window の画面
//! ```
//!
//! ここが確かめること：
//! - `detached_db_send` を呼んだのが Detached Window の画面で、その Window が、画面の指す Database tab を今持っていること
//!   （ほかのタブ・ほかの Window のタブは指せない。1 つの Window が、並べた Database tab を 2 つ以上持つことがある。#753）。
//! - 渡せる操作は、Database tab の画面でできることだけ（`OPS`）。`kisui serve` への要求そのもの（`db.query` など）は渡せない。
//!   どの接続に何を送るかは、Main Window の画面が、そのタブの記録から決める。
//! - `detached_db_deliver`（Main Window の画面だけ）は、宛先の Window が、そのタブを今持っているときだけ、その Window の
//!   画面にだけ渡す（`emit_to`）。全部の webview に送る `emit` は使わない。
//!
//! タブの id は Main Window の画面が決めた文字で、ここは中身を見ない。

use serde::Serialize;
use serde_json::Value;
use tauri::{AppHandle, Emitter, Manager, Runtime, Webview};

use kisui_native::caller::{from_detached, from_main, MAIN};
use kisui_native::detached_window::{DetachedWindows, Held};

/// Database tab を持つ Window が替わったことを、Main Window の画面に知らせるイベント（`DetachedEvent`）。
const EVENT_DETACHED: &str = "db-detached";
/// Detached Window の画面でした操作を、Main Window の画面に渡すイベント（`FromDetached`）。
const EVENT_FROM_DETACHED: &str = "db-from-detached";
/// Main Window の画面が渡したもの（タブの状態）を、Detached Window の画面に渡すイベント。その Window の画面にだけ送る。
/// 名前は、Detached Window の画面が受ける知らせの決まりどおり `detached-window-` で始める。
const EVENT_TO_DETACHED: &str = "detached-window-db";
/// Database tab を持たせたことを、その Detached Window の画面に知らせるイベント（中身は無い）。画面は、これでタブの状態を
/// 頼み直す（画面が、タブを持たせる前に動き出していたときのため）。その Window の画面にだけ送る。
const EVENT_HELD: &str = "detached-window-db-held";
/// Database tab を持つ Detached Window を、利用者が閉じようとしたことを、Main Window の画面に知らせるイベント（`DetachedEvent`）。
/// Window はまだ閉じていない。Main Window の画面が、タブを閉じてから Window を閉じる。
const EVENT_CLOSE: &str = "db-detached-close";

/// 操作の項目の形。
#[derive(Clone, Copy)]
enum Ty {
    /// 文字
    Str,
    /// 0 以上の整数
    Count,
    /// 1 か -1
    Step,
    /// 並び（中身は見ない）
    List,
    /// 決まった文字のどれか
    OneOf(&'static [&'static str]),
}

/// Detached Window の画面から渡せるもの（`kind`）と、それぞれの項目（どれも省けない）。ここに無いもの・項目は断る。
/// どれも、Database tab の画面（DbTabView）でできる操作で、`client` は、その画面（読み込み 1 回分）を見分ける文字。
/// - `hello`：画面が動き出した。タブの状態を送ってほしい。
/// - `sql`：入力欄の SQL が変わった（`seq` は、その画面が書いた順。Main Window の画面は、状態に、受けた最後の `seq` を付けて返す）。
/// - `run`：入力欄の字 `text` のうち、`from`〜`to`（選んだ範囲。選んでいなければカーソルの位置）を実行する。結果は `into` の先。
/// - `page`・`sort`・`cancel`・`result`・`stepResult`・`closeResult`・`keepResult`・`view`：結果の場所の操作。
/// - `fieldOpen`・`fieldClose`・`fieldSend`：SQL の入力欄のエディタを始める・終える・エディタに送る（`field` は、画面が付けた
///   名前）。何を動かすかは Main Window の画面が決め、エディタは字だけを編集する（ファイルを読み書きしない）。
const OPS: &[(&str, &[(&str, Ty)])] = &[
    ("hello", &[("client", Ty::Str)]),
    (
        "sql",
        &[("client", Ty::Str), ("seq", Ty::Count), ("sql", Ty::Str)],
    ),
    (
        "run",
        &[
            ("client", Ty::Str),
            ("text", Ty::Str),
            ("from", Ty::Count),
            ("to", Ty::Count),
            ("into", Ty::OneOf(&["active", "new"])),
        ],
    ),
    (
        "page",
        &[("client", Ty::Str), ("step", Ty::OneOf(&["next", "prev"]))],
    ),
    ("sort", &[("client", Ty::Str), ("column", Ty::Count)]),
    ("cancel", &[("client", Ty::Str)]),
    ("result", &[("client", Ty::Str), ("tab", Ty::Str)]),
    ("stepResult", &[("client", Ty::Str), ("step", Ty::Step)]),
    ("closeResult", &[("client", Ty::Str), ("tab", Ty::Str)]),
    ("keepResult", &[("client", Ty::Str), ("tab", Ty::Str)]),
    (
        "view",
        &[
            ("client", Ty::Str),
            ("view", Ty::OneOf(&["data", "structure"])),
        ],
    ),
    ("fieldOpen", &[("client", Ty::Str), ("field", Ty::Str)]),
    ("fieldClose", &[("client", Ty::Str), ("field", Ty::Str)]),
    (
        "fieldSend",
        &[
            ("client", Ty::Str),
            ("field", Ty::Str),
            ("messages", Ty::List),
        ],
    ),
];

/// Main Window の画面から、Detached Window の画面に渡せるもの（`kind`）。どれも、宛先の画面の `client` を付ける。
/// - `sql`：入力欄の SQL（と、受けた最後の `seq`）。
/// - `head`：見出し（接続の名前・マシンの名前・強めている権限）。
/// - `run`：結果のタブと実行中の印・テーブルの構造。
/// - `field`：SQL の入力欄のエディタから届いたもの。
const TO_DETACHED: &[&str] = &["sql", "head", "run", "field"];

fn type_ok(v: &Value, ty: Ty) -> bool {
    match ty {
        Ty::Str => v.is_string(),
        Ty::Count => v.is_u64(),
        Ty::List => v.is_array(),
        Ty::Step => matches!(v.as_i64(), Some(1 | -1)),
        Ty::OneOf(xs) => v.as_str().is_some_and(|s| xs.contains(&s)),
    }
}

/// Detached Window の画面からのもの `msg` を、Main Window の画面に渡してよいか（`OPS` の形か）。
pub(crate) fn check_from_detached(msg: &Value) -> Result<(), String> {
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
        match m.get(*f) {
            Some(v) if type_ok(v, *ty) => {}
            _ => return Err(format!("{kind}: invalid {f}")),
        }
    }
    Ok(())
}

/// Main Window の画面が渡したもの `msg` を、Detached Window の画面に渡してよいか。
pub(crate) fn check_to_detached(msg: &Value) -> Result<(), String> {
    let kind = msg.get("kind").and_then(Value::as_str).ok_or("no kind")?;
    if !TO_DETACHED.contains(&kind) {
        return Err(format!("not allowed: {kind}"));
    }
    if !msg.get("client").is_some_and(Value::is_string) {
        return Err(format!("{kind}: no client"));
    }
    Ok(())
}

/// Main Window の画面への知らせ：Database tab `tab` を持つ Window が替わった。`label` は、持っている Detached Window
/// （Main Window に戻った・Detached Window が閉じたら `None`）。利用者が閉じようとしたとき（`db-detached-close`）も、この形。
#[derive(Clone, Serialize)]
struct DetachedEvent {
    tab: String,
    label: Option<String>,
}

/// Main Window の画面への知らせ：Detached Window `label` の画面でした、タブ `tab` についての操作。`label` は native 側が付け、`tab` は、
/// その Window が持っていると native 側が確かめたもの。
#[derive(Clone, Serialize)]
struct FromDetached {
    label: String,
    tab: String,
    messages: Vec<Value>,
}

/// Detached Window の画面に渡すもの：その Window にあるタブ `tab` についてのもの。
#[derive(Clone, Serialize)]
struct ToDetached {
    tab: String,
    messages: Vec<Value>,
}

/// 断ったもの。`index` は渡された並びの中の位置。
#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct Refused {
    index: usize,
    reason: String,
}

/// `messages` を、通すもの（順はそのまま）と、断ったものに分ける。
fn sort_from_detached(messages: Vec<Value>) -> (Vec<Value>, Vec<Refused>) {
    let mut pass = Vec::with_capacity(messages.len());
    let mut refused = Vec::new();
    for (index, msg) in messages.into_iter().enumerate() {
        match check_from_detached(&msg) {
            Ok(()) => pass.push(msg),
            Err(reason) => refused.push(Refused { index, reason }),
        }
    }
    (pass, refused)
}

fn windows(app: &AppHandle) -> Result<tauri::State<'_, DetachedWindows>, String> {
    app.try_state::<DetachedWindows>()
        .ok_or_else(|| "no detached windows".to_string())
}

fn tell_main(app: &AppHandle, tab: &str, label: Option<&str>) {
    let _ = app.emit_to(
        MAIN,
        EVENT_DETACHED,
        DetachedEvent {
            tab: tab.to_string(),
            label: label.map(str::to_string),
        },
    );
}

/// Database tab `tab` を、新しい Detached Window に持たせる（#611。`into` があれば、その Window に足す。並べた中身。`place_for`）。作った Window のラベルを返す。もう Detached Window にある
/// タブは断る。接続と、書きかけの SQL・結果は、Main Window の画面が持ったまま（ここから先、その Window の画面は、このタブに
/// ついてだけ操作を渡せる）。Main Window の画面には、タブが移ったことを `db-detached` で知らせる。
/// 利用者に見える操作はまだ無い（開発のときに、Main Window の DevTools から呼ぶ。docs/design/detached-window.md）。
/// メインスレッドの外で動かす（Window を作るのはメインスレッドで、そこで待つと止まる）。
#[tauri::command(async)]
pub fn db_detach(
    webview: Webview,
    app: AppHandle,
    tab: String,
    into: Option<String>,
) -> Result<String, String> {
    from_main(&webview)?;
    if tab.is_empty() {
        return Err("no database tab".into());
    }
    let windows = windows(&app)?;
    let held = Held::Database(tab.clone());
    // Window を作る前に確かめる（もう出しているタブのために、空の Window を作って閉じない）
    if windows.holder(&held).is_some() {
        return Err("the tab is already in a detached window".into());
    }
    let label = kisui_native::detached_window::place_for(&app, &held, into)?;
    // Main Window の画面に先に知らせる。持たせた（下の hold）あとは、Detached Window の画面の頼み（`hello`）が
    // `detached_db_send` を通る。それが、この知らせより先に Main Window の画面に届くと、Main Window の画面はまだその Window を
    // 知らず、`hello` を捨てる（その画面には、タブの状態が届かないままになる）
    tell_main(&app, &tab, Some(&label));
    if let Err(e) = windows.hold(&label, held.clone()) {
        kisui_native::detached_window::release_and_close(&app, &label, &held);
        // 先に送った知らせを取り消す（同時に移されて、ほかの Window が持ったなら、その Window）
        let holder = windows.holder(&held);
        tell_main(&app, &tab, holder.as_deref());
        // Main Window の画面は、その Window の記録を作り直して、画面の client を忘れている。その画面に、状態を頼み直させる
        if let Some(h) = holder {
            let _ = app.emit_to(h.as_str(), EVENT_HELD, ());
        }
        return Err(e);
    }
    // 画面が先に動き出していたら、タブの状態を頼み直させる（まだ動き出していなければ、届かなくてよい。動き出したときに頼む）
    let _ = app.emit_to(label.as_str(), EVENT_HELD, ());
    Ok(label)
}

/// Detached Window にある Database tab `tab` を、Main Window へ戻し、その Detached Window を閉じる（#611）。
/// タブは閉じない（書きかけの SQL と結果は、Main Window の画面が持ったまま）。Main Window の画面には `db-detached`
/// （`label` は null）で知らせる。
#[tauri::command(async)]
pub fn db_attach(webview: Webview, app: AppHandle, tab: String) -> Result<(), String> {
    from_main(&webview)?;
    let windows = windows(&app)?;
    let held = Held::Database(tab.clone());
    let label = windows
        .holder(&held)
        .ok_or("the tab is not in a detached window")?;
    // タブを手放させてから Window を閉じる（`on_destroyed` は、手放したタブについては何もしない）。
    // 手放したあとは、その Window の画面は操作を渡せない。並べたほかの中身が残っていれば、Window は閉じない
    kisui_native::detached_window::release_and_close(&app, &label, &held);
    tell_main(&app, &tab, None);
    Ok(())
}

/// Database tab を持っていた Detached Window が閉じた（detached_window.rs の `on_destroyed`。Main Window が閉じた、など）。
/// Main Window の画面に、タブがもう Detached Window に無いことを知らせる（タブは閉じない。Main Window に戻る）。
pub fn on_holder_destroyed(app: &AppHandle, tab: &str) {
    tell_main(app, tab, None);
}

/// 利用者が Window `label` を閉じようとした（main.rs の `WindowEvent::CloseRequested`。Window の閉じるボタンなど）。
/// Database tab を持つ Detached Window なら、ここでは閉じずに true を返し（呼んだ側が閉じるのを止める）、Main Window の画面に
/// タブを閉じるよう頼む：Detached Window を閉じると、そのタブも閉じる（#611）。タブを閉じたら、Main Window の画面が
/// この Window を閉じる（`detached_window_close`）。DB のタブを閉じるときに聞くことは無いので、Main Window は前に出さない。
/// Main Window の画面に知らせを送れなかったときは false（Window は閉じ、タブは Main Window に戻る）。
pub fn on_close_requested<R: Runtime>(app: &AppHandle<R>, label: &str) -> bool {
    let held = app
        .try_state::<DetachedWindows>()
        .and_then(|s| s.held(label).into_iter().next());
    let Some(Held::Database(tab)) = held else {
        return false;
    };
    app.emit_to(
        MAIN,
        EVENT_CLOSE,
        DetachedEvent {
            tab,
            label: Some(label.to_string()),
        },
    )
    .is_ok()
}

/// Detached Window の画面が、自分の Window にある Database tab についての操作を、Main Window の画面に渡してもらう。
/// 相手のタブ `tab` は、呼んだ Window が今持っているものでなければ断る。決まった形の操作だけを、順を変えずに Main Window の画面に渡し、
/// 断ったものを返す。
#[tauri::command]
pub fn detached_db_send(
    webview: Webview,
    app: AppHandle,
    tab: String,
    messages: Vec<Value>,
) -> Result<Vec<Refused>, String> {
    let label = from_detached(&webview)?;
    if !windows(&app)?.holds(&label, &Held::Database(tab.clone())) {
        return Err("no such database tab in this window".into());
    }
    let (pass, refused) = sort_from_detached(messages);
    if !pass.is_empty() {
        app.emit_to(
            MAIN,
            EVENT_FROM_DETACHED,
            FromDetached {
                label,
                tab,
                messages: pass,
            },
        )
        .map_err(|e| e.to_string())?;
    }
    Ok(refused)
}

/// Main Window の画面が、Detached Window `label` の画面に、そこにある Database tab `tab` の状態を渡す。
/// その Window が、そのタブを今持っていなければ断る（行き違いで、もう戻ったタブ・別の Window のタブの状態を渡さない）。
/// 決まった種類のものだけを、順を変えずに、その Window の画面にだけ渡す。
#[tauri::command]
pub fn detached_db_deliver(
    webview: Webview,
    app: AppHandle,
    label: String,
    tab: String,
    messages: Vec<Value>,
) -> Result<(), String> {
    from_main(&webview)?;
    if !windows(&app)?.holds(&label, &Held::Database(tab.clone())) {
        return Err(format!(
            "the detached window {label:?} does not have the tab"
        ));
    }
    let pass: Vec<Value> = messages
        .into_iter()
        .filter(|m| check_to_detached(m).is_ok())
        .collect();
    if pass.is_empty() {
        return Ok(());
    }
    let to = ToDetached {
        tab,
        messages: pass,
    };
    app.emit_to(label.as_str(), EVENT_TO_DETACHED, to)
        .map_err(|e| e.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn the_operations_of_the_tab_pass() {
        for msg in [
            json!({ "kind": "hello", "client": "c1" }),
            json!({ "kind": "sql", "client": "c1", "seq": 3, "sql": "select 1" }),
            json!({ "kind": "run", "client": "c1", "text": "select 1", "from": 0, "to": 8, "into": "active" }),
            json!({ "kind": "run", "client": "c1", "text": "", "from": 0, "to": 0, "into": "new" }),
            json!({ "kind": "page", "client": "c1", "step": "next" }),
            json!({ "kind": "page", "client": "c1", "step": "prev" }),
            json!({ "kind": "sort", "client": "c1", "column": 2 }),
            json!({ "kind": "cancel", "client": "c1" }),
            json!({ "kind": "result", "client": "c1", "tab": "r1" }),
            json!({ "kind": "stepResult", "client": "c1", "step": 1 }),
            json!({ "kind": "stepResult", "client": "c1", "step": -1 }),
            json!({ "kind": "closeResult", "client": "c1", "tab": "r1" }),
            json!({ "kind": "keepResult", "client": "c1", "tab": "r1" }),
            json!({ "kind": "view", "client": "c1", "view": "structure" }),
            json!({ "kind": "fieldOpen", "client": "c1", "field": "1" }),
            json!({ "kind": "fieldSend", "client": "c1", "field": "1", "messages": [{ "t": "attach" }] }),
            json!({ "kind": "fieldClose", "client": "c1", "field": "1" }),
        ] {
            assert_eq!(check_from_detached(&msg), Ok(()), "{msg}");
        }
    }

    /// 渡せるのは、Database tab の画面でできる操作だけ。`kisui serve` への要求そのものや、ほかのタブ・接続を指す項目は断る。
    #[test]
    fn requests_and_other_tabs_are_refused() {
        for msg in [
            // kisui serve への要求そのもの
            json!({ "kind": "request", "id": 1, "method": "db.query", "params": { "connection": "x", "sql": "drop table t" } }),
            json!({ "kind": "db.query", "client": "c1" }),
            // ほかのタブ・接続・マシンを指す項目
            json!({ "kind": "run", "client": "c1", "text": "select 1", "from": 0, "to": 8, "into": "active", "tab": "other" }),
            json!({ "kind": "sql", "client": "c1", "seq": 1, "sql": "x", "id": "other" }),
            json!({ "kind": "run", "client": "c1", "text": "select 1", "from": 0, "to": 8, "into": "active", "connection": "prod" }),
            json!({ "kind": "cancel", "client": "c1", "queryId": "q1" }),
            json!({ "kind": "run", "client": "c1", "text": "select 1", "from": 0, "to": 8, "into": "active", "target": "m2" }),
            // 木から選んだテーブルの仮のタブ（preview）は、Main Window の木からだけ
            json!({ "kind": "run", "client": "c1", "text": "select 1", "from": 0, "to": 8, "into": "preview" }),
            // 形の違うもの・省いたもの
            json!({ "kind": "run", "client": "c1", "text": "select 1", "from": -1, "to": 8, "into": "active" }),
            json!({ "kind": "run", "client": "c1", "text": "select 1", "to": 8, "into": "active" }),
            json!({ "kind": "sql", "client": "c1", "seq": 1, "sql": 1 }),
            json!({ "kind": "sql", "seq": 1, "sql": "x" }),
            json!({ "kind": "stepResult", "client": "c1", "step": 2 }),
            json!({ "kind": "page", "client": "c1", "step": "last" }),
            json!({ "kind": "view", "client": "c1", "view": "other" }),
            json!({ "kind": "hello", "client": 1 }),
            // 動かすもの（App やファイル）を、画面から選ぶ
            json!({ "kind": "fieldOpen", "client": "c1", "field": "1", "app": "editor", "name": "/etc/passwd" }),
            json!({ "kind": "fieldSend", "client": "c1", "field": "1", "messages": "x" }),
            json!({ "client": "c1" }),
            json!("hello"),
            json!(["hello"]),
        ] {
            assert!(check_from_detached(&msg).is_err(), "{msg}");
        }
    }

    #[test]
    fn only_the_state_of_the_tab_is_delivered() {
        for msg in [
            json!({ "kind": "sql", "client": "c1", "seq": 0, "sql": "select 1" }),
            json!({ "kind": "head", "client": "c1", "connection": "db", "machine": "local", "elevated": [] }),
            json!({ "kind": "run", "client": "c1", "run": { "tabs": [] } }),
            json!({ "kind": "field", "client": "c1", "field": "1", "event": "up" }),
        ] {
            assert_eq!(check_to_detached(&msg), Ok(()), "{msg}");
        }
        for msg in [
            json!({ "kind": "sql", "seq": 0, "sql": "select 1" }),
            json!({ "kind": "reply", "client": "c1", "id": 1 }),
            json!({ "kind": "event", "client": "c1", "method": "term.output" }),
            json!({ "client": "c1" }),
        ] {
            assert!(check_to_detached(&msg).is_err(), "{msg}");
        }
    }

    /// まとめて渡されたものは、断るものだけを外し、残りの順は変えない（SQL を書いた順が入れ替わらない）。
    #[test]
    fn a_batch_keeps_its_order_and_reports_what_was_refused() {
        let sql = |seq: u64| json!({ "kind": "sql", "client": "c1", "seq": seq, "sql": "x" });
        let (pass, refused) = sort_from_detached(vec![
            sql(1),
            json!({ "kind": "request", "id": 1 }),
            sql(2),
            json!({ "kind": "cancel", "client": "c1", "tab": "other" }),
            sql(3),
        ]);
        assert_eq!(pass, [sql(1), sql(2), sql(3)]);
        assert_eq!(refused.iter().map(|r| r.index).collect::<Vec<_>>(), [1, 3]);
    }

    /// Window が持つ Database tab は、native 側が覚えたもの。ほかの種類のタブを持つ Window・タブを持たない Window は、
    /// Database tab を持たない。1 つのタブを 2 つの Window に持たせない。
    #[test]
    fn the_tab_is_the_one_the_window_holds() {
        let d = DetachedWindows::default();
        let a = d.reserve();
        let b = d.reserve();
        let c = d.reserve();
        d.hold(&a, Held::Database("db1".into())).unwrap();
        d.hold(
            &b,
            Held::Terminal {
                machine: "m".into(),
                workspace: "db1".into(),
            },
        )
        .unwrap();
        let db1 = Held::Database("db1".into());
        assert!(d.holds(&a, &db1));
        assert!(!d.holds(&b, &db1));
        assert!(!d.holds(&c, &db1));
        assert!(d.hold(&c, Held::Database("db1".into())).is_err());
        assert_eq!(d.holder(&Held::Database("db1".into())), Some(a.clone()));
        // Browser tab と同じ id でも、別のタブ
        d.hold(&c, Held::Browser("db1".into())).unwrap();
        assert!(!d.holds(&c, &db1));
        // 手放したら、もう持たない（その画面からの操作は通らない）
        assert!(d.release(&a, &db1));
        assert!(!d.holds(&a, &db1));
    }

    /// 渡せる操作の表に、`kisui serve` への要求と、接続・マシン・ほかのタブを指す項目が入っていない。
    /// `tab` は結果のタブ（`r1` など）の名前で、結果のタブの操作にだけある（Main Window の画面は、それを、Window が持つ
    /// Database tab の結果のタブの中でだけ探す）。
    #[test]
    fn the_operation_table_names_no_connection_and_no_other_tab() {
        for (kind, fields) in OPS {
            assert!(!kind.contains('.'), "{kind}");
            for (f, _) in *fields {
                assert!(
                    ![
                        "id",
                        "connection",
                        "variant",
                        "target",
                        "machine",
                        "queryId",
                        "password",
                        "method",
                        "params"
                    ]
                    .contains(f),
                    "{kind}.{f}"
                );
                if *f == "tab" {
                    assert!(
                        ["result", "closeResult", "keepResult"].contains(kind),
                        "{kind}.{f}"
                    );
                }
            }
        }
    }
}
