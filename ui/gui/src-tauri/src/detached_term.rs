//! Detached Window に置いた Terminal tab の中継（#609）。設計は docs/design/detached-window.md の「Terminal tab を移す」。
//!
//! `kisui serve` への接続は Main Window の画面が持ったまま（`kisui serve` が受け付ける GUI は 1 つだけで、`term.ack` による
//! 流量の調整も受け手が 1 つである前提）。Detached Window の画面は、ここを通して Main Window の画面に中継してもらう。
//!
//! ```text
//! Detached Window の画面 ──detached_term_send──▶ ここ（確かめる）──term-from-detached──▶ Main Window の画面 ──▶ kisui serve
//! Detached Window の画面 ◀──detached-window-term── ここ（確かめる）◀──detached_term_deliver── Main Window の画面 ◀── kisui serve
//! ```
//!
//! ここが確かめること：
//! - `detached_term_send` を呼んだのが Detached Window の画面で、その Window が、画面の指す Terminal tab を今持っていること
//!   （1 つの Window が、並べた Terminal tab を 2 つ以上持つことがある。#753）。
//! - 要求と `term.ack` が、その Window が今持っているタブのペインのものであること（`check_from_detached`）。ほかのタブの
//!   ターミナルに入力を送れない。使える要求と、要求に書ける項目も決まっている（シェルや環境変数は指定できない）。
//! - Main Window の画面が渡す出力（`term.output` など）が、宛先の Window が今持っているタブのペインのものであること
//!   （`check_to_detached`）。Detached Window の画面は、自分のタブ以外の出力を受け取らない。
//!
//! どのペインがタブのものかは、Main Window の画面が渡す「タブの状態」（`state`。ペインの一覧）で、ここが覚える
//! （ペインは分割で増え、シェルが終わると減る。一覧の持ち主は `kisui serve` で、Main Window の画面が受け取っている）。
//!
//! 届けるのは `emit_to` で相手の画面にだけ。全部の webview に送る `emit` は使わない。
//! タブ（マシンと、`kisui serve` のワークスペース）を見分ける文字は Main Window の画面が決めたもので、ここは中身を見ない。

use std::collections::{BTreeMap, BTreeSet};
use std::sync::{Mutex, MutexGuard};

use serde::Serialize;
use serde_json::Value;
use tauri::{AppHandle, Emitter, Manager, Runtime, Webview};

use crate::caller::{from_detached, from_main, MAIN};
use crate::detached_window::{DetachedWindows, Held};

/// Terminal tab を持つ Window が替わったことを、Main Window の画面に知らせるイベント（`DetachedEvent`）。
const EVENT_DETACHED: &str = "term-detached";
/// Detached Window の画面からの要求と `term.ack` を、Main Window の画面に渡すイベント（`FromDetached`）。
const EVENT_FROM_DETACHED: &str = "term-from-detached";
/// Main Window の画面が渡したもの（タブの状態・要求の返事・出力）を、Detached Window の画面に渡すイベント。
/// その Window の画面にだけ送る。名前は、Detached Window の画面が受ける知らせの決まりどおり `detached-window-` で始める。
const EVENT_TO_DETACHED: &str = "detached-window-term";
/// Terminal tab を持たせたことを、その Detached Window の画面に知らせるイベント（中身は無い）。画面は、これでタブの状態を
/// 頼み直す（画面が、タブを持たせる前に動き出していたときのため）。その Window の画面にだけ送る。
const EVENT_HELD: &str = "detached-window-term-held";
/// Terminal tab を持つ Detached Window を、利用者が閉じようとしたことを、Main Window の画面に知らせるイベント（`DetachedEvent`）。
/// Window はまだ閉じていない。Main Window の画面が、タブを閉じる（プログラムが動いていれば確認の Dialog を出す）。
const EVENT_CLOSE: &str = "term-detached-close";
/// 「閉じる」（macOS のメニュー。Cmd+W）が選ばれたことを、Terminal tab を持つ Detached Window の画面に知らせるイベント（中身は無い）。
/// 画面は、キーを向けているペインを閉じる。その Window の画面にだけ送る。
pub(crate) const EVENT_CLOSE_PANE: &str = "detached-window-close-pane";

/// Detached Window の画面が送れる要求と、それぞれに書ける項目。ここに無い要求・項目は断る。
/// ペインの分割・フォーカスの移動・境目の移動・入れ替え・閉じるなど、そのタブの中で完結するものだけ。
/// `term.create`・`term.restart` の `shell`・`env` は書けない（始めるシェルは Main Window の画面が設定から付ける）。
/// 画面が送る項目とずれると、画面は「もう無い」と断られたと受け取り、操作が黙って効かなくなる。同じ表を `detached_term_methods.json` にも
/// 書き、ここのテストと、画面のテスト（`ui/gui/src/features/serve-panes/detachedMethods.test.ts`）が、それぞれ自分の側と比べる。
const METHODS: &[(&str, &[&str])] = &[
    ("term.attach", &["termId"]),
    ("term.close", &["termId", "keepRunning"]),
    ("term.restart", &["termId"]),
    ("term.resize", &["termId", "cols", "rows"]),
    ("term.input", &["termId", "data"]),
    ("term.cd", &["termId", "path"]),
    ("term.putFile", &["termId", "name", "path", "data", "more"]),
    ("term.list", &[]),
    ("term.create", &["workspaceId", "cols", "rows", "split"]),
    ("pane.focus", &["workspaceId", "pane"]),
    ("layout.resize", &["workspaceId", "pane", "ratio"]),
    ("layout.swap", &["workspaceId", "pane", "other"]),
    ("extra.close", &["workspaceId", "id", "force"]),
    ("media.read", &["workspaceId", "id", "offset", "length"]),
    ("app.open", &["workspaceId", "id"]),
    ("app.send", &["workspaceId", "id", "messages"]),
];

