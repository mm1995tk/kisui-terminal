//! Workspace context（#607）。ワークスペースごとに覚える、作業に使う URL と、ほかのフォルダへのパス。
//! Window のある PC のデータのフォルダの `workspace-context.json` に覚える（ブックマークの `browser-bookmarks.json` と同じ場所。
//! フォルダは 0700、ファイルは 0600）。
//! 並び・足す・消すは画面（`app/src/features/workspace-context/`）が決め、ここは確かめて読む・書くだけ。
//!
//! ファイルは手で書き換えられるので、読むときにも確かめる：ワークスペースの id の形、ワークスペースと項目の数の上限、
//! 項目 1 つずつ（URL は `parse_url` に通るもの、パスは絶対パスか `~`・`~/…`、どれも制御文字が無く長すぎない）。
//! 確かめに通らない項目は捨てる（ファイルそのものが読めない・JSON でない・版が違うときは、空にせずに断る。`load`）。パスが今もフォルダかは、ここでは確かめない（開くときに、そのマシンの `kisui serve` が確かめる）。

use std::collections::BTreeMap;
use std::fs;
use std::io::ErrorKind;
use std::path::{Path, PathBuf};
use std::sync::Mutex;

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager, Webview};

use crate::caller::from_main;
use crate::open_url::parse_url;

/// 覚えるファイル（データのフォルダの中）。
const FILE: &str = "workspace-context.json";
/// 覚えるファイルの形式の版。
const FORMAT_VERSION: u32 = 1;
/// 覚えるワークスペースの数の上限。
const MAX_WORKSPACES: usize = 2000;
/// ワークスペース 1 つの項目の数の上限。
pub const MAX_ITEMS: usize = 200;
/// URL・パス・マシン・題の長さの上限（バイト）。
const MAX_URL: usize = 4096;
const MAX_PATH: usize = 4096;
const MAX_MACHINE: usize = 1024;
const MAX_TITLE: usize = 1024;

/// 項目 1 つ。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "lowercase")]
pub enum Item {
    /// URL（http か https）
    Url {
        url: String,
        #[serde(default)]
        title: String,
    },
    /// フォルダへのパス。machine は、そのパスがあるマシン（`@local` か ssh の行き先）。
    /// path は絶対パスか、`~`・`~/…`（開くときに、そのマシンの `kisui serve` がホームに直す）
    Path {
        machine: String,
        path: String,
        #[serde(default)]
        title: String,
    },
}

type Stored = BTreeMap<String, Vec<Item>>;

#[derive(Serialize)]
struct StoredFile<'a> {
    version: u32,
    workspaces: &'a Stored,
}

#[derive(Deserialize)]
struct LoadedFile {
    version: u32,
    #[serde(default)]
    workspaces: BTreeMap<String, Vec<serde_json::Value>>,
}

/// 読んで・書き換えて・書く間、ほかの書き込みを待たせる（2 つの書き込みが、互いの分を消さないように）。
static WRITING: Mutex<()> = Mutex::new(());

fn path(app: &AppHandle) -> Result<PathBuf, String> {
    app.path()
        .app_data_dir()
        .map(|d| d.join(FILE))
        .map_err(|e| e.to_string())
}

fn has_control(s: &str) -> bool {
    s.chars().any(|c| c.is_control())
}

/// Window のワークスペースの id の形か（`g` と英数字 10 字。画面の `newGwsId` が振る形）。
fn valid_workspace(id: &str) -> bool {
    let b = id.as_bytes();
    b.len() == 11
        && b[0] == b'g'
        && b[1..]
            .iter()
            .all(|c| c.is_ascii_digit() || c.is_ascii_lowercase())
}

/// 覚えてよいパスの形か（絶対パスか、`~`・`~/…`。`~user` の形と相対パスは断る）。
fn valid_path(p: &str) -> bool {
    !p.is_empty()
        && p.len() <= MAX_PATH
        && !has_control(p)
        && (p.starts_with('/') || p == "~" || p.starts_with("~/"))
}

