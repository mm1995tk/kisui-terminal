//! Detached Window の位置と大きさを覚えて、次の起動で開き直す（#616）。設計は docs/design/detached-window.md の「保存の形」。
//!
//! - 覚えるのは native 側。データのフォルダの `detached-windows.json` に、Detached Window にあるタブと、その Window の位置と大きさ
//!   （論理ピクセル。位置は枠を含む Window の左上、大きさは中身）を書く。1 つの Window が、並べた中身を 2 つ以上持つとき（#753）は、
//!   中身ごとに同じ位置と大きさで書く（どれを一緒に開くかは、Main Window の画面のタブの記録が決める）。Detached Window のラベルは書かない（起動のたびに作り直す）。
//! - 書くのは、Window がタブを持った・手放した・閉じた・動いた・大きさが変わったとき（少し待ってまとめて書く）。
//!   Main Window が閉じたときは、Detached Window を閉じる前に今の形を書き、そのあとは書かない（閉じていく Window で消さない）。
//! - 読むのは起動のときに 1 回。読んだもの（まだ開き直していないタブ）は、`pending` に持つ。Main Window の画面が、タブが戻ったら
//!   ふつうの「移す」命令（`browser_detach`・`term_detach`・`db_detach`）を呼び、native 側は Window を作るときに、そのタブの位置と大きさを
//!   `pending` から取り出して使う（`take`）。タブが無くなっていたら、Main Window の画面が `detached_saved_drop` で捨てさせる。
//!   開き直していないタブも、書くときに残す（マシンにつながらないまま終えても、次の起動で開き直せる）。
//! - ファイルは手で書き換えられるので、読むときにタブの id の形と、位置と大きさの範囲を確かめる。覚えた位置が今のどのモニターにも
//!   見えないときは、見える所に置き直す（`fit`）。

use std::collections::BTreeMap;
use std::fs;
use std::io::ErrorKind;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Mutex, MutexGuard};
use std::time::Duration;

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager, Webview};

use crate::caller::from_main;
use crate::detached_window::{DetachedWindows, Held};

/// 覚えるファイル（データのフォルダ）。
const FILE: &str = "detached-windows.json";
/// ファイルの形の版。違えば読まない。
const FORMAT_VERSION: u32 = 1;
/// 覚える Window の数の上限（手で書いたファイルで、Window を山ほど開かせない）。
const MAX_WINDOWS: usize = 32;
/// 大きさの範囲（論理ピクセル）。外れたものは読まない。
const MIN_SIZE: f64 = 200.0;
const MAX_SIZE: f64 = 16384.0;
/// 位置の範囲（論理ピクセル。モニターを並べても届かない大きさ）。外れたものは読まない。
const MAX_COORD: f64 = 100_000.0;
/// タブの id・マシン・ワークスペースの id の長さの上限（バイト）。
const MAX_ID: usize = 256;
/// 変わってから書くまで待つ時間（Window を動かしている間、何度も書かない）。
const SAVE_DELAY: Duration = Duration::from_millis(500);
/// 見えていることにする、Window の上の帯（題名の棒）の高さと、モニターに入っている幅（論理ピクセル）。
/// 題名の棒がつかめれば、利用者が Window を動かせる。
const TITLE_BAR: f64 = 32.0;
const MIN_VISIBLE: f64 = 100.0;

/// Detached Window にあったタブ（ファイルと、Main Window の画面とのやりとりの形。画面の TabRef の種類の名前と同じ）。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "kind")]
pub enum SavedTab {
    /// Browser tab（タブの id）
    #[serde(rename = "browser")]
    Browser { id: String },
    /// Terminal tab（マシンと、そのマシンの `kisui serve` のワークスペースの id）
    #[serde(rename = "term")]
    Terminal { machine: String, workspace: String },
    /// Database tab（タブの id）
    #[serde(rename = "db")]
    Database { id: String },
}

impl SavedTab {
    #[cfg(test)]
    fn held(&self) -> Held {
        match self {
            SavedTab::Browser { id } => Held::Browser(id.clone()),
            SavedTab::Terminal { machine, workspace } => Held::Terminal {
                machine: machine.clone(),
                workspace: workspace.clone(),
            },
            SavedTab::Database { id } => Held::Database(id.clone()),
        }
    }