/// Detached Window の画面が送れる、App のペインの知らせ。
const APP_NOTES: &[&str] = &["app.ack", "app.leave"];
/// Detached Window の画面に渡せる、App の通知。
const APP_EVENTS: &[&str] = &["app.message", "app.exit", "app.again"];

/// Detached Window の画面に渡せる、ターミナルの通知。
const EVENTS: &[&str] = &["term.output", "term.exit", "term.title"];

/// Detached Window が持っている Terminal tab のペイン。
#[derive(Debug, Default, Clone, PartialEq, Eq)]
pub(crate) struct Panes {
    /// タブ（`kisui serve` のワークスペース）の id
    workspace: String,
    /// ターミナルのペインの id
    terms: BTreeSet<String>,
    /// ターミナルでないペイン（App・動画・画像・PDF）の id
    extras: BTreeSet<String>,
}

impl Panes {
    fn new(workspace: &str) -> Self {
        Panes {
            workspace: workspace.to_string(),
            ..Default::default()
        }
    }

    /// `msg`（`method` は `methods` のどれか）が、このタブの App のペインについてのものか。
    fn check_app(&self, methods: &[&str], msg: &Value) -> Result<(), String> {
        let method = str_of(msg, "method")?;
        if !methods.contains(&method) {
            return Err(format!("not allowed: {method}"));
        }
        let params = msg.get("params").ok_or("no params")?;
        let own = str_of(params, "workspaceId")? == self.workspace
            && self.extras.contains(str_of(params, "id")?);
        if own {
            Ok(())
        } else {
            Err(format!("{method}: not a pane of this window's tab"))
        }
    }

    fn has_pane(&self, id: &str) -> bool {
        self.terms.contains(id) || self.extras.contains(id)
    }
}

/// Terminal tab（マシンと、`kisui serve` のワークスペースの id）。
type Tab = (String, String);

/// Detached Window にある Terminal tab → そのタブのペイン。
#[derive(Default)]
pub struct DetachedTerms {
    inner: Mutex<BTreeMap<Tab, Panes>>,
}

impl DetachedTerms {
    fn lock(&self) -> MutexGuard<'_, BTreeMap<Tab, Panes>> {
        self.inner.lock().unwrap_or_else(|e| e.into_inner())
    }
}

fn str_of<'a>(v: &'a Value, key: &str) -> Result<&'a str, String> {
    v.get(key)
        .and_then(Value::as_str)
        .ok_or_else(|| format!("no {key}"))
}

fn kind_of(msg: &Value) -> Result<&str, String> {
    str_of(msg, "kind")
}

/// 要求 `method`（中身は `params`）を、ペインが `panes` のタブを持つ Detached Window の画面が送ってよいか。
fn check_request(panes: &Panes, method: &str, params: &Value) -> Result<(), String> {
    let allowed = METHODS
        .iter()
        .find(|(m, _)| *m == method)
        .map(|(_, keys)| *keys)
        .ok_or_else(|| format!("not allowed: {method}"))?;
    let empty = serde_json::Map::new();
    let fields = match params {
        Value::Object(m) => m,
        Value::Null => &empty,
        _ => return Err(format!("{method}: invalid params")),
    };
    if let Some(k) = fields.keys().find(|k| !allowed.contains(&k.as_str())) {
        return Err(format!("not allowed: {method} with {k}"));
    }
    // その Window のタブのもの（ワークスペース・ターミナル・ペイン）だけを指せる。指す項目は省けない
    let workspace = || match str_of(params, "workspaceId")? {
        w if w == panes.workspace => Ok(()),
        _ => Err(format!("{method}: not the tab of this window")),
    };
    let term = |key: &str| match str_of(params, key)? {
        t if panes.terms.contains(t) => Ok(()),
        _ => Err(format!("{method}: not a terminal of this window's tab")),
    };
    let pane = |v: &Value, key: &str| match str_of(v, key)? {
        p if panes.has_pane(p) => Ok(()),
        _ => Err(format!("{method}: not a pane of this window's tab")),
    };
    let extra = |key: &str| match str_of(params, key)? {
        x if panes.extras.contains(x) => Ok(()),
        _ => Err(format!("{method}: not a pane of this window's tab")),
    };
    match method {
        "term.attach" | "term.close" | "term.restart" | "term.resize" | "term.input"
        | "term.cd" | "term.putFile" => term("termId"),
        // 返事（そのマシンのターミナルの全部）は、Main Window の画面が、このタブのものだけに絞って返す
        "term.list" => Ok(()),
        "term.create" => {
            workspace()?;
            match params.get("split") {
                None | Some(Value::Null) => Ok(()),
                Some(split) => {
                    let ok = split.as_object().is_some_and(|m| {
                        m.keys().all(|k| k == "target" || k == "dir")
                            && m.get("dir").is_some_and(Value::is_string)
                    });
                    if !ok {
                        return Err(format!("{method}: invalid split"));
                    }
                    pane(split, "target")
                }
            }
        }
        "pane.focus" | "layout.resize" => {
            workspace()?;
            pane(params, "pane")
        }
        "layout.swap" => {
            workspace()?;
            pane(params, "pane")?;
            pane(params, "other")
        }
        "extra.close" | "media.read" | "app.open" | "app.send" => {
            workspace()?;
            extra("id")
        }
        _ => Err(format!("not allowed: {method}")),
    }
}