/// 覚えてよい項目か。
fn valid(item: &Item) -> bool {
    let title_ok = |t: &str| t.len() <= MAX_TITLE && !has_control(t);
    match item {
        Item::Url { url, title } => {
            // parse_url は前後の空白を落として確かめるので、空白の付いたものは先に断る（覚えたものと開くものを同じにする）
            title_ok(title) && url.len() <= MAX_URL && url.trim() == url && parse_url(url).is_ok()
        }
        Item::Path {
            machine,
            path,
            title,
        } => {
            title_ok(title)
                && !machine.is_empty()
                && machine.len() <= MAX_MACHINE
                && !has_control(machine)
                && valid_path(path)
        }
    }
}

/// 覚えた Workspace context を読む。ファイルが無いときだけ空。
/// 読めない・JSON でない・版が違うときは、空にせずに断る（`replace` は、読んだものに 1 つのワークスペースの分を入れて
/// 全部を書き直すので、空として扱うと、次に覚えたときに、ほかのワークスペースの分が全部消える。
/// 新しい版が書いたファイルを、古い版が消すことにもなる）。
/// id の形が違うワークスペースと、確かめに通らない項目は捨てる。項目が残らないワークスペースも出さない。
pub fn load(path: &Path) -> Result<Stored, String> {
    let text = match fs::read(path) {
        Ok(b) => b,
        Err(e) if e.kind() == ErrorKind::NotFound => return Ok(Stored::new()),
        Err(e) => return Err(format!("cannot read {}: {e}", path.display())),
    };
    let f = serde_json::from_slice::<LoadedFile>(&text)
        .map_err(|e| format!("{} is not valid: {e}", path.display()))?;
    if f.version != FORMAT_VERSION {
        return Err(format!(
            "{} has format version {} (this kisui-terminal reads version {FORMAT_VERSION})",
            path.display(),
            f.version
        ));
    }
    let mut out = Stored::new();
    for (id, raw) in f.workspaces {
        if out.len() >= MAX_WORKSPACES {
            break;
        }
        if !valid_workspace(&id) {
            continue;
        }
        let items: Vec<Item> = raw
            .into_iter()
            .filter_map(|v| serde_json::from_value::<Item>(v).ok())
            .filter(valid)
            .take(MAX_ITEMS)
            .collect();
        if !items.is_empty() {
            out.insert(id, items);
        }
    }
    Ok(out)
}

/// 覚える（自分だけが読めるファイル。書きかけを残さないよう、別の名前に書いてから置き換える）。
fn save(path: &Path, all: &Stored) -> std::io::Result<()> {
    let body = serde_json::to_vec(&StoredFile {
        version: FORMAT_VERSION,
        workspaces: all,
    })
    .map_err(std::io::Error::other)?;
    crate::browser::write_private(path, &body)
}

/// ワークスペース workspace の項目を items に置き換えて覚える（空なら、そのワークスペースの分を消す）。
/// ほかのワークスペースの分は、ファイルから読み直したものを残す。確かめに通らなければ、何も書かずに断る。
/// 今のファイルを読めないとき（`load` が断るとき）も、何も書かずに断る（ファイルは元のまま残る）。
pub fn replace(path: &Path, workspace: &str, items: Vec<Item>) -> Result<(), String> {
    if !valid_workspace(workspace) {
        return Err("invalid workspace".into());
    }
    if items.len() > MAX_ITEMS {
        return Err(format!("too many items (at most {MAX_ITEMS})"));
    }
    if !items.iter().all(valid) {
        return Err("invalid item".into());
    }
    let _writing = WRITING.lock().unwrap_or_else(|e| e.into_inner());
    let mut all = load(path)?;
    if items.is_empty() {
        all.remove(workspace);
    } else {
        if !all.contains_key(workspace) && all.len() >= MAX_WORKSPACES {
            return Err(format!(
                "too many workspaces in {} (at most {MAX_WORKSPACES})",
                path.display()
            ));
        }
        all.insert(workspace.to_string(), items);
    }
    save(path, &all).map_err(|e| e.to_string())
}

/// 覚えた Workspace context（ワークスペースの id → 項目）。
#[tauri::command]
pub fn workspace_context_load(app: AppHandle, webview: Webview) -> Result<Stored, String> {
    from_main(&webview)?;
    load(&path(&app)?)
}