    pub fn of(held: &Held) -> Self {
        match held {
            Held::Browser(id) => SavedTab::Browser { id: id.clone() },
            Held::Terminal { machine, workspace } => SavedTab::Terminal {
                machine: machine.clone(),
                workspace: workspace.clone(),
            },
            Held::Database(id) => SavedTab::Database { id: id.clone() },
        }
    }

    /// 形を確かめる（ファイルは手で書き換えられる）。
    fn valid(&self) -> bool {
        match self {
            SavedTab::Browser { id } => valid_browser_tab(id),
            SavedTab::Terminal { machine, workspace } => valid_id(machine) && valid_id(workspace),
            SavedTab::Database { id } => valid_id(id),
        }
    }
}

/// 画面が付けるタブの id（子の webview のラベルにする）。
pub fn valid_browser_tab(t: &str) -> bool {
    !t.is_empty()
        && t.len() <= 32
        && t.chars()
            .all(|c| c.is_ascii_alphanumeric() || c == '-' || c == '_')
}

/// 空でなく、長すぎず、制御文字を含まない。
fn valid_id(s: &str) -> bool {
    !s.is_empty() && s.len() <= MAX_ID && !s.chars().any(char::is_control)
}

/// Window の位置と大きさ（論理ピクセル）。位置は枠を含む Window の左上、大きさは中身。
#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct Place {
    pub x: f64,
    pub y: f64,
    pub width: f64,
    pub height: f64,
}

impl Place {
    /// 範囲を確かめる（ファイルは手で書き換えられる）。
    fn valid(&self) -> bool {
        let coord = |v: f64| v.is_finite() && v.abs() <= MAX_COORD;
        let size = |v: f64| v.is_finite() && (MIN_SIZE..=MAX_SIZE).contains(&v);
        coord(self.x) && coord(self.y) && size(self.width) && size(self.height)
    }