/// Detached Window の画面からのもの `msg` を、Main Window の画面に渡してよいか。`panes` は、その Window が持つタブのペイン。
/// - `hello`：画面が動き出した（タブの状態を送ってほしい。`client` は、その画面を見分ける文字で、殻は中身を見ない）。
/// - `request`：`kisui serve` への要求（`id`・`method`・`params`）。そのタブのものだけ（`check_request`）。
/// - `ack`：`term.ack`（`termId`・`seq`）。そのタブのターミナルのものだけ。
/// - `app`：`app.ack`・`app.leave`。そのタブの App のペインのものだけ。
pub(crate) fn check_from_detached(panes: &Panes, msg: &Value) -> Result<(), String> {
    match kind_of(msg)? {
        "hello" => Ok(()),
        "request" => {
            if !msg.get("id").is_some_and(Value::is_u64) {
                return Err("no id".into());
            }
            let method = str_of(msg, "method")?;
            check_request(panes, method, msg.get("params").unwrap_or(&Value::Null))
        }
        "ack" => {
            if !msg.get("seq").is_some_and(Value::is_u64) {
                return Err("no seq".into());
            }
            match str_of(msg, "termId")? {
                t if panes.terms.contains(t) => Ok(()),
                _ => Err("term.ack: not a terminal of this window's tab".into()),
            }
        }
        "app" => panes.check_app(APP_NOTES, msg),
        k => Err(format!("not allowed: {k}")),
    }
}

fn ids(
    v: Option<&Value>,
    id_of: impl Fn(&Value) -> Option<&str>,
) -> Result<BTreeSet<String>, String> {
    match v {
        None | Some(Value::Null) => Ok(BTreeSet::new()),
        Some(Value::Array(a)) => a
            .iter()
            .map(|x| {
                id_of(x)
                    .map(str::to_string)
                    .ok_or("invalid pane".to_string())
            })
            .collect(),
        Some(_) => Err("invalid panes".into()),
    }
}

/// Main Window の画面が渡したもの `msg` を、ペインが `panes` のタブを持つ Detached Window の画面に渡してよいか。
/// タブの状態（`state`）と、足したペイン（`pane`）なら、`panes` を書き換える。
/// - `state`：タブの状態（`workspace` は `kisui serve` のワークスペースのうち、ペインの並びを決める部分。無くなったら null）。
///   ペインの一覧を覚え直す。別のタブのものは断る。
/// - `pane`：タブに足したターミナル（`id`。`term.create` の返事で分かったもの。状態より先に返事が届いても、画面がその
///   ターミナルにつなげるように）。
/// - `reply`：要求の返事。`connected`：つなぎ直した。どちらも、宛先の Window が出した要求・その Window のタブの接続のもの。
/// - `event`：ターミナルの通知（`term.output` など）。そのタブのターミナルのものだけ。
/// - `app`：App の通知（`app.message` など）。そのタブの App のペインのものだけ。
pub(crate) fn check_to_detached(panes: &mut Panes, msg: &Value) -> Result<(), String> {
    match kind_of(msg)? {
        "state" => {
            let (terms, extras) = match msg.get("workspace") {
                None | Some(Value::Null) => (BTreeSet::new(), BTreeSet::new()),
                Some(ws) => {
                    if str_of(ws, "id")? != panes.workspace {
                        return Err("state: not the tab of the window".into());
                    }
                    (
                        ids(ws.get("terms"), Value::as_str)?,
                        ids(ws.get("extras"), |x| x.get("id").and_then(Value::as_str))?,
                    )
                }
            };
            panes.terms = terms;
            panes.extras = extras;
            Ok(())
        }
        "pane" => {
            panes.terms.insert(str_of(msg, "id")?.to_string());
            Ok(())
        }
        "reply" | "connected" => Ok(()),
        "event" => {
            let method = str_of(msg, "method")?;
            if !EVENTS.contains(&method) {
                return Err(format!("not allowed: {method}"));
            }
            let params = msg.get("params").ok_or("no params")?;
            match str_of(params, "termId")? {
                t if panes.terms.contains(t) => Ok(()),
                _ => Err(format!("{method}: not a terminal of the window's tab")),
            }
        }
        "app" => panes.check_app(APP_EVENTS, msg),
        k => Err(format!("not allowed: {k}")),
    }
}

/// Main Window の画面への知らせ：Terminal tab を持つ Window が替わった。`label` は、持っている Detached Window
/// （Main Window に戻った・Detached Window が閉じたら `None`）。
#[derive(Clone, Serialize)]
struct DetachedEvent {
    machine: String,
    workspace: String,
    label: Option<String>,
}

/// Main Window の画面への知らせ：Detached Window `label` の画面からの、Terminal tab（`machine`・`workspace`）についてのもの。
/// `label` は殻が付け、タブは、その Window が持っていると殻が確かめたもの。
#[derive(Clone, Serialize)]
struct FromDetached {
    label: String,
    machine: String,
    workspace: String,
    messages: Vec<Value>,
}