/// ワークスペース 1 つの Workspace context を覚える（そのワークスペースの分を丸ごと置き換える）。
#[tauri::command(async)]
pub fn workspace_context_save(
    app: AppHandle,
    webview: Webview,
    workspace: String,
    items: Vec<Item>,
) -> Result<(), String> {
    from_main(&webview)?;
    replace(&path(&app)?, &workspace, items)
}

#[cfg(test)]
mod tests {
    use super::*;

    const WS: &str = "g0123456789";
    const WS2: &str = "gabcdefghij";

    fn temp_dir(name: &str) -> PathBuf {
        let d = std::env::temp_dir().join(format!(
            "kisui-workspace-context-{name}-{}",
            std::process::id()
        ));
        let _ = fs::remove_dir_all(&d);
        d
    }

    fn url(url: &str, title: &str) -> Item {
        Item::Url {
            url: url.into(),
            title: title.into(),
        }
    }

    fn dir(machine: &str, path: &str, title: &str) -> Item {
        Item::Path {
            machine: machine.into(),
            path: path.into(),
            title: title.into(),
        }
    }

    #[test]
    fn round_trip_in_a_private_file() {
        let d = temp_dir("rt");
        let p = d.join("sub").join(FILE);
        assert_eq!(load(&p), Ok(Stored::new()));
        let one = vec![
            url("https://example.com/docs", "Docs"),
            dir("@local", "/srv/data", ""),
            dir("dev.example", "~/work", "work"),
        ];
        let two = vec![url("http://localhost:3000/", "")];
        replace(&p, WS, one.clone()).unwrap();
        replace(&p, WS2, two.clone()).unwrap();
        let got = load(&p).unwrap();
        assert_eq!(got.get(WS), Some(&one));
        assert_eq!(got.get(WS2), Some(&two));
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            let mode = |x: &Path| fs::metadata(x).unwrap().permissions().mode() & 0o777;
            assert_eq!(mode(&p), 0o600);
            assert_eq!(mode(p.parent().unwrap()), 0o700);
        }
        // 空にすると、そのワークスペースの分だけ消える
        replace(&p, WS, Vec::new()).unwrap();
        let got = load(&p).unwrap();
        assert_eq!(got.get(WS), None);
        assert_eq!(got.get(WS2), Some(&two));
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn only_safe_items_are_valid() {
        assert!(valid(&url("https://a.example/", "A")));
        assert!(valid(&url("http://localhost:3000/x?y=1", "")));
        // http と https だけ
        for bad in [
            "javascript:alert(1)",
            "file:///etc/passwd",
            "ftp://a.example/",
            "a.example",
            "",
        ] {
            assert!(!valid(&url(bad, "")), "{bad}");
        }
        // ユーザー名とパスワード入り・制御文字入り・前後の空白・長すぎるもの
        assert!(!valid(&url("https://user:pw@a.example/", "")));
        assert!(!valid(&url("https://user@a.example/", "")));
        assert!(!valid(&url("https://a.example/\n", "")));
        assert!(!valid(&url("https://a.example/\u{7}x", "")));
        assert!(!valid(&url(" https://a.example/", "")));
        assert!(!valid(&url(
            &format!("https://a.example/{}", "x".repeat(MAX_URL)),
            ""
        )));
        // 題
        assert!(!valid(&url("https://a.example/", "a\nb")));
        assert!(!valid(&url(
            "https://a.example/",
            &"x".repeat(MAX_TITLE + 1)
        )));

        assert!(valid(&dir("@local", "/", "")));
        assert!(valid(&dir("dev.example", "~", "")));
        assert!(valid(&dir("dev.example", "~/a b/c", "t")));
        // 相対パス・~user・空・制御文字入り・長すぎるもの
        for bad in ["", "work", "./work", "../x", "~root", "~root/x", "/a\nb"] {
            assert!(!valid(&dir("@local", bad, "")), "{bad:?}");
        }
        assert!(!valid(&dir(
            "@local",
            &format!("/{}", "x".repeat(MAX_PATH)),
            ""
        )));
        // マシン
        assert!(!valid(&dir("", "/srv", "")));
        assert!(!valid(&dir("a\nb", "/srv", "")));
        assert!(!valid(&dir(&"m".repeat(MAX_MACHINE + 1), "/srv", "")));
        assert!(!valid(&dir("@local", "/srv", "a\tb")));
    }