    /// 範囲の中に入れる（測った形。利用者がとても小さくした Window も、覚えて開き直す）。
    fn clamp(self) -> Self {
        let coord = |v: f64| v.clamp(-MAX_COORD, MAX_COORD);
        let size = |v: f64| v.clamp(MIN_SIZE, MAX_SIZE);
        Place {
            x: coord(self.x),
            y: coord(self.y),
            width: size(self.width),
            height: size(self.height),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
struct Entry {
    tab: SavedTab,
    #[serde(flatten)]
    place: Place,
}

#[derive(Serialize)]
struct StoredFile<'a> {
    version: u32,
    windows: &'a [Entry],
}

/// 読むときの形。Window は 1 つずつ読む（形の合わないものだけを捨てる）。
#[derive(Deserialize)]
struct ReadFile {
    version: u32,
    windows: Vec<serde_json::Value>,
}

/// 覚えている位置と大きさ。
#[derive(Default)]
pub struct Places {
    inner: Mutex<Inner>,
    /// 書くのを待っているか（待っている間に変わったものは、その 1 回で書く）
    scheduled: AtomicBool,
    /// ファイルに書いている間持つ（同じ `.tmp` に 2 つのスレッドが書かない）。中身は、書き終えた形の番号（`Inner::seq`）。
    /// 測るのはこの外で行う（測るのはメインスレッドに頼むので、メインスレッドで待つ `on_quit` と止め合わない）
    written: Mutex<u64>,
}

#[derive(Default)]
struct Inner {
    /// 前の起動で Detached Window にあって、まだ開き直していないタブ
    pending: Vec<(SavedTab, Place)>,
    /// Window のラベル → 最後に測れた位置と大きさ（しまっている間は測れないので、その前のものを使う）
    last: BTreeMap<String, Place>,
    /// Main Window が閉じた。もう書かない（閉じていく Detached Window を、覚えたものから消さない）
    quitting: bool,
    /// 測った形の番号（測るたびに増やす）。古い形で、あとから測った形を上書きしない
    seq: u64,
}

impl Places {
    fn lock(&self) -> MutexGuard<'_, Inner> {
        self.inner.lock().unwrap_or_else(|e| e.into_inner())
    }
}

/// 覚えたものを読む。無い・壊れている・版が違うときは空。形や範囲が外れたもの・同じタブの 2 つめは捨てる。
fn load(path: &Path) -> Vec<(SavedTab, Place)> {
    let text = match fs::read(path) {
        Ok(b) => b,
        Err(e) if e.kind() == ErrorKind::NotFound => return Vec::new(),
        Err(e) => {
            eprintln!("kisui-terminal: cannot read {}: {e}", path.display());
            return Vec::new();
        }
    };
    parse(&text)
}

fn parse(text: &[u8]) -> Vec<(SavedTab, Place)> {
    let Ok(f) = serde_json::from_slice::<ReadFile>(text) else {
        return Vec::new();
    };
    if f.version != FORMAT_VERSION {
        return Vec::new();
    }
    let mut out: Vec<(SavedTab, Place)> = Vec::new();
    for v in f.windows {
        if out.len() >= MAX_WINDOWS {
            break;
        }
        let Ok(e) = serde_json::from_value::<Entry>(v) else {
            continue;
        };
        if e.tab.valid() && e.place.valid() && !out.iter().any(|(t, _)| *t == e.tab) {
            out.push((e.tab, e.place));
        }
    }
    out
}

fn to_json(entries: &[(SavedTab, Place)]) -> serde_json::Result<Vec<u8>> {
    let windows: Vec<Entry> = entries
        .iter()
        .map(|(tab, place)| Entry {
            tab: tab.clone(),
            place: *place,
        })
        .collect();
    serde_json::to_vec(&StoredFile {
        version: FORMAT_VERSION,
        windows: &windows,
    })
}

fn path(app: &AppHandle) -> Result<PathBuf, String> {
    app.path()
        .app_data_dir()
        .map(|d| d.join(FILE))
        .map_err(|e| e.to_string())
}

/// 起動のときに読む（main.rs の setup）。Detached Window が持つタブが変わったら書くようにする。
pub fn start(app: &AppHandle) {
    let Some(places) = app.try_state::<Places>() else {
        return;
    };
    if let Ok(p) = path(app) {
        places.lock().pending = load(&p);
    }
    if let Some(windows) = app.try_state::<DetachedWindows>() {
        let h = app.clone();
        windows.on_change(move || schedule_save(&h));
    }
}

/// `held` のタブを Detached Window で開き直すなら、覚えていた位置と大きさ（取り出す。今のモニターで見える所に置き直したもの）。
/// Detached Window を作るとき（detached_window.rs の `open_for`）に呼ぶ。メインスレッドの外で呼ぶ。
pub fn take(app: &AppHandle, held: &Held) -> Option<Place> {
    let places = app.try_state::<Places>()?;
    let tab = SavedTab::of(held);
    let place = {
        let mut inner = places.lock();
        let at = inner.pending.iter().position(|(t, _)| *t == tab)?;
        inner.pending.remove(at).1
    };
    Some(fit(place, &monitors(app)))
}

/// 今のモニターの、使える場所（論理ピクセル）。主のモニターが先。
fn monitors(app: &AppHandle) -> Vec<Place> {
    let primary = app.primary_monitor().ok().flatten();
    let mut all = app.available_monitors().unwrap_or_default();
    if let Some(p) = &primary {
        if let Some(i) = all
            .iter()
            .position(|m| m.position() == p.position() && m.size() == p.size())
        {
            let m = all.remove(i);
            all.insert(0, m);
        }
    }
    all.iter()
        .map(|m| {
            let s = m.scale_factor();
            let area = m.work_area();
            let pos = area.position.to_logical::<f64>(s);
            let size = area.size.to_logical::<f64>(s);
            Place {
                x: pos.x,
                y: pos.y,
                width: size.width,
                height: size.height,
            }
        })
        .filter(|m| m.width > 0.0 && m.height > 0.0)
        .collect()
}

/// `place` が、どれかのモニターで見えているか（題名の棒が、上下は全部、左右は `MIN_VISIBLE` 以上入っている）。
fn visible(place: &Place, monitors: &[Place]) -> bool {
    monitors.iter().any(|m| {
        let left = place.x.max(m.x);
        let right = (place.x + place.width).min(m.x + m.width);
        right - left >= MIN_VISIBLE && place.y >= m.y && place.y + TITLE_BAR <= m.y + m.height
    })
}

/// 覚えていた位置と大きさを、今のモニターに合わせる。見えていればそのまま。見えなければ（前のモニターがもう無い）、
/// 最初のモニター（主のモニター）の真ん中に、入る大きさで置き直す。モニターが分からなければ、そのまま。
fn fit(place: Place, monitors: &[Place]) -> Place {
    if visible(&place, monitors) {
        return place;
    }
    let Some(m) = monitors.first() else {
        return place;
    };
    let width = place.width.min(m.width);
    let height = place.height.min(m.height);
    Place {
        x: m.x + (m.width - width) / 2.0,
        y: m.y + (m.height - height) / 2.0,
        width,
        height,
    }
}

/// Window `label` の今の位置と大きさ。しまっている（最小化）・測れないときは、最後に測れたもの。
fn measure(app: &AppHandle, places: &Places, label: &str) -> Option<Place> {
    let now = app.get_window(label).and_then(|w| {
        if w.is_minimized().unwrap_or(false) {
            return None;
        }
        let s = w.scale_factor().ok()?;
        let pos = w.outer_position().ok()?.to_logical::<f64>(s);
        let size = w.inner_size().ok()?.to_logical::<f64>(s);
        let p = Place {
            x: pos.x,
            y: pos.y,
            width: size.width,
            height: size.height,
        };
        let finite = [p.x, p.y, p.width, p.height].iter().all(|v| v.is_finite());
        finite.then(|| p.clamp())
    });
    let mut inner = places.lock();
    match now {
        Some(p) => {
            inner.last.insert(label.to_string(), p);
            Some(p)
        }
        None => inner.last.get(label).copied(),
    }
}

/// 今 Detached Window にあるタブと、その Window の位置と大きさ。
fn current(app: &AppHandle, places: &Places) -> Vec<(SavedTab, Place)> {
    let Some(windows) = app.try_state::<DetachedWindows>() else {
        return Vec::new();
    };
    windows
        .labels()
        .into_iter()
        .flat_map(|label| {
            let held = windows.held(&label);
            // 何も持っていない Window は測らない
            let place = held.first().and_then(|_| measure(app, places, &label));
            held.into_iter()
                .filter_map(move |h| Some((SavedTab::of(&h), place?)))
        })
        .collect()
}

/// 書くもの：今 Detached Window にあるタブと、まだ開き直していないタブ（今 Window にあるタブと同じものは除く）。
/// 書く前にも形と範囲を確かめる（測った位置が範囲の外なら、そのタブは書かない）。
fn merge(current: Vec<(SavedTab, Place)>, pending: &[(SavedTab, Place)]) -> Vec<(SavedTab, Place)> {
    let mut out: Vec<(SavedTab, Place)> = Vec::new();
    for (tab, place) in current.into_iter().chain(pending.iter().cloned()) {
        if out.len() >= MAX_WINDOWS {
            break;
        }
        if tab.valid() && place.valid() && !out.iter().any(|(t, _)| *t == tab) {
            out.push((tab, place));
        }
    }
    out
}

/// 今の形を書く。アプリを終えたあとは書かない。`last` は、アプリを終えるときの最後の 1 回（書いたあとは書かない）。
/// 書くのは 1 つずつで、先に測った形が、あとから測った形を上書きしない。
fn save(app: &AppHandle, last: bool) {
    let Some(places) = app.try_state::<Places>() else {
        return;
    };
    if places.lock().quitting {
        return;
    }
    let current = current(app, &places);
    let (seq, entries) = {
        let mut inner = places.lock();
        if inner.quitting {
            return;
        }
        // 最後の 1 回は、測った形の番号を取るのと同時に、もう書かないことにする（ここから先に測った形は書かない）
        if last {
            inner.quitting = true;
        }
        inner.seq += 1;
        // 閉じた Window の、最後に測れた形は忘れる
        if let Some(windows) = app.try_state::<DetachedWindows>() {
            let labels = windows.labels();
            inner.last.retain(|l, _| labels.contains(l));
        }
        (inner.seq, merge(current, &inner.pending))
    };
    let Ok(p) = path(app) else {
        return;
    };
    let mut written = places.written.lock().unwrap_or_else(|e| e.into_inner());
    // あとから測った形を、もう書いた
    if *written > seq {
        return;
    }
    let result = to_json(&entries)
        .map_err(std::io::Error::other)
        .and_then(|body| crate::private_file::write_private(&p, &body));
    match result {
        Ok(()) => *written = seq,
        Err(e) => eprintln!("kisui-terminal: cannot write {}: {e}", p.display()),
    }
}

/// 少し待ってから書く（待っている間に変わったものも、その 1 回で書く）。
fn schedule_save(app: &AppHandle) {
    let Some(places) = app.try_state::<Places>() else {
        return;
    };
    if places.scheduled.swap(true, Ordering::SeqCst) {
        return;
    }
    let app = app.clone();
    std::thread::spawn(move || {
        std::thread::sleep(SAVE_DELAY);
        if let Some(places) = app.try_state::<Places>() {
            places.scheduled.store(false, Ordering::SeqCst);
        }
        save(&app, false);
    });
}

/// Window `label` が動いた・大きさが変わった（main.rs）。Detached Window なら、少し待ってから書く。
pub fn on_window_changed(app: &AppHandle, label: &str) {
    if crate::detached_window::is_detached(app, label) {
        schedule_save(app);
    }
}

/// アプリを終える（main.rs。Main Window が閉じた・終える頼みが来た・終わる直前。Detached Window を閉じる前に呼ぶ）。今の形を書き、
/// そのあとは書かない（閉じていく Detached Window で、覚えたものを消さない）。
pub fn on_quit(app: &AppHandle) {
    save(app, true);
}

/// 前の起動で Detached Window にあって、まだ開き直していないタブ（Main Window の画面が、起動のあとに聞く）。
/// 位置と大きさは渡さない（native 側が Window を作るときに使う）。
#[tauri::command]
pub fn detached_saved(webview: Webview, app: AppHandle) -> Result<Vec<SavedTab>, String> {
    from_main(&webview)?;
    let places = app.try_state::<Places>().ok_or("no places")?;
    let tabs = places
        .lock()
        .pending
        .iter()
        .map(|(t, _)| t.clone())
        .collect();
    Ok(tabs)
}

/// まだ開き直していないタブ `tab` を捨てる（タブが無くなっていた・開き直せなかった）。覚えていなければ何もしない。
#[tauri::command]
pub fn detached_saved_drop(webview: Webview, app: AppHandle, tab: SavedTab) -> Result<(), String> {
    from_main(&webview)?;
    let places = app.try_state::<Places>().ok_or("no places")?;
    let dropped = {
        let mut inner = places.lock();
        let before = inner.pending.len();
        inner.pending.retain(|(t, _)| *t != tab);
        inner.pending.len() != before
    };
    if dropped {
        schedule_save(&app);
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn place(x: f64, y: f64, width: f64, height: f64) -> Place {
        Place {
            x,
            y,
            width,
            height,
        }
    }

    fn browser(id: &str) -> SavedTab {
        SavedTab::Browser { id: id.into() }
    }

    #[test]
    fn the_file_round_trips() {
        let entries = vec![
            (browser("t1"), place(10.0, 20.0, 800.0, 600.0)),
            (
                SavedTab::Terminal {
                    machine: "@local".into(),
                    workspace: "w3".into(),
                },
                place(-1200.0, 0.0, 1000.0, 700.0),
            ),
            (
                SavedTab::Database { id: "dbabc".into() },
                place(0.0, 0.0, 640.0, 480.0),
            ),
        ];
        let body = to_json(&entries).unwrap();
        assert_eq!(parse(&body), entries);
        // 画面の TabRef と同じ種類の名前。ラベルは書かない
        let text = String::from_utf8(body).unwrap();
        assert!(text.contains(r#""kind":"term""#), "{text}");
        assert!(!text.contains("detached-"), "{text}");
    }

    /// 手で書き換えたファイル：形や範囲が外れたものは読まない。ほかは残す。
    #[test]
    fn bad_entries_are_dropped() {
        let text = r#"{"version":1,"windows":[
            {"tab":{"kind":"browser","id":"ok"},"x":0,"y":0,"width":800,"height":600},
            {"tab":{"kind":"browser","id":"../x"},"x":0,"y":0,"width":800,"height":600},
            {"tab":{"kind":"db","id":""},"x":0,"y":0,"width":800,"height":600},
            {"tab":{"kind":"term","machine":"a\nb","workspace":"w"},"x":0,"y":0,"width":800,"height":600},
            {"tab":{"kind":"term","machine":"m","workspace":"w"},"x":1e9,"y":0,"width":800,"height":600},
            {"tab":{"kind":"db","id":"d1"},"x":0,"y":0,"width":10,"height":600},
            {"tab":{"kind":"db","id":"d2"},"x":0,"y":0,"width":800,"height":1e6},
            {"tab":{"kind":"db","id":"d3"},"x":0,"y":0,"width":800,"height":600,"label":"main"},
            {"tab":{"kind":"browser","id":"ok"},"x":5,"y":5,"width":800,"height":600},
            {"tab":{"kind":"window","id":"x"},"x":0,"y":0,"width":800,"height":600}
        ]}"#;
        assert_eq!(
            parse(text.as_bytes()),
            [
                (browser("ok"), place(0.0, 0.0, 800.0, 600.0)),
                // ラベルを書いてあっても読まない（native 側が作り直す）
                (
                    SavedTab::Database { id: "d3".into() },
                    place(0.0, 0.0, 800.0, 600.0)
                ),
            ]
        );
    }

    #[test]
    fn broken_or_other_versions_are_empty() {
        assert_eq!(parse(b"not json"), []);
        assert_eq!(parse(br#"{"version":2,"windows":[]}"#), []);
        let many: Vec<_> = (0..100)
            .map(|i| (browser(&format!("t{i}")), place(0.0, 0.0, 800.0, 600.0)))
            .collect();
        assert_eq!(parse(&to_json(&many).unwrap()).len(), MAX_WINDOWS);
    }

    #[test]
    fn a_visible_place_is_kept() {
        let monitors = [
            place(0.0, 0.0, 1920.0, 1080.0),
            place(1920.0, 0.0, 2560.0, 1440.0),
        ];
        let p = place(2000.0, 100.0, 1000.0, 700.0);
        assert_eq!(fit(p, &monitors), p);
        // 一部がはみ出していても、題名の棒がつかめれば、そのまま
        let p = place(-300.0, 50.0, 1000.0, 700.0);
        assert_eq!(fit(p, &monitors), p);
    }

    /// 前のモニターがもう無い：主のモニターの真ん中に、入る大きさで置き直す。
    #[test]
    fn a_place_off_every_monitor_is_moved_to_the_first() {
        let monitors = [place(0.0, 25.0, 1440.0, 875.0)];
        // 外したモニターの上にあった
        assert_eq!(
            fit(place(1920.0, 100.0, 1000.0, 700.0), &monitors),
            place(220.0, 112.5, 1000.0, 700.0)
        );
        // 題名の棒が画面の上の外
        assert_eq!(
            fit(place(100.0, 0.0, 1000.0, 700.0), &monitors),
            place(220.0, 112.5, 1000.0, 700.0)
        );
        // 左右に、つかめる幅が残っていない
        assert!(!visible(&place(-950.0, 100.0, 1000.0, 700.0), &monitors));
        // モニターより大きければ、モニターの大きさにする
        assert_eq!(
            fit(place(5000.0, 5000.0, 3000.0, 2000.0), &monitors),
            place(0.0, 25.0, 1440.0, 875.0)
        );
        // モニターが分からなければ、そのまま
        let p = place(5000.0, 5000.0, 800.0, 600.0);
        assert_eq!(fit(p, &[]), p);
    }

    /// 書くのは、今 Window にあるタブと、まだ開き直していないタブ。同じタブは今の形を使う。
    #[test]
    fn current_windows_and_pending_tabs_are_written() {
        let now = vec![(browser("a"), place(1.0, 2.0, 800.0, 600.0))];
        let pending = vec![
            (browser("a"), place(9.0, 9.0, 900.0, 900.0)),
            (browser("b"), place(3.0, 4.0, 800.0, 600.0)),
        ];
        assert_eq!(
            merge(now, &pending),
            [
                (browser("a"), place(1.0, 2.0, 800.0, 600.0)),
                (browser("b"), place(3.0, 4.0, 800.0, 600.0)),
            ]
        );
        // 範囲の外の形は書かない
        assert_eq!(
            merge(vec![(browser("c"), place(0.0, 0.0, 50.0, 50.0))], &[]),
            []
        );
    }

    /// 測った形は、範囲の中に入れてから覚える（とても小さくした Window も開き直す）。
    #[test]
    fn measured_places_are_clamped_into_range() {
        let p = place(-2e5, 10.0, 50.0, 1e6).clamp();
        assert_eq!(p, place(-MAX_COORD, 10.0, MIN_SIZE, MAX_SIZE));
        assert!(p.valid());
    }

    #[test]
    fn saved_tabs_match_the_tabs_windows_hold() {
        for held in [
            Held::Browser("t1".into()),
            Held::Terminal {
                machine: "m".into(),
                workspace: "w".into(),
            },
            Held::Database("d".into()),
        ] {
            assert_eq!(SavedTab::of(&held).held(), held);
        }
    }
}