/// Detached Window の画面に渡すもの：その Window にある Terminal tab（`machine`・`workspace`）についてのもの。
#[derive(Clone, Serialize)]
struct ToDetached {
    machine: String,
    workspace: String,
    messages: Vec<Value>,
}

/// 断ったもの。`index` は渡された並びの中の位置、`id` は要求の id（要求のとき）。
#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct Refused {
    index: usize,
    id: Option<u64>,
    reason: String,
}

/// `messages` を、通すもの（順はそのまま）と、断ったものに分ける。
fn sort_from_detached(panes: &Panes, messages: Vec<Value>) -> (Vec<Value>, Vec<Refused>) {
    let mut pass = Vec::with_capacity(messages.len());
    let mut refused = Vec::new();
    for (index, msg) in messages.into_iter().enumerate() {
        match check_from_detached(panes, &msg) {
            Ok(()) => pass.push(msg),
            Err(reason) => refused.push(Refused {
                index,
                id: msg.get("id").and_then(Value::as_u64),
                reason,
            }),
        }
    }
    (pass, refused)
}

/// `messages` のうち、宛先の Window に渡してよいもの（順はそのまま）。状態は、並びの順に `panes` に書く。
fn sort_to_detached(panes: &mut Panes, messages: Vec<Value>) -> Vec<Value> {
    messages
        .into_iter()
        .filter(|msg| check_to_detached(panes, msg).is_ok())
        .collect()
}

fn states<'a>(
    app: &'a AppHandle,
) -> Result<
    (
        tauri::State<'a, DetachedWindows>,
        tauri::State<'a, DetachedTerms>,
    ),
    String,
> {
    Ok((
        app.try_state::<DetachedWindows>()
            .ok_or("no detached windows")?,
        app.try_state::<DetachedTerms>()
            .ok_or("no detached terminals")?,
    ))
}

fn tell_main(app: &AppHandle, machine: &str, workspace: &str, label: Option<&str>) {
    let _ = app.emit_to(
        MAIN,
        EVENT_DETACHED,
        DetachedEvent {
            machine: machine.to_string(),
            workspace: workspace.to_string(),
            label: label.map(str::to_string),
        },
    );
}

/// Terminal tab（マシン `machine` の、`kisui serve` のワークスペース `workspace`）を、新しい Detached Window に持たせる（#609）。
/// `into` があれば、新しく作らずに、その Detached Window に足す（1 つの Tab に並べた中身。`place_for`）。
/// 作った Window のラベルを返す。もう Detached Window にあるタブは断る。シェルと中のプログラムには何もしない
/// （`kisui serve` への接続は Main Window の画面が持ったまま。ここから先、その Window の画面は、このタブのペインについてだけ
/// 中継を頼める）。Main Window の画面には、タブが移ったことを `term-detached` で知らせる。
/// 利用者に見える操作はまだ無い（開発のときに、Main Window の DevTools から呼ぶ。docs/design/detached-window.md）。
/// メインスレッドの外で動かす（Window を作るのはメインスレッドで、そこで待つと止まる）。
#[tauri::command(async)]
pub fn term_detach(
    webview: Webview,
    app: AppHandle,
    machine: String,
    workspace: String,
    into: Option<String>,
) -> Result<String, String> {
    from_main(&webview)?;
    if machine.is_empty() || workspace.is_empty() {
        return Err("no terminal tab".into());
    }
    let (windows, terms) = states(&app)?;
    let held = Held::Terminal {
        machine: machine.clone(),
        workspace: workspace.clone(),
    };
    // Window を作る前に確かめる（もう出しているタブのために、空の Window を作って閉じない）
    if windows.holder(&held).is_some() {
        return Err("the tab is already in a detached window".into());
    }
    let label = crate::detached_window::place_for(&app, &held, into)?;
    if let Err(e) = windows.hold(&label, held.clone()) {
        crate::detached_window::release_and_close(&app, &label, &held);
        return Err(e);
    }
    // Main Window の画面に先に知らせる。ペインを覚えた（下の insert）あとは、Detached Window の画面の頼み（`hello`）が
    // `detached_term_send` を通る。それが、この知らせより先に Main Window の画面に届くと、中継はまだその Window を知らず、
    // `hello` を捨てる（その画面には、タブの状態が届かないままになる）
    tell_main(&app, &machine, &workspace, Some(&label));
    let panes = Panes::new(&workspace);
    terms.lock().insert((machine, workspace), panes);
    // 画面が先に動き出していたら、タブの状態を頼み直させる（まだ動き出していなければ、届かなくてよい。動き出したときに頼む）
    let _ = app.emit_to(label.as_str(), EVENT_HELD, ());
    Ok(label)
}

/// Detached Window にある Terminal tab を、Main Window へ戻し、その Detached Window を閉じる（#609。並べたほかの中身が残っていれば、
/// Window は閉じない）。タブが無くなったあとに、持っていた Window から外すのにも使う。
/// タブは閉じない（シェルは止まらない）。Main Window の画面には `term-detached`（`label` は null）で知らせる。
#[tauri::command(async)]
pub fn term_attach(
    webview: Webview,
    app: AppHandle,
    machine: String,
    workspace: String,
) -> Result<(), String> {
    from_main(&webview)?;
    let (windows, terms) = states(&app)?;
    let held = Held::Terminal {
        machine: machine.clone(),
        workspace: workspace.clone(),
    };
    let label = windows
        .holder(&held)
        .ok_or("the tab is not in a detached window")?;
    // 先に忘れる。ここから先、その Window の画面は、このタブの中継を頼めない
    terms.lock().remove(&(machine.clone(), workspace.clone()));
    // タブを手放させてから Window を閉じる（`on_destroyed` は、手放したタブについては何もしない）。ほかの中身があれば閉じない
    crate::detached_window::release_and_close(&app, &label, &held);
    tell_main(&app, &machine, &workspace, None);
    Ok(())
}