    #[test]
    fn workspace_ids_have_one_form() {
        assert!(valid_workspace(WS));
        for bad in [
            "",
            "g",
            "g012345678",
            "g01234567890",
            "x0123456789",
            "g01234567A9",
            "g0123-56789",
            "../../../etc",
        ] {
            assert!(!valid_workspace(bad), "{bad:?}");
        }
    }

    #[test]
    fn a_hand_edited_file_is_checked_when_read() {
        let d = temp_dir("edited");
        fs::create_dir_all(&d).unwrap();
        let p = d.join(FILE);
        fs::write(
            &p,
            r#"{"version":1,"workspaces":{
              "g0123456789":[
                {"kind":"url","url":"https://a.example/","title":"A"},
                {"kind":"url","url":"javascript:alert(1)","title":"js"},
                {"kind":"url","url":"https://user:pw@b.example/"},
                {"kind":"path","machine":"@local","path":"relative/dir"},
                {"kind":"path","machine":"@local","path":"~root"},
                {"kind":"path","machine":"dev","path":"~/work"},
                {"kind":"memo","text":"x"},
                "text",
                {"kind":"url"}
              ],
              "not-an-id":[{"kind":"url","url":"https://c.example/"}],
              "gabcdefghij":[{"kind":"url","url":"file:///etc/passwd"}]
            }}"#,
        )
        .unwrap();
        let got = load(&p).unwrap();
        assert_eq!(got.len(), 1);
        assert_eq!(
            got.get(WS),
            Some(&vec![
                url("https://a.example/", "A"),
                dir("dev", "~/work", "")
            ])
        );
        // 項目の数の上限を超えた分は捨てる
        let many: Vec<String> = (0..MAX_ITEMS + 5)
            .map(|i| format!(r#"{{"kind":"url","url":"https://a.example/{i}"}}"#))
            .collect();
        fs::write(
            &p,
            format!(
                r#"{{"version":1,"workspaces":{{"{WS}":[{}]}}}}"#,
                many.join(",")
            ),
        )
        .unwrap();
        assert_eq!(load(&p).unwrap().get(WS).map(Vec::len), Some(MAX_ITEMS));
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn a_save_with_an_unsafe_item_writes_nothing() {
        let d = temp_dir("refuse");
        let p = d.join(FILE);
        replace(&p, WS, vec![url("https://a.example/", "")]).unwrap();
        assert!(replace(&p, WS, vec![url("javascript:alert(1)", "")]).is_err());
        assert!(replace(&p, WS, vec![dir("@local", "work", "")]).is_err());
        assert!(replace(&p, "bad id", vec![url("https://a.example/", "")]).is_err());
        assert!(replace(
            &p,
            WS,
            (0..=MAX_ITEMS)
                .map(|i| url(&format!("https://a.example/{i}"), ""))
                .collect()
        )
        .is_err());
        assert_eq!(
            load(&p).unwrap().get(WS),
            Some(&vec![url("https://a.example/", "")])
        );
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn a_file_that_cannot_be_read_is_never_replaced() {
        let d = temp_dir("unreadable");
        fs::create_dir_all(&d).unwrap();
        let p = d.join(FILE);
        let add = || replace(&p, WS, vec![url("https://a.example/", "")]);
        // JSON でない・版が違う：読むのも覚えるのも断り、ファイルは元のまま
        for body in [
            "{",
            r#"{"version":99,"workspaces":{"gabcdefghij":[{"kind":"memo","text":"x"}]}}"#,
        ] {
            fs::write(&p, body).unwrap();
            assert!(load(&p).is_err(), "{body}");
            assert!(add().is_err(), "{body}");
            assert!(replace(&p, WS, Vec::new()).is_err(), "{body}");
            assert_eq!(fs::read_to_string(&p).unwrap(), body);
        }
        // 読めない（ここでは、同じ名前のフォルダ）：同じく断り、置き換えない
        fs::remove_file(&p).unwrap();
        fs::create_dir(&p).unwrap();
        assert!(load(&p).is_err());
        assert!(add().is_err());
        assert!(p.is_dir());
        // ファイルが無いときだけ、空として始められる
        fs::remove_dir(&p).unwrap();
        assert_eq!(load(&p), Ok(Stored::new()));
        add().unwrap();
        let _ = fs::remove_dir_all(&d);
    }
}