/// Terminal tab を持っていた Detached Window が閉じた（detached_window.rs の `on_destroyed`）。ペインを忘れ、Main Window の
/// 画面に、タブがもう Detached Window に無いことを知らせる。シェルには何もしない。
pub(crate) fn on_holder_destroyed(app: &AppHandle, machine: &str, workspace: &str) {
    if let Some(terms) = app.try_state::<DetachedTerms>() {
        terms
            .lock()
            .remove(&(machine.to_string(), workspace.to_string()));
    }
    tell_main(app, machine, workspace, None);
}

/// Window `label` が、キーを向けているペインを閉じられる Detached Window か（Terminal tab を持っている・種類の違う Pane を並べている）。
pub(crate) fn has_panes<R: Runtime>(app: &AppHandle<R>, label: &str) -> bool {
    app.try_state::<DetachedWindows>()
        .is_some_and(|s| can_close_pane(&s.held(label)))
}

/// 持っているタブが `held` の Window で、キーを向けているペインを閉じられるか。
pub(crate) fn can_close_pane(held: &[Held]) -> bool {
    held.len() > 1 || matches!(held, [Held::Terminal { .. }])
}

/// 利用者が Window `label` を閉じようとした（main.rs の `WindowEvent::CloseRequested`。Window の閉じるボタンなど）。
/// Terminal tab を持つ Detached Window なら、ここでは閉じずに true を返し（呼んだ側が閉じるのを止める）、Main Window の画面に
/// タブを閉じるよう頼む：Detached Window を閉じると、そのタブも閉じる（#609）。プログラムが動いていれば、Main Window でタブを
/// 閉じるときと同じ確認の Dialog が Main Window に出るので、Main Window を前に出す。タブが閉じたら、Main Window の画面が
/// この Window を閉じる（`detached_window_close`。こちらは確かめずに閉じる）。
/// Main Window の画面に知らせを送れなかったときは false（Window は閉じ、タブは Main Window に戻る）。
/// 送れたかしか分からない：Main Window の画面が聞いていない間（読み込み直している間など）も送るのは成功するので、
/// そのときは閉じるのを止めたまま、だれもタブを閉じない。読み込みが終わってから、もう一度閉じると届く。
pub(crate) fn on_close_requested(app: &AppHandle, label: &str) -> bool {
    let held = app
        .try_state::<DetachedWindows>()
        .and_then(|s| s.held(label).into_iter().next());
    let Some(Held::Terminal { machine, workspace }) = held else {
        return false;
    };
    let asked = app.emit_to(
        MAIN,
        EVENT_CLOSE,
        DetachedEvent {
            machine,
            workspace,
            label: Some(label.to_string()),
        },
    );
    if asked.is_err() {
        return false;
    }
    if let Some(w) = app.get_window(MAIN) {
        let _ = w.unminimize();
        let _ = w.show();
        let _ = w.set_focus();
    }
    true
}

/// Detached Window の画面が、自分の Window にある Terminal tab について、`kisui serve` への要求と `term.ack` を
/// Main Window の画面に中継してもらう。相手のタブ（`machine`・`workspace`）は、呼んだ Window が今持っているものでなければ断る。
/// そのタブのペインのものだけを、順を変えずに Main Window の画面に渡し、断ったものを返す。
#[tauri::command]
pub fn detached_term_send(
    webview: Webview,
    app: AppHandle,
    machine: String,
    workspace: String,
    messages: Vec<Value>,
) -> Result<Vec<Refused>, String> {
    let label = from_detached(&webview)?;
    let (windows, terms) = states(&app)?;
    let held = Held::Terminal {
        machine: machine.clone(),
        workspace: workspace.clone(),
    };
    if !windows.holds(&label, &held) {
        return Err("no such terminal tab in this window".into());
    }
    let (pass, refused) = {
        let terms = terms.lock();
        let panes = terms
            .get(&(machine.clone(), workspace.clone()))
            .ok_or("no such terminal tab in this window")?;
        sort_from_detached(panes, messages)
    };
    if !pass.is_empty() {
        app.emit_to(
            MAIN,
            EVENT_FROM_DETACHED,
            FromDetached {
                label,
                machine,
                workspace,
                messages: pass,
            },
        )
        .map_err(|e| e.to_string())?;
    }
    Ok(refused)
}

/// Main Window の画面が、Detached Window `label` の画面に、そこにある Terminal tab（`machine`・`workspace`）の状態・要求の返事・
/// 出力を渡す。その Window が、そのタブを今持っていなければ断る。そのタブのペインのものだけを、順を変えずに、その Window の画面にだけ渡す
/// （行き違いで届いた、もうタブに無いペインの出力は捨てる）。
#[tauri::command]
pub fn detached_term_deliver(
    webview: Webview,
    app: AppHandle,
    label: String,
    machine: String,
    workspace: String,
    messages: Vec<Value>,
) -> Result<(), String> {
    from_main(&webview)?;
    let (windows, terms) = states(&app)?;
    let held = Held::Terminal {
        machine: machine.clone(),
        workspace: workspace.clone(),
    };
    let missing = || format!("no such terminal tab in the detached window: {label:?}");
    if !windows.holds(&label, &held) {
        return Err(missing());
    }
    let pass = {
        let mut terms = terms.lock();
        let panes = terms
            .get_mut(&(machine.clone(), workspace.clone()))
            .ok_or_else(missing)?;
        sort_to_detached(panes, messages)
    };
    if pass.is_empty() {
        return Ok(());
    }
    app.emit_to(
        label.as_str(),
        EVENT_TO_DETACHED,
        ToDetached {
            machine,
            workspace,
            messages: pass,
        },
    )
    .map_err(|e| e.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    /// タブ `ws1` を持つ Window のペイン：ターミナル `t1`・`t2` と、動画のペイン `x1`。
    fn panes() -> Panes {
        let mut p = Panes::new("ws1");
        let state = json!({
            "kind": "state",
            "workspace": { "id": "ws1", "terms": ["t1", "t2"], "extras": [{ "id": "x1", "kind": "video", "path": "/a.mp4" }] },
            "connected": true,
        });
        check_to_detached(&mut p, &state).unwrap();
        p
    }

    fn request(method: &str, params: Value) -> Value {
        json!({ "kind": "request", "id": 1, "method": method, "params": params })
    }

    #[test]
    fn a_window_can_send_input_to_its_own_terminals() {
        let p = panes();
        for msg in [
            json!({ "kind": "hello" }),
            request("term.input", json!({ "termId": "t1", "data": "YQ==" })),
            request(
                "term.resize",
                json!({ "termId": "t2", "cols": 80, "rows": 24 }),
            ),
            request("term.attach", json!({ "termId": "t1" })),
            request("term.restart", json!({ "termId": "t1" })),
            request("term.cd", json!({ "termId": "t1", "path": "/" })),
            request(
                "term.putFile",
                json!({ "termId": "t1", "name": "a.png", "data": "YQ==", "more": true }),
            ),
            request("term.close", json!({ "termId": "t2" })),
            request("term.close", json!({ "termId": "t2", "keepRunning": true })),
            request("term.list", json!({})),
            request(
                "term.create",
                json!({ "workspaceId": "ws1", "cols": 80, "rows": 24 }),
            ),
            request(
                "term.create",
                json!({ "workspaceId": "ws1", "cols": 80, "rows": 24, "split": { "target": "x1", "dir": "right" } }),
            ),
            request("pane.focus", json!({ "workspaceId": "ws1", "pane": "x1" })),
            request(
                "layout.resize",
                json!({ "workspaceId": "ws1", "pane": "t2", "ratio": 0.4 }),
            ),
            request(
                "layout.swap",
                json!({ "workspaceId": "ws1", "pane": "t1", "other": "t2" }),
            ),
            request(
                "extra.close",
                json!({ "workspaceId": "ws1", "id": "x1", "force": true }),
            ),
            request("app.open", json!({ "workspaceId": "ws1", "id": "x1" })),
            request(
                "app.send",
                json!({ "workspaceId": "ws1", "id": "x1", "messages": [{}] }),
            ),
            json!({ "kind": "app", "method": "app.ack", "params": { "workspaceId": "ws1", "id": "x1", "seq": 1 } }),
            request(
                "media.read",
                json!({ "workspaceId": "ws1", "id": "x1", "offset": 0 }),
            ),
            json!({ "kind": "ack", "termId": "t1", "seq": 1024 }),
        ] {
            assert_eq!(check_from_detached(&p, &msg), Ok(()), "{msg}");
        }
    }

    /// ほかのタブの `term.input` を Detached Window から送ると断る（#609 の完了条件）。入力のほかの要求と `term.ack` も同じ。
    #[test]
    fn input_to_a_terminal_of_another_tab_is_refused() {
        let p = panes();
        for msg in [
            request("term.input", json!({ "termId": "other", "data": "YQ==" })),
            request(
                "term.resize",
                json!({ "termId": "other", "cols": 80, "rows": 24 }),
            ),
            request("term.attach", json!({ "termId": "other" })),
            request("term.close", json!({ "termId": "other" })),
            request(
                "term.close",
                json!({ "termId": "other", "keepRunning": true }),
            ),
            request("term.restart", json!({ "termId": "other" })),
            request("term.cd", json!({ "termId": "other", "path": "/" })),
            request(
                "term.putFile",
                json!({ "termId": "other", "name": "a.png", "data": "YQ==" }),
            ),
            // ターミナルでないペインは、ターミナルとしては指せない
            request("term.input", json!({ "termId": "x1", "data": "YQ==" })),
            // 相手を省いたもの・文字でないもの
            request("term.input", json!({ "data": "YQ==" })),
            request("term.input", json!({ "termId": 1, "data": "YQ==" })),
            request("term.input", json!(["t1"])),
            json!({ "kind": "ack", "termId": "other", "seq": 1 }),
            json!({ "kind": "ack", "termId": "t1" }),
        ] {
            assert!(check_from_detached(&p, &msg).is_err(), "{msg}");
        }
    }

    #[test]
    fn requests_about_another_tab_are_refused() {
        let p = panes();
        for msg in [
            request(
                "term.create",
                json!({ "workspaceId": "ws2", "cols": 80, "rows": 24 }),
            ),
            request("term.create", json!({ "cols": 80, "rows": 24 })),
            request(
                "term.create",
                json!({ "workspaceId": "ws1", "cols": 80, "rows": 24, "split": { "target": "other", "dir": "right" } }),
            ),
            request(
                "term.create",
                json!({ "workspaceId": "ws1", "cols": 80, "rows": 24, "split": "t1" }),
            ),
            request("pane.focus", json!({ "workspaceId": "ws2", "pane": "t1" })),
            request(
                "pane.focus",
                json!({ "workspaceId": "ws1", "pane": "other" }),
            ),
            request(
                "layout.resize",
                json!({ "workspaceId": "ws1", "pane": "other", "ratio": 0.4 }),
            ),
            request(
                "layout.swap",
                json!({ "workspaceId": "ws1", "pane": "t1", "other": "other" }),
            ),
            request(
                "layout.swap",
                json!({ "workspaceId": "ws2", "pane": "t1", "other": "t2" }),
            ),
            request("extra.close", json!({ "workspaceId": "ws1", "id": "t1" })),
            request("media.read", json!({ "workspaceId": "ws2", "id": "x1" })),
            request("media.read", json!({ "workspaceId": "ws1", "id": "other" })),
            request("app.open", json!({ "workspaceId": "ws2", "id": "x1" })),
            request(
                "app.send",
                json!({ "workspaceId": "ws1", "id": "other", "messages": [] }),
            ),
            json!({ "kind": "app", "method": "app.ack", "params": { "workspaceId": "ws1", "id": "other", "seq": 1 } }),
            json!({ "kind": "app", "method": "app.message", "params": { "workspaceId": "ws1", "id": "x1" } }),
            json!({ "kind": "app", "method": "app.leave" }),
        ] {
            assert!(check_from_detached(&p, &msg).is_err(), "{msg}");
        }
    }

    /// 中継できる要求は、タブの中で完結するものだけ。ほかの要求（ワークスペース・ファイル・DB など）と、シェルや環境変数の
    /// 指定は断る。
    #[test]
    fn other_methods_and_fields_are_refused() {
        let p = panes();
        for msg in [
            request("workspace.close", json!({ "id": "ws1" })),
            request("workspace.list", json!({})),
            request("session.hello", json!({})),
            request("pane.run", json!({ "workspaceId": "ws1" })),
            request("db.query", json!({})),
            request(
                "term.create",
                json!({ "workspaceId": "ws1", "cols": 80, "rows": 24, "shell": "/bin/sh" }),
            ),
            request(
                "term.create",
                json!({ "workspaceId": "ws1", "cols": 80, "rows": 24, "env": { "A": "b" } }),
            ),
            request(
                "term.create",
                json!({ "workspaceId": "ws1", "cols": 80, "rows": 24, "split": { "target": "t1", "dir": "right", "x": 1 } }),
            ),
            request(
                "term.restart",
                json!({ "termId": "t1", "shell": "/bin/sh" }),
            ),
            // id の無い要求・知らない種類・種類の無いもの
            json!({ "kind": "request", "method": "term.list", "params": {} }),
            json!({ "kind": "state", "workspace": null }),
            json!({ "kind": "event", "method": "term.output", "params": { "termId": "t1" } }),
            json!({ "method": "term.list" }),
            json!("hello"),
        ] {
            assert!(check_from_detached(&p, &msg).is_err(), "{msg}");
        }
    }

    /// Detached Window の画面は、自分のタブ以外の出力を受け取らない。
    #[test]
    fn output_of_another_tab_is_not_delivered() {
        let mut p = panes();
        let event = |method: &str, term: &str| json!({ "kind": "event", "method": method, "params": { "termId": term, "seq": 3, "data": "YWJj" } });
        assert_eq!(
            check_to_detached(&mut p, &event("term.output", "t1")),
            Ok(())
        );
        assert_eq!(check_to_detached(&mut p, &event("term.exit", "t2")), Ok(()));
        let app = |method: &str, ws: &str, id: &str| json!({ "kind": "app", "method": method, "params": { "workspaceId": ws, "id": id } });
        assert_eq!(
            check_to_detached(&mut p, &app("app.message", "ws1", "x1")),
            Ok(())
        );
        assert_eq!(
            check_to_detached(&mut p, &app("app.again", "ws1", "x1")),
            Ok(())
        );
        for msg in [
            app("app.message", "ws1", "other"),
            app("app.exit", "ws2", "x1"),
            app("app.ack", "ws1", "x1"),
        ] {
            assert!(check_to_detached(&mut p, &msg).is_err(), "{msg}");
        }
        assert_eq!(
            check_to_detached(&mut p, &event("term.title", "t2")),
            Ok(())
        );
        assert!(check_to_detached(&mut p, &event("term.output", "other")).is_err());
        assert!(check_to_detached(&mut p, &event("term.output", "x1")).is_err());
        // ターミナルの通知でないもの（ほかのタブの一覧が入るワークスペースの知らせなど）は渡さない
        assert!(check_to_detached(&mut p, &event("workspace.changed", "t1")).is_err());
        assert!(
            check_to_detached(&mut p, &json!({ "kind": "event", "method": "term.output" }))
                .is_err()
        );
        assert!(check_to_detached(&mut p, &json!({ "kind": "request", "id": 1 })).is_err());
        // 返事と、つなぎ直した知らせは通す
        assert_eq!(
            check_to_detached(&mut p, &json!({ "kind": "reply", "id": 1, "result": {} })),
            Ok(())
        );
        assert_eq!(
            check_to_detached(&mut p, &json!({ "kind": "connected" })),
            Ok(())
        );
    }

    /// どのペインがタブのものかは、Main Window の画面が渡す状態で決まる。閉じたペインには、もう送れない・届かない。
    #[test]
    fn the_state_from_the_main_window_decides_the_panes() {
        let mut p = Panes::new("ws1");
        let input = |t: &str| request("term.input", json!({ "termId": t, "data": "YQ==" }));
        // 状態が届く前は、どのターミナルにも送れない
        assert!(check_from_detached(&p, &input("t1")).is_err());
        let state =
            |terms: Value| json!({ "kind": "state", "workspace": { "id": "ws1", "terms": terms } });
        check_to_detached(&mut p, &state(json!(["t1"]))).unwrap();
        assert_eq!(check_from_detached(&p, &input("t1")), Ok(()));
        // 分割で足したターミナルは、状態より先に知らせる
        check_to_detached(&mut p, &json!({ "kind": "pane", "id": "t2" })).unwrap();
        assert_eq!(check_from_detached(&p, &input("t2")), Ok(()));
        // 閉じたペインは、次の状態で外れる
        check_to_detached(&mut p, &state(json!(["t2"]))).unwrap();
        assert!(check_from_detached(&p, &input("t1")).is_err());
        assert_eq!(check_from_detached(&p, &input("t2")), Ok(()));
        // 別のタブの状態は断り、ペインも変えない
        let other = json!({ "kind": "state", "workspace": { "id": "ws2", "terms": ["t9"] } });
        assert!(check_to_detached(&mut p, &other).is_err());
        assert!(check_from_detached(&p, &input("t9")).is_err());
        assert_eq!(check_from_detached(&p, &input("t2")), Ok(()));
        // 形の違う状態も断り、ペインを変えない
        let broken = json!({ "kind": "state", "workspace": { "id": "ws1", "terms": [1] } });
        assert!(check_to_detached(&mut p, &broken).is_err());
        assert_eq!(check_from_detached(&p, &input("t2")), Ok(()));
        // タブが無くなった（ワークスペースが閉じた）ら、何も送れない
        check_to_detached(&mut p, &json!({ "kind": "state", "workspace": null })).unwrap();
        assert!(check_from_detached(&p, &input("t2")).is_err());
    }

    /// まとめて渡されたものは、断るものだけを外し、残りの順は変えない（キーの入力の順が入れ替わらない）。
    #[test]
    fn a_batch_keeps_its_order_and_reports_what_was_refused() {
        let p = panes();
        let input = |id: u64, t: &str| json!({ "kind": "request", "id": id, "method": "term.input", "params": { "termId": t, "data": "YQ==" } });
        let (pass, refused) = sort_from_detached(
            &p,
            vec![
                input(1, "t1"),
                input(2, "other"),
                json!({ "kind": "ack", "termId": "other", "seq": 1 }),
                input(3, "t2"),
            ],
        );
        assert_eq!(pass, [input(1, "t1"), input(3, "t2")]);
        assert_eq!(
            refused.iter().map(|r| (r.index, r.id)).collect::<Vec<_>>(),
            [(1, Some(2)), (2, None)]
        );

        // Main Window の画面からのもの：状態は、並びの順に効く
        let mut p = Panes::new("ws1");
        let output = |t: &str| json!({ "kind": "event", "method": "term.output", "params": { "termId": t, "seq": 1, "data": "YQ==" } });
        let state = json!({ "kind": "state", "workspace": { "id": "ws1", "terms": ["t1"] } });
        let pass = sort_to_detached(
            &mut p,
            vec![output("t1"), state.clone(), output("t1"), output("t2")],
        );
        assert_eq!(pass, [state, output("t1")]);
    }

    /// 画面のテストが、送る項目と比べる表（`detached_term_methods.json`）と同じ。
    #[test]
    fn the_method_table_is_the_one_the_screen_checks() {
        let shared: BTreeMap<String, Vec<String>> =
            serde_json::from_str(include_str!("detached_term_methods.json")).unwrap();
        let ours: BTreeMap<String, Vec<String>> = METHODS
            .iter()
            .map(|(m, keys)| (m.to_string(), keys.iter().map(|k| k.to_string()).collect()))
            .collect();
        assert_eq!(ours, shared);
    }

    /// 中継できる要求の表に、シェル・環境変数を指定する項目と、タブの外に効く要求が入っていない。
    #[test]
    fn the_method_table_has_no_shell_and_nothing_outside_the_tab() {
        for (method, keys) in METHODS {
            assert!(
                !keys.contains(&"shell") && !keys.contains(&"env"),
                "{method}"
            );
            assert!(
                [
                    "term.",
                    "pane.focus",
                    "layout.",
                    "extra.close",
                    "media.read",
                    // このタブの App のペインだけ（`check_request`）
                    "app."
                ]
                .iter()
                .any(|p| method.starts_with(p)),
                "{method}"
            );
            // 表にある要求は、どれも `check_request` が受け持つ（表にだけあって、通らない要求が無い）
            let r = check_request(&panes(), method, &json!({}));
            assert!(r != Err(format!("not allowed: {method}")), "{method}");
        }
    }
}
