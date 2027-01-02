//! Workspace context（#607）。ワークスペースごとに覚える、作業に使う URL と、ほかのフォルダへのパス。
//! Window のある PC のデータのフォルダの `workspace-context.json` に覚える（ブックマークの `browser-bookmarks.json` と同じ場所。
//! フォルダは 0700、ファイルは 0600）。
//! 並び・足す・消すは画面（`app/desktop/src/features/workspace_context/`）が決め、ここは確かめて読む・書くだけ。
//!
//! 覚える値（URL・パス・題・Machine の名前）は、どれも「正しい形」の文字列（決まりは `context_rule.rs`。URL は読んで書き戻した
//! 形、パスと題は許す字と 1 つずつの空白だけ）。画面が人に見せる値・覚える値・`kisui workspace context` が出す値を、同じ文字列にする。
//! 値を正しい形に直すのは、ここだけ（`fix`。画面は `workspace_context_fix` で直してもらった値を見せて、それを覚える）。
//! 覚えるとき（`replace`）は直さず、正しい形でないものが 1 つでもあれば、何も書かずに断る。
//!
//! ファイルは手で書き換えられ、前の版が今の決まりに合わない値を書いていることもあるので、読むときに片付ける（`tidy`）：
//! 直せるもの（URL・題の空白）は直し、題だけが合わない項目は題を外し、ほかの合わない項目・読めない項目・id の形が違う
//! ワークスペースの分・数の上限を超えた分は外す。外したものは、元の値のまま、同じフォルダの控え（`workspace-context-dropped.json`）
//! に書いてから、片付けた一覧を書く（`settle`。読む命令 `load_settled` と `replace` の両方が、同じロックの中で通る）。
//! 控えが書けなければ、覚えたファイルには触らない（`replace` は何も書かずに断る）。
//! ファイルそのものが読めない・JSON でない・版が違うときは、空にせずに断る（`read`）。パスが今もフォルダかは、ここでは確かめない
//! （開くときに、そのマシンの `kisui serve` が確かめる）。
//!
//! Global context（#736）は、どのワークスペースにも属さず、どのワークスペースからも読むもの。別のファイル（`global-context.json`）に、
//! 同じ形で覚える（ワークスペースの id の所に `global` だけを書く）。項目の決まり・片付け・控えのファイルは同じ。ファイルを分けて
//! あるので、Global context を知らない前の版の Window が Workspace context を書き直しても、消えない。メモのフォルダも分ける
//! （`global-context-memos`。片方の項目を消したときに、もう片方のメモのファイルを消さないように）。
//!
//! メモ（#612）は Markdown のファイルで、同じデータのフォルダの `workspace-context-memos/<id>.md` に置く（フォルダは 0700、ファイルは 0600）。
//! 項目はメモを id（`m` と 16 進の 16 字）で指し、パスを持たない（ファイルの場所は id から決まる）。保存ファイルを手で書き換えても、
//! 手元の PC のほかのファイルを指せないようにするため。メモのファイルを開くときは、id の形・普通のファイルであること
//! （シンボリックリンクはたどらない。`O_NOFOLLOW`。ハードリンクも断る）・大きさの上限（中身を読む・プレビューするときだけ）を確かめる（`open_memo`）。
//! メモを足した項目を覚えるときに空のファイルを作り、どのワークスペースからも指されなくなったメモのファイルは消す（`replace`）。
//! 書くのは手元のマシンのペインの `$EDITOR`、プレビューは `[gui.context] preview` のコマンド（無ければ、`$EDITOR` が shj なら
//! `shj --preview`、どちらでもなければ中身の文字を画面が一覧の中に出す）。どれも、ペインで動かすコマンド（argv）をここで作り、
//! 画面が手元のマシンの新しい Terminal tab で動かす（`memo_command`）。メモのファイルは、シェルの文字列に埋め込まず、引数（`"$@"`）で渡す。

use std::collections::{BTreeMap, BTreeSet};
use std::fs;
use std::io::{ErrorKind, Read};
use std::path::{Path, PathBuf};
use std::sync::Mutex;
use std::time::{SystemTime, UNIX_EPOCH};

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager, Webview};

use crate::caller::from_main;
use crate::context_rule::{fix_title, fix_url, name_problem, path_problem, Problem};

/// 覚えるファイル（データのフォルダの中）。
const FILE: &str = "workspace-context.json";
/// メモのフォルダ（覚えるファイルと同じフォルダの中）。
const MEMO_DIR: &str = "workspace-context-memos";
/// Global context を覚えるファイル（FILE と同じフォルダの中）。
const GLOBAL_FILE: &str = "global-context.json";
/// Global context のメモのフォルダ。
const GLOBAL_MEMO_DIR: &str = "global-context-memos";
/// Global context を、ワークスペースの id の代わりに指す名前（画面の items.ts の GLOBAL と同じ。ワークスペースの id の形ではない）。
const GLOBAL: &str = "global";
/// メモのファイルの大きさの上限（バイト）。超えるファイルは開かない。
const MAX_MEMO: u64 = 1024 * 1024;
/// 覚えるファイルの形式の版（2 でメモを足した。古い版の Window は 2 のファイルを読まずに断るので、メモの項目を消さない）。
const FORMAT_VERSION: u32 = 2;
/// 読める版（1 は、メモの無い前の版）。
const READABLE_VERSIONS: [u32; 2] = [1, 2];
/// 覚えるワークスペースの数の上限。
const MAX_WORKSPACES: usize = 2000;
/// ワークスペース 1 つの項目の数の上限。
pub const MAX_ITEMS: usize = 200;
/// 読むときに外したものの控え（覚えるファイルと同じフォルダの中）。
const DROPPED_FILE: &str = "workspace-context-dropped.json";
/// 控えの形式の版。
const DROPPED_VERSION: u32 = 1;
/// URL の題の出どころの印（titleFrom）が、ページから取った題であること。
const TITLE_FROM_PAGE: &str = "page";

/// 項目 1 つ。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "lowercase")]
pub enum Item {
    /// URL（http か https）
    Url {
        url: String,
        #[serde(default)]
        title: String,
        /// 題の出どころ。`page`（TITLE_FROM_PAGE）は、今見ているページを登録したとき（リーダーの `R`）にページから取った題
        /// （ページが決めた文で、利用者が付けた題ではない）。無ければ、利用者が付けた題（この印を足す前に覚えた題は、
        /// ページの題のこともある）。題が空のときは付けない
        #[serde(default, rename = "titleFrom", skip_serializing_if = "Option::is_none")]
        title_from: Option<String>,
    },
    /// フォルダへのパス。machine は、そのパスがあるマシン（`@local` か ssh の行き先）。
    /// path は絶対パスか、`~`・`~/…`（開くときに、そのマシンの `kisui serve` がホームに直す）
    Path {
        machine: String,
        path: String,
        #[serde(default)]
        title: String,
    },
    /// Markdown のメモ（#612）。id は `m` と 16 進の 16 字。ファイルはメモのフォルダの `<id>.md`
    Memo {
        id: String,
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

/// workspace（ワークスペースの id か GLOBAL）の項目を覚えるファイル。
fn path(app: &AppHandle, workspace: &str) -> Result<PathBuf, String> {
    app.path()
        .app_data_dir()
        .map(|d| d.join(file_name(workspace)))
        .map_err(|e| e.to_string())
}

/// workspace（ワークスペースの id か GLOBAL）の項目を覚えるファイルの名前。
fn file_name(workspace: &str) -> &'static str {
    if workspace == GLOBAL {
        GLOBAL_FILE
    } else {
        FILE
    }
}

/// path が、Global context を覚えるファイルか。
fn is_global(path: &Path) -> bool {
    path.file_name().is_some_and(|n| n == GLOBAL_FILE)
}

/// ファイル path に書いてよい id か（Global context のファイルは GLOBAL だけ、ほかはワークスペースの id だけ）。
fn valid_id(path: &Path, id: &str) -> bool {
    if is_global(path) {
        id == GLOBAL
    } else {
        valid_workspace(id)
    }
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

/// 項目の、正しい形でない所。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum Field {
    Url,
    Path,
    Machine,
    Title,
    /// 題の出どころの印
    TitleFrom,
    /// メモの id
    Id,
}

/// 項目が正しい形にならない理由（どこが・なぜ）。
pub type Wrong = (Field, Problem);

/// 項目を正しい形に直す（決まりは `context_rule.rs`）。直すのは URL（読んで書き戻した形にする）と題（空白をそろえる）だけ。
/// パス・Machine・メモの id は直さず、正しい形でなければ理由を返す（1 字でも変えると、別のものを指すため）。
/// 題の出どころの印は `page` だけで、題があるときだけ付く（直した題が空なら外す）。
pub fn fix(item: Item) -> Result<Item, Wrong> {
    let title_of = |t: &str| fix_title(t).map_err(|p| (Field::Title, p));
    match item {
        Item::Url {
            url,
            title,
            title_from,
        } => {
            let url = fix_url(&url).map_err(|p| (Field::Url, p))?;
            let title = title_of(&title)?;
            if title_from.as_deref().is_some_and(|f| f != TITLE_FROM_PAGE) {
                return Err((Field::TitleFrom, Problem::Form));
            }
            let title_from = title_from.filter(|_| !title.is_empty());
            Ok(Item::Url {
                url,
                title,
                title_from,
            })
        }
        Item::Path {
            machine,
            path,
            title,
        } => {
            if machine.is_empty() {
                return Err((Field::Machine, Problem::Form));
            }
            if let Some(p) = name_problem(&machine) {
                return Err((Field::Machine, p));
            }
            if let Some(p) = path_problem(&path) {
                return Err((Field::Path, p));
            }
            let title = title_of(&title)?;
            Ok(Item::Path {
                machine,
                path,
                title,
            })
        }
        Item::Memo { id, title } => {
            if !valid_memo_id(&id) {
                return Err((Field::Id, Problem::Form));
            }
            let title = title_of(&title)?;
            Ok(Item::Memo { id, title })
        }
    }
}

/// 覚えてよい項目か（正しい形＝直しても変わらない）。
fn valid(item: &Item) -> bool {
    fix(item.clone()).is_ok_and(|f| f == *item)
}

/// 同じものを指す項目か（同じ URL、同じマシンの同じパス、同じ id のメモ。題は見ない。画面の items.ts の sameItem と同じ）。
fn same_item(a: &Item, b: &Item) -> bool {
    match (a, b) {
        (Item::Url { url: x, .. }, Item::Url { url: y, .. }) => x == y,
        (
            Item::Path {
                machine: m,
                path: x,
                ..
            },
            Item::Path {
                machine: n,
                path: y,
                ..
            },
        ) => m == n && x == y,
        (Item::Memo { id: x, .. }, Item::Memo { id: y, .. }) => x == y,
        _ => false,
    }
}

/// 項目の題（と、その出どころの印）を外す。
fn untitled(mut item: Item) -> Item {
    match &mut item {
        Item::Url {
            title, title_from, ..
        } => {
            title.clear();
            *title_from = None;
        }
        Item::Path { title, .. } | Item::Memo { title, .. } => title.clear(),
    }
    item
}

/// 読むときに外したもの 1 つ（控えに書く）。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Dropped {
    /// ファイルに書いてあったワークスペースの id
    workspace: String,
    /// 外した理由：`title`（題だけを外し、項目は残した）・`invalid`（正しい形に直せない）・`shape`（項目として読めない）・
    /// `duplicate`（同じものがもうある）・`limit`（数の上限を超えた）・`workspace`（ワークスペースの id の形が違う）
    reason: String,
    /// ファイルに書いてあった項目（元の値のまま）
    item: serde_json::Value,
}

/// ファイルを読んで片付けたもの。
#[derive(Debug, Default, PartialEq)]
pub struct Tidied {
    /// 片付けたあとの一覧（どの項目も正しい形）
    pub stored: Stored,
    /// 直した項目の数（URL を書き戻した形にした・題の空白をそろえた）
    pub fixed: usize,
    /// 外したもの（題だけを外したものも）。控えに書く
    pub dropped: Vec<Dropped>,
}

impl Tidied {
    /// 項目ごと外した数。
    fn removed(&self) -> usize {
        self.dropped.iter().filter(|d| d.reason != "title").count()
    }

    /// 題だけを外した数。
    fn untitled(&self) -> usize {
        self.dropped.len() - self.removed()
    }

    /// ファイルが、片付けたあとの一覧と違うか（書き直しが要るか）。
    fn changed(&self) -> bool {
        self.fixed > 0 || !self.dropped.is_empty()
    }
}

/// 読んだファイルの中身を片付ける（何も書かない）。
/// - 直せる項目（URL・題の空白）は直す。直した結果、同じワークスペースの前の項目と同じものになったら、後ろを外す。
/// - 題（か、その出どころの印）だけが合わない項目は、題を外して残す（前の版で覚えた項目と、メモのファイルを失わないため）。
/// - ほかの合わない項目・項目として読めないもの・id の形が違うワークスペースの分・数の上限を超えた分は外す。
fn tidy(f: LoadedFile, valid_id: impl Fn(&str) -> bool) -> Tidied {
    let mut out = Tidied::default();
    for (id, raw) in f.workspaces {
        let whole = if !valid_id(&id) {
            Some("workspace")
        } else if out.stored.len() >= MAX_WORKSPACES {
            Some("limit")
        } else {
            None
        };
        let mut items: Vec<Item> = Vec::new();
        for v in raw {
            let mut drop = |reason: &str, item: serde_json::Value| {
                out.dropped.push(Dropped {
                    workspace: id.clone(),
                    reason: reason.into(),
                    item,
                })
            };
            if let Some(reason) = whole {
                drop(reason, v);
                continue;
            }
            let Ok(item) = serde_json::from_value::<Item>(v.clone()) else {
                drop("shape", v);
                continue;
            };
            // (残す項目, 値を直したか)
            let (kept, fixed) = match fix(item.clone()) {
                Ok(f) => {
                    let fixed = f != item;
                    (f, fixed)
                }
                Err((Field::Title | Field::TitleFrom, _)) => {
                    let bare = untitled(item);
                    match fix(bare.clone()) {
                        Ok(f) => {
                            drop("title", v.clone());
                            let fixed = f != bare;
                            (f, fixed)
                        }
                        Err(_) => {
                            drop("invalid", v);
                            continue;
                        }
                    }
                }
                Err(_) => {
                    drop("invalid", v);
                    continue;
                }
            };
            if items.iter().any(|x| same_item(x, &kept)) {
                drop("duplicate", v);
            } else if items.len() >= MAX_ITEMS {
                drop("limit", v);
            } else {
                out.fixed += usize::from(fixed);
                items.push(kept);
            }
        }
        if !items.is_empty() {
            out.stored.insert(id, items);
        }
    }
    out
}

/// メモの id の形か（`m` と、16 進の小文字・数字 16 字。画面の `newMemoId` が振る形）。
/// この形だけなので、ファイルの名前（`<id>.md`）は、メモのフォルダの外を指せない。
fn valid_memo_id(id: &str) -> bool {
    let b = id.as_bytes();
    b.len() == 17
        && b[0] == b'm'
        && b[1..]
            .iter()
            .all(|c| c.is_ascii_digit() || (b'a'..=b'f').contains(c))
}

/// メモのフォルダ（覚えるファイル `path` と同じフォルダの中）。
fn memo_dir(path: &Path) -> PathBuf {
    path.parent()
        .unwrap_or(Path::new("."))
        .join(if is_global(path) {
            GLOBAL_MEMO_DIR
        } else {
            MEMO_DIR
        })
}

/// メモ id のファイル（id は確かめてあるもの）。
fn memo_file(dir: &Path, id: &str) -> PathBuf {
    dir.join(format!("{id}.md"))
}

/// 覚えている全部のメモの id。
fn memo_ids(all: &Stored) -> BTreeSet<String> {
    all.values()
        .flatten()
        .filter_map(|i| match i {
            Item::Memo { id, .. } => Some(id.clone()),
            _ => None,
        })
        .collect()
}

/// メモのファイルを開く（create なら、無ければ空のファイルを 0600 で作る。中身は消さない）。
/// id の形・メモのフォルダが本物のフォルダであること（シンボリックリンクでない）・ファイルが普通のファイルであること
/// （シンボリックリンクはたどらない。ハードリンクも断る）を確かめる。limit なら、大きさの上限も確かめる（中身を読む・プレビューするとき。
/// 書くときは見ない：上限を超えたメモも、$EDITOR で開いて小さくできるように）。開いたファイルを返す。
fn open_memo(dir: &Path, id: &str, create: bool, limit: bool) -> Result<fs::File, String> {
    use std::os::unix::fs::{MetadataExt, OpenOptionsExt, PermissionsExt};
    if !valid_memo_id(id) {
        return Err("invalid memo id".into());
    }
    if create {
        crate::private_file::create_private_dir(dir)
            .map_err(|e| format!("cannot make {}: {e}", dir.display()))?;
    }
    match fs::symlink_metadata(dir) {
        Ok(m) if m.is_dir() => {}
        Ok(_) => return Err(format!("{} is not a folder", dir.display())),
        Err(e) => return Err(format!("cannot read {}: {e}", dir.display())),
    }
    let p = memo_file(dir, id);
    let mut o = fs::OpenOptions::new();
    o.read(true)
        .custom_flags(libc::O_NOFOLLOW | libc::O_CLOEXEC);
    if create {
        // append：あるファイルの中身を消さない
        o.append(true).create(true).mode(0o600);
    }
    let f = o.open(&p).map_err(|e| match e.raw_os_error() {
        Some(libc::ELOOP) => format!("{} is a symbolic link", p.display()),
        _ => format!("cannot open {}: {e}", p.display()),
    })?;
    let m = f
        .metadata()
        .map_err(|e| format!("cannot read {}: {e}", p.display()))?;
    if !m.is_file() {
        return Err(format!("{} is not a file", p.display()));
    }
    if m.nlink() != 1 {
        return Err(format!("{} has another name (a hard link)", p.display()));
    }
    if limit && m.len() > MAX_MEMO {
        return Err(format!(
            "{} is too large (at most {} KiB)",
            p.display(),
            MAX_MEMO / 1024
        ));
    }
    // umask に関わらず 0600 にする（ほかの人が読める形で残っていたら、狭める）
    if create && m.permissions().mode() & 0o077 != 0 {
        f.set_permissions(fs::Permissions::from_mode(0o600))
            .map_err(|e| format!("cannot change {}: {e}", p.display()))?;
    }
    Ok(f)
}

/// メモのファイルを消す（無ければそのまま。シンボリックリンクなら、たどらずにリンクだけを消す）。
fn remove_memo(dir: &Path, id: &str) {
    if valid_memo_id(id) {
        let _ = fs::remove_file(memo_file(dir, id));
    }
}

/// 覚えたファイルを読んで片付ける（何も書かない）。ファイルが無いときだけ空。
/// 読めない・JSON でない・版が違うときは、空にせずに断る（`replace` は、読んだものに 1 つのワークスペースの分を入れて
/// 全部を書き直すので、空として扱うと、次に覚えたときに、ほかのワークスペースの分が全部消える。
/// 新しい版が書いたファイルを、古い版が消すことにもなる）。
pub fn read(path: &Path) -> Result<Tidied, String> {
    let text = match fs::read(path) {
        Ok(b) => b,
        Err(e) if e.kind() == ErrorKind::NotFound => return Ok(Tidied::default()),
        Err(e) => return Err(format!("cannot read {}: {e}", path.display())),
    };
    let f = serde_json::from_slice::<LoadedFile>(&text)
        .map_err(|e| format!("{} is not valid: {e}", path.display()))?;
    if !READABLE_VERSIONS.contains(&f.version) {
        return Err(format!(
            "{} has format version {} (this kisui-terminal reads version {FORMAT_VERSION} or older)",
            path.display(),
            f.version
        ));
    }
    Ok(tidy(f, |id| valid_id(path, id)))
}

/// 覚える（自分だけが読めるファイル。書きかけを残さないよう、別の名前に書いてから置き換える）。
fn save(path: &Path, all: &Stored) -> std::io::Result<()> {
    let body = serde_json::to_vec(&StoredFile {
        version: FORMAT_VERSION,
        workspaces: all,
    })
    .map_err(std::io::Error::other)?;
    crate::private_file::write_private(path, &body)
}

/// 控えのファイル（覚えるファイル `path` と同じフォルダの中）。
fn dropped_path(path: &Path) -> PathBuf {
    path.parent().unwrap_or(Path::new(".")).join(DROPPED_FILE)
}

/// 控えに書くもの 1 つ（外した時刻を付ける）。
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
struct DroppedEntry {
    /// 外した時刻（1970 年からの秒）
    at: u64,
    #[serde(flatten)]
    dropped: Dropped,
}

#[derive(Serialize, Deserialize)]
struct DroppedFile {
    version: u32,
    dropped: Vec<DroppedEntry>,
}

/// 外したものを、元の値のまま控えに足す（自分だけが読めるファイル）。同じもの（同じワークスペース・理由・値）がもう控えに
/// あれば足さない（控えは書けたのに一覧が書けないことが続いても、読むたびに控えが伸びないように）。
/// 今の控えが読めない・形が違うときは、上書きせずに断る。
fn keep_dropped(file: &Path, dropped: &[Dropped], now: u64) -> Result<(), String> {
    let mut all = match fs::read(file) {
        Ok(b) => match serde_json::from_slice::<DroppedFile>(&b) {
            Ok(f) if f.version == DROPPED_VERSION => f.dropped,
            Ok(f) => {
                return Err(format!(
                    "{} has format version {}",
                    file.display(),
                    f.version
                ))
            }
            Err(e) => return Err(format!("{} is not valid: {e}", file.display())),
        },
        Err(e) if e.kind() == ErrorKind::NotFound => Vec::new(),
        Err(e) => return Err(format!("cannot read {}: {e}", file.display())),
    };
    let before = all.len();
    for d in dropped {
        if !all.iter().any(|x| x.dropped == *d) {
            all.push(DroppedEntry {
                at: now,
                dropped: d.clone(),
            });
        }
    }
    if all.len() == before {
        return Ok(());
    }
    let body = serde_json::to_vec_pretty(&DroppedFile {
        version: DROPPED_VERSION,
        dropped: all,
    })
    .map_err(|e| e.to_string())?;
    crate::private_file::write_private(file, &body)
        .map_err(|e| format!("cannot write {}: {e}", file.display()))
}

fn now() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map_or(0, |d| d.as_secs())
}

/// 片付けで外したもの（`t.dropped`）を控えに書く。`WRITING` を取った中で呼ぶ。書けなければ理由
/// （覚えたファイルには、控えが書けたあとでだけ触る）。
fn settle(path: &Path, t: &Tidied) -> Result<(), String> {
    if t.dropped.is_empty() {
        return Ok(());
    }
    keep_dropped(&dropped_path(path), &t.dropped, now())
}

/// 読む命令の答え。
#[derive(Debug, PartialEq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Loaded {
    /// 片付けたあとの一覧（ワークスペースの id → 項目）
    pub workspaces: Stored,
    #[serde(flatten)]
    pub tidy: TidyReport,
    /// 片付けたものを、まだファイルに書けていない（控えか一覧が書けなかった）。この間、`replace` は断る
    pub pending: bool,
}

/// 片付けの数（読む命令と、覚える命令が答える。画面は、外したものがあれば利用者に知らせる）。
#[derive(Debug, Default, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct TidyReport {
    /// 直した項目の数
    pub fixed: usize,
    /// 項目ごと外した数
    pub dropped: usize,
    /// 題だけを外した数
    pub untitled: usize,
    /// 外したものを書いた控えのファイル（外したものがあるときだけ）
    pub dropped_file: Option<String>,
}

fn report(path: &Path, t: &Tidied) -> TidyReport {
    TidyReport {
        fixed: t.fixed,
        dropped: t.removed(),
        untitled: t.untitled(),
        dropped_file: (!t.dropped.is_empty()).then(|| dropped_path(path).display().to_string()),
    }
}

/// 覚えた Workspace context を読み、片付けが要れば、外したものを控えに書いてから、片付けた一覧をファイルに書く。
/// 片付けるものが無ければ、何も書かない（ふだんはこの道）。控えか一覧が書けなければ、覚えたファイルは元のまま残し、
/// 片付けた一覧（メモリの上だけ）と、書けていない印（pending）を答える（次に読むとき・覚えるときに、やり直す）。
pub fn load_settled(path: &Path) -> Result<Loaded, String> {
    let _writing = WRITING.lock().unwrap_or_else(|e| e.into_inner());
    let t = read(path)?;
    let pending = t.changed() && (settle(path, &t).is_err() || save(path, &t.stored).is_err());
    Ok(Loaded {
        tidy: report(path, &t),
        workspaces: t.stored,
        pending,
    })
}

/// 2 つのファイルを読んだ答えを、1 つにまとめる（id は重ならない。控えのファイルは、どちらも同じ）。
fn merge(mut a: Loaded, b: Loaded) -> Loaded {
    a.workspaces.extend(b.workspaces);
    a.tidy.fixed += b.tidy.fixed;
    a.tidy.dropped += b.tidy.dropped;
    a.tidy.untitled += b.tidy.untitled;
    a.tidy.dropped_file = a.tidy.dropped_file.or(b.tidy.dropped_file);
    a.pending |= b.pending;
    a
}

/// ワークスペース workspace（Global context のファイルでは GLOBAL）の項目を items に置き換えて覚える（空なら、そのワークスペースの分を消す）。
/// ほかのワークスペースの分は、ファイルから読み直して片付けたものを残す。items に正しい形でないものがあれば、
/// 何も書かずに断る（ここでは直さない）。今のファイルを読めないとき（`read` が断るとき）も、何も書かずに断る。
/// 読んだファイルに片付けるものがあれば、外したものを先に控えに書く。控えが書けなければ、何も書かずに断る
/// （外したものを、控えの無いまま失わないため）。
/// メモ（#612）：新しく指されたメモは、覚える前に空のファイルを作る（作れなければ、何も書かずに断る）。覚えたあとで、
/// このワークスペースから外れ、ほかのどのワークスペースからも指されなくなったメモのファイルを消す
/// （片付けで外した項目のメモのファイルは消さない）。
pub fn replace(path: &Path, workspace: &str, items: Vec<Item>) -> Result<TidyReport, String> {
    if !valid_id(path, workspace) {
        return Err("invalid workspace".into());
    }
    if items.len() > MAX_ITEMS {
        return Err(format!("too many items (at most {MAX_ITEMS})"));
    }
    if !items.iter().all(valid) {
        return Err("invalid item".into());
    }
    let _writing = WRITING.lock().unwrap_or_else(|e| e.into_inner());
    let t = read(path)?;
    settle(path, &t).map_err(|e| {
        format!("some saved items do not follow the rules and must be set aside first, but that failed: {e}")
    })?;
    let told = report(path, &t);
    let mut all = t.stored;
    let before = memo_ids(&all);
    let dir = memo_dir(path);
    for i in &items {
        if let Item::Memo { id, .. } = i {
            if !before.contains(id) {
                open_memo(&dir, id, true, true)?;
            }
        }
    }
    let left: Vec<String> = all
        .get(workspace)
        .map(|old| {
            old.iter()
                .filter_map(|i| match i {
                    Item::Memo { id, .. } => Some(id.clone()),
                    _ => None,
                })
                .collect()
        })
        .unwrap_or_default();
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
    save(path, &all).map_err(|e| e.to_string())?;
    let after = memo_ids(&all);
    for id in left.iter().filter(|id| !after.contains(*id)) {
        remove_memo(&dir, id);
    }
    Ok(told)
}

/// メモを開くときに、ペインで動かすもの（#612）。
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(tag = "kind", rename_all = "lowercase")]
pub enum MemoOpen {
    /// 手元のマシンの新しい Terminal tab で、この argv を動かす（最初の語は絶対パス）。
    /// close_on_exit なら、終わればタブを閉じて、足す前に出していたタブへ戻る（エディタ：`$EDITOR` と `shj --preview`）。
    /// でなければ、出力を読めるように、終わってもタブを残す（`[gui.context] preview` のコマンド。出力だけ出して終わるものもある）
    Run {
        argv: Vec<String>,
        #[serde(rename = "closeOnExit")]
        close_on_exit: bool,
    },
    /// プレビューのコマンドが無く、`$EDITOR` が shj でもない：中身の文字（画面が、描かずにそのまま出す）
    Text { text: String },
}

/// 書く・プレビューする、のどちらか。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum MemoMode {
    Edit,
    Preview,
}

/// ペインで動かすシェル。argv の最初の語は絶対パスに決まっている（kisui serve の決まり）。
const SH: &str = "/bin/sh";

/// `$EDITOR` でファイル file を開く argv。`$EDITOR` は、git と同じく、シェルの文字列として動かす（`code --wait` のように
/// 引数を書ける）。file はその文字列に埋め込まず、`"$@"` で渡す。
fn edit_argv(editor: &str, file: &str) -> Vec<String> {
    vec![
        SH.into(),
        "-c".into(),
        format!("{editor} \"$@\""),
        "sh".into(),
        file.into(),
    ]
}

/// `[gui.context] preview` の語（config.rs の `preview_words` が分けたもの）で、file をプレビューする argv。
/// 分けたあとの語の `{file}` を file に置き換える（`{file}` がどの語にも無ければ、最後の語として足す）。
/// 語は `exec "$@"` の引数で渡すので、どの字もシェルに読まれない（最初の語のコマンドは PATH から探す）。
fn preview_argv(words: &[String], file: &str) -> Vec<String> {
    let mut argv: Vec<String> = vec![SH.into(), "-c".into(), "exec \"$@\"".into(), "sh".into()];
    argv.extend(
        words
            .iter()
            .map(|w| w.replace(crate::config::FILE_SLOT, file)),
    );
    if !words.iter().any(|w| w.contains(crate::config::FILE_SLOT)) {
        argv.push(file.into());
    }
    argv
}

/// `$EDITOR` が shj か（最初の語の、最後の `/` の後ろが `shj`）。
fn editor_is_shj(editor: &str) -> bool {
    editor
        .split_whitespace()
        .next()
        .and_then(|w| w.rsplit('/').next())
        == Some("shj")
}

/// `$EDITOR` の shj で、file を Markdown のプレビュー付きで開く argv（`shj --preview <file>`。shijimi-editor の起動の引数）。
/// `--preview` を知らない古い shj（v0.12.0 まで）は、`--preview` をファイルの名前として扱い、メモでなく空のバッファを開くので、
/// ペインの中で、その shj の `--help` に `--preview` が書いてあるかを先に見る。書いていなければ、`--preview` を付けずにメモを
/// 開く（プレビューはその中の `Space m` で出せる）。確かめるのはペインの中なので、ペインの PATH の shj（kisui serve が先頭に
/// 足す同梱の shj）と同じものを見る。
fn shj_preview_argv(editor: &str, file: &str) -> Vec<String> {
    vec![
        SH.into(),
        "-c".into(),
        format!(
            "if {editor} --help </dev/null 2>/dev/null | grep -q -F -e --preview; then {editor} --preview \"$@\"; else {editor} \"$@\"; fi"
        ),
        "sh".into(),
        file.into(),
    ]
}

/// メモを開くのに、ペインで動かすもの（Text のときは中身を読む前の印として空の文字）。
/// preview は `[gui.context] preview` の語、editor は `$EDITOR`（要るときだけ聞く）。
fn memo_command(
    mode: MemoMode,
    file: &str,
    preview: Option<&[String]>,
    editor: impl FnOnce() -> Result<String, String>,
) -> Result<MemoOpen, String> {
    match (mode, preview) {
        (MemoMode::Preview, Some(words)) => Ok(MemoOpen::Run {
            argv: preview_argv(words, file),
            close_on_exit: false,
        }),
        (MemoMode::Edit, _) => Ok(MemoOpen::Run {
            argv: edit_argv(&editor()?, file),
            close_on_exit: true,
        }),
        (MemoMode::Preview, None) => {
            let e = editor()?;
            Ok(if editor_is_shj(&e) {
                MemoOpen::Run {
                    argv: shj_preview_argv(&e, file),
                    close_on_exit: true,
                }
            } else {
                MemoOpen::Text {
                    text: String::new(),
                }
            })
        }
    }
}

/// 手元のマシンの `$EDITOR`。ペインのシェル（`[server] shell`、無ければ `$SHELL`）にログインシェルとして聞く
/// （Finder から起動した macOS の Window は、シェルの環境変数を引き継がないため。fish でも同じ聞き方で通る。locate.rs）。
/// 聞けなければ Window の `$EDITOR`、それも無ければ `vi`。制御文字を含むものは使わない。
fn local_editor(shell: Option<&str>) -> Result<String, String> {
    let home = std::env::var("HOME").ok();
    let shell: Option<PathBuf> = match shell {
        Some(s) => match (s.strip_prefix("~/"), home.as_deref()) {
            (Some(rest), Some(h)) => Some(Path::new(h).join(rest)),
            (Some(_), None) => None,
            (None, _) => Some(PathBuf::from(s)),
        },
        None => std::env::var_os("SHELL").map(PathBuf::from),
    };
    let asked = shell
        .and_then(|s| {
            crate::locate::ask_login_shell_var(&s, "EDITOR", crate::locate::LOGIN_SHELL_TIMEOUT)
        })
        .and_then(|v| v.into_string().ok());
    let editor = asked
        .or_else(|| std::env::var("EDITOR").ok())
        .map(|e| e.trim().to_string())
        .filter(|e| !e.is_empty())
        .unwrap_or_else(|| "vi".into());
    if editor.chars().any(char::is_control) {
        return Err("$EDITOR has a control character".into());
    }
    Ok(editor)
}

/// メモ id を開く（#612）。id が覚えたどれかのワークスペースにあり、ファイルが確かめに通るときだけ。
/// 書く（Edit）なら `$EDITOR`、プレビュー（Preview）なら `[gui.context] preview` か `shj --preview` の argv。
/// どちらも無ければ、中身の文字（UTF-8 でない所は置き換える）。設定は開くたびに手元の設定のフォルダから読み直す。
fn open_memo_for(
    path: &Path,
    id: &str,
    mode: MemoMode,
    preview: Option<&[String]>,
    editor: impl FnOnce() -> Result<String, String>,
) -> Result<MemoOpen, String> {
    if !valid_memo_id(id) {
        return Err("invalid memo id".into());
    }
    if !memo_ids(&read(path)?.stored).contains(id) {
        return Err("the memo is not in the Workspace context".into());
    }
    let dir = memo_dir(path);
    let mut f = open_memo(&dir, id, true, mode == MemoMode::Preview)?;
    let file = memo_file(&dir, id);
    let file = file
        .to_str()
        .ok_or_else(|| format!("{} is not UTF-8", file.display()))?;
    match memo_command(mode, file, preview, editor)? {
        MemoOpen::Text { .. } => {
            let mut b = Vec::new();
            (&mut f)
                .take(MAX_MEMO)
                .read_to_end(&mut b)
                .map_err(|e| format!("cannot read {file}: {e}"))?;
            Ok(MemoOpen::Text {
                text: String::from_utf8_lossy(&b).into_owned(),
            })
        }
        run => Ok(run),
    }
}

/// 覚えた Workspace context と Global context（id が GLOBAL）。片付けたあとの一覧と、片付けの数。片付けが要るときはファイルに書くので、
/// メインのスレッドを止めない形にする。
#[tauri::command(async)]
pub fn workspace_context_load(app: AppHandle, webview: Webview) -> Result<Loaded, String> {
    from_main(&webview)?;
    Ok(merge(
        load_settled(&path(&app, "")?)?,
        load_settled(&path(&app, GLOBAL)?)?,
    ))
}

/// ワークスペース 1 つの Workspace context か、Global context（workspace が GLOBAL）を覚える（その分を丸ごと置き換える）。
/// 答えは、覚える前に読んだファイルの片付けの数。
#[tauri::command(async)]
pub fn workspace_context_save(
    app: AppHandle,
    webview: Webview,
    workspace: String,
    items: Vec<Item>,
) -> Result<TidyReport, String> {
    from_main(&webview)?;
    replace(&path(&app, &workspace)?, &workspace, items)
}

/// `workspace_context_fix` の答え：直した項目か、直せない所と理由。
#[derive(Debug, PartialEq, Serialize)]
#[serde(untagged)]
pub enum Fixed {
    Item { item: Item },
    Wrong { field: Field, problem: Problem },
}

/// 項目を正しい形に直す（何も覚えない）。画面は、足す・直す項目をこれに通し、答えた値を人に見せて、それを覚える。
#[tauri::command]
pub fn workspace_context_fix(webview: Webview, item: Item) -> Result<Fixed, String> {
    from_main(&webview)?;
    Ok(match fix(item) {
        Ok(item) => Fixed::Item { item },
        Err((field, problem)) => Fixed::Wrong { field, problem },
    })
}

/// ワークスペース workspace の Workspace context か、Global context（workspace が GLOBAL）のメモ id を書く・プレビューするのに、手元のマシンのペインで動かすもの（#612）。
#[tauri::command(async)]
pub fn workspace_context_memo(
    app: AppHandle,
    webview: Webview,
    workspace: String,
    id: String,
    mode: MemoMode,
) -> Result<MemoOpen, String> {
    from_main(&webview)?;
    let cfg = crate::config::load_default()?;
    open_memo_for(
        &path(&app, &workspace)?,
        &id,
        mode,
        cfg.memo_preview.as_deref(),
        || local_editor(cfg.local_terminal.shell.as_deref()),
    )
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
            title_from: None,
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
    fn the_global_context_is_kept_apart_from_the_workspaces() {
        let d = temp_dir("global");
        let p = d.join(file_name(WS));
        let g = d.join(file_name(GLOBAL));
        assert_ne!(p, g);
        let id = "m0123456789abcdef";
        let mine = vec![url("https://example.com/", "mine"), memo(id, "")];
        let all = vec![url("https://example.com/", "all"), memo(id, "")];
        replace(&p, WS, mine.clone()).unwrap();
        replace(&g, GLOBAL, all.clone()).unwrap();
        // 互いのファイルに、互いの id は書けない
        assert!(replace(&p, GLOBAL, all.clone()).is_err());
        assert!(replace(&g, WS, mine.clone()).is_err());
        let got = merge(load_settled(&p).unwrap(), load_settled(&g).unwrap());
        assert_eq!(got.workspaces.get(WS), Some(&mine));
        assert_eq!(got.workspaces.get(GLOBAL), Some(&all));
        assert!(!got.pending);
        // 片方の項目を全部消しても、もう片方の項目とメモのファイルは残る
        replace(&p, WS, Vec::new()).unwrap();
        assert!(!memo_file(&memo_dir(&p), id).exists());
        assert!(memo_file(&memo_dir(&g), id).exists());
        assert_eq!(load(&g).unwrap().get(GLOBAL), Some(&all));
        // 手で書き換えたファイルの、違う id の分は外す
        write_file(
            &g,
            &format!(r#"{{"{WS}":[{{"kind":"url","url":"https://a.example/"}}]}}"#),
        );
        let l = merge(load_settled(&p).unwrap(), load_settled(&g).unwrap());
        assert!(l.workspaces.is_empty());
        assert_eq!(l.tidy.dropped, 1);
        assert!(l.tidy.dropped_file.is_some());
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn only_items_in_the_right_form_are_valid() {
        // 字と空白の決まりの細かい所は、3 か所で同じ表（app/core/contextrule/cases.json）で確かめる（context_rule.rs）
        assert!(valid(&url("https://a.example/", "A")));
        assert!(valid(&url("http://localhost:3000/x?y=1", "")));
        // http と https だけ。ユーザー名とパスワード入り・制御文字入り・前後の空白・長すぎるもの
        for bad in [
            "javascript:alert(1)",
            "file:///etc/passwd",
            "ftp://a.example/",
            "a.example",
            "",
            "https://user:pw@a.example/",
            "https://user@a.example/",
            "https://a.example/\n",
            "https://a.example/\u{7}x",
            " https://a.example/",
        ] {
            assert!(!valid(&url(bad, "")), "{bad}");
        }
        assert!(!valid(&url(
            &format!("https://a.example/{}", "x".repeat(4096)),
            ""
        )));
        // 読んで書き戻すと変わる URL は、覚えない（覚えたものと開くものを同じにする）
        for bad in [
            "https://a.example",
            "https://A.example/",
            "https://a.example/a b",
            "https://a.example/x/../y",
        ] {
            assert!(!valid(&url(bad, "")), "{bad}");
        }
        // 題
        for bad in ["a\nb", " a", "a ", "a  b", "a\u{3000}b", "a\u{200b}b"] {
            assert!(!valid(&url("https://a.example/", bad)), "{bad:?}");
        }
        assert!(!valid(&url("https://a.example/", &"x".repeat(251))));

        assert!(valid(&dir("@local", "/", "")));
        assert!(valid(&dir("dev.example", "~", "")));
        assert!(valid(&dir("dev.example", "~/a b/c", "t")));
        // 相対パス・~user・空・制御文字入り・続く空白・末尾の空白・長すぎるもの
        for bad in [
            "", "work", "./work", "../x", "~root", "~root/x", "/a\nb", "/a  b", "/a ",
        ] {
            assert!(!valid(&dir("@local", bad, "")), "{bad:?}");
        }
        assert!(!valid(&dir(
            "@local",
            &format!("/{}", "x".repeat(4096)),
            ""
        )));
        // マシン
        assert!(!valid(&dir("", "/srv", "")));
        assert!(!valid(&dir("a\nb", "/srv", "")));
        assert!(!valid(&dir("dev ", "/srv", "")));
        assert!(!valid(&dir(&"m".repeat(1025), "/srv", "")));
        assert!(!valid(&dir("@local", "/srv", "a\tb")));
    }

    #[test]
    fn an_item_is_fixed_into_the_right_form() {
        // URL は読んで書き戻した形に、題は空白をそろえる
        assert_eq!(
            fix(url(" https://A.example/a b ", "  Design\u{3000}notes\n")),
            Ok(url("https://a.example/a%20b", "Design notes"))
        );
        assert_eq!(
            fix(url("https://a.example", "")),
            Ok(url("https://a.example/", ""))
        );
        // 直した題が空なら、出どころの印を外す
        assert_eq!(
            fix(page_titled(
                "https://a.example/",
                " \t",
                Some(TITLE_FROM_PAGE)
            )),
            Ok(url("https://a.example/", ""))
        );
        assert_eq!(
            fix(page_titled("https://a.example/", "A", Some("user"))),
            Err((Field::TitleFrom, Problem::Form))
        );
        // 見えない字は削らない（直せない）
        assert_eq!(
            fix(url("https://a.example/", "a\u{200b}b")),
            Err((Field::Title, Problem::Chars))
        );
        assert_eq!(
            fix(url("https://user@a.example/", "")),
            Err((Field::Url, Problem::Userinfo))
        );
        // パスと Machine は直さない
        assert_eq!(
            fix(dir("dev", "/srv/a  b", "")),
            Err((Field::Path, Problem::Spaces))
        );
        assert_eq!(
            fix(dir("dev", " /srv", "")),
            Err((Field::Path, Problem::Path))
        );
        assert_eq!(
            fix(dir("dev\u{202e}", "/srv", "")),
            Err((Field::Machine, Problem::Chars))
        );
        assert_eq!(
            fix(dir("", "/srv", "")),
            Err((Field::Machine, Problem::Form))
        );
        assert_eq!(
            fix(dir("dev", "/srv/my data", " t ")),
            Ok(dir("dev", "/srv/my data", "t"))
        );
        assert_eq!(
            fix(memo("m0123456789abcdef", "a  b")),
            Ok(memo("m0123456789abcdef", "a b"))
        );
        assert_eq!(fix(memo("m1", "")), Err((Field::Id, Problem::Form)));
        // 直したものは覚えられる
        for item in [
            url(" https://A.example/a b ", " x  y "),
            dir("dev", "~/a b", "\u{3000}t"),
        ] {
            assert!(valid(&fix(item).unwrap()));
        }
    }

    /// 読んで片付けた一覧（何も書かない）。
    fn load(p: &Path) -> Result<Stored, String> {
        read(p).map(|t| t.stored)
    }

    fn write_file(p: &Path, workspaces: &str) {
        fs::create_dir_all(p.parent().unwrap()).unwrap();
        fs::write(p, format!(r#"{{"version":2,"workspaces":{workspaces}}}"#)).unwrap();
    }

    fn dropped_of(p: &Path) -> Vec<(String, String, serde_json::Value)> {
        let f: DroppedFile = serde_json::from_slice(&fs::read(dropped_path(p)).unwrap()).unwrap();
        assert_eq!(f.version, DROPPED_VERSION);
        f.dropped
            .into_iter()
            .map(|e| (e.dropped.workspace, e.dropped.reason, e.dropped.item))
            .collect()
    }

    #[test]
    fn a_saved_file_is_tidied_when_read() {
        let d = temp_dir("tidy");
        let p = d.join(FILE);
        write_file(
            &p,
            r#"{"g0123456789":[
              {"kind":"url","url":"https://a.example","title":" A  b "},
              {"kind":"url","url":"https://a.example/","title":"second"},
              {"kind":"url","url":"https://b.example/","title":"x\u200by","titleFrom":"page"},
              {"kind":"path","machine":"dev","path":"/srv/a  b","title":"t"},
              {"kind":"memo","id":"m0123456789abcdef","title":"a\u2800"},
              {"kind":"url","url":"https://c.example/","title":"ok"}
            ]}"#,
        );
        let before = fs::read(&p).unwrap();
        // 読むだけ（read）では、何も書かない
        let t = read(&p).unwrap();
        assert_eq!(fs::read(&p).unwrap(), before);
        assert!(!dropped_path(&p).exists());
        let want = vec![
            url("https://a.example/", "A b"),
            url("https://b.example/", ""),
            memo("m0123456789abcdef", ""),
            url("https://c.example/", "ok"),
        ];
        assert_eq!(t.stored.get(WS), Some(&want));
        assert_eq!((t.fixed, t.removed(), t.untitled()), (1, 2, 2));

        // 読む命令は、外したものを元の値のまま控えに書いてから、片付けた一覧を書く
        let got = load_settled(&p).unwrap();
        assert_eq!(got.workspaces.get(WS), Some(&want));
        assert!(!got.pending);
        assert_eq!(
            (got.tidy.fixed, got.tidy.dropped, got.tidy.untitled),
            (1, 2, 2)
        );
        assert_eq!(
            got.tidy.dropped_file,
            Some(dropped_path(&p).display().to_string())
        );
        let kept = dropped_of(&p);
        assert_eq!(
            kept.iter()
                .map(|(w, r, i)| (w.as_str(), r.as_str(), i["title"].as_str().unwrap()))
                .collect::<Vec<_>>(),
            vec![
                (WS, "duplicate", "second"),
                (WS, "title", "x\u{200b}y"),
                (WS, "invalid", "t"),
                (WS, "title", "a\u{2800}"),
            ]
        );
        assert_eq!(kept[2].2["path"], "/srv/a  b");
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            let mode = fs::metadata(dropped_path(&p)).unwrap().permissions().mode();
            assert_eq!(mode & 0o777, 0o600);
        }
        // もう片付いているので、次に読んでも何も書かず、数は 0
        let after = fs::read(&p).unwrap();
        let again = load_settled(&p).unwrap();
        assert_eq!(again.workspaces.get(WS), Some(&want));
        assert_eq!(again.tidy, TidyReport::default());
        assert!(!again.pending);
        assert_eq!(fs::read(&p).unwrap(), after);
        assert_eq!(dropped_of(&p).len(), 4);
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn nothing_is_lost_while_the_dropped_items_cannot_be_kept() {
        let d = temp_dir("pending");
        let p = d.join(FILE);
        let body = r#"{"g0123456789":[
              {"kind":"url","url":"https://a.example/","title":"A"},
              {"kind":"path","machine":"dev","path":"/srv/a  b"}
            ],"gabcdefghij":[{"kind":"url","url":"https://b.example/a b"}]}"#;
        write_file(&p, body);
        let before = fs::read(&p).unwrap();
        // 控えが読めない（形が違う）ので、足せない
        fs::write(dropped_path(&p), "not json").unwrap();
        let got = load_settled(&p).unwrap();
        assert!(got.pending);
        assert_eq!(got.tidy.dropped, 1);
        // 片付けた一覧は答えるが、ファイルは元のまま
        assert_eq!(
            got.workspaces.get(WS),
            Some(&vec![url("https://a.example/", "A")])
        );
        assert_eq!(
            got.workspaces.get(WS2),
            Some(&vec![url("https://b.example/a%20b", "")])
        );
        assert_eq!(fs::read(&p).unwrap(), before);
        // 覚える命令は、何も書かずに断る（ほかのワークスペースの合わない項目を、控えの無いまま捨てない）
        assert!(replace(&p, WS2, vec![url("https://c.example/", "")]).is_err());
        assert!(replace(&p, WS, Vec::new()).is_err());
        assert_eq!(fs::read(&p).unwrap(), before);
        assert_eq!(fs::read(dropped_path(&p)).unwrap(), b"not json");
        // 控えが書けるようになれば、覚える命令も、控えに書いてから書き直す
        fs::remove_file(dropped_path(&p)).unwrap();
        let told = replace(&p, WS2, vec![url("https://c.example/", "")]).unwrap();
        assert_eq!((told.fixed, told.dropped, told.untitled), (1, 1, 0));
        assert_eq!(dropped_of(&p).len(), 1);
        assert_eq!(dropped_of(&p)[0].2["path"], "/srv/a  b");
        let all = load(&p).unwrap();
        assert_eq!(all.get(WS), Some(&vec![url("https://a.example/", "A")]));
        assert_eq!(all.get(WS2), Some(&vec![url("https://c.example/", "")]));
        assert_eq!(load_settled(&p).unwrap().tidy, TidyReport::default());
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn the_same_dropped_item_is_kept_once() {
        let d = temp_dir("dropped-once");
        let f = d.join(DROPPED_FILE);
        let one = Dropped {
            workspace: WS.into(),
            reason: "invalid".into(),
            item: serde_json::json!({"kind":"path","machine":"dev","path":"work"}),
        };
        let two = Dropped {
            reason: "shape".into(),
            ..one.clone()
        };
        keep_dropped(&f, std::slice::from_ref(&one), 10).unwrap();
        keep_dropped(&f, &[one.clone(), two.clone()], 20).unwrap();
        keep_dropped(&f, std::slice::from_ref(&two), 30).unwrap();
        let got: DroppedFile = serde_json::from_slice(&fs::read(&f).unwrap()).unwrap();
        assert_eq!(
            got.dropped,
            vec![
                DroppedEntry {
                    at: 10,
                    dropped: one
                },
                DroppedEntry {
                    at: 20,
                    dropped: two
                }
            ]
        );
        let _ = fs::remove_dir_all(&d);
    }

    fn page_titled(url: &str, title: &str, from: Option<&str>) -> Item {
        Item::Url {
            url: url.into(),
            title: title.into(),
            title_from: from.map(Into::into),
        }
    }

    #[test]
    fn the_mark_of_a_title_from_the_page_is_kept_and_written() {
        let item: Item = serde_json::from_str(
            r#"{"kind":"url","url":"https://a.example/","title":"A","titleFrom":"page"}"#,
        )
        .unwrap();
        assert_eq!(
            item,
            page_titled("https://a.example/", "A", Some(TITLE_FROM_PAGE))
        );
        assert_eq!(fix(item.clone()), Ok(item.clone()));
        let written = serde_json::to_value(&item).unwrap();
        assert_eq!(written["titleFrom"], "page");
        // 印の無い題は、印を書かない
        let plain = serde_json::to_value(url("https://a.example/", "A")).unwrap();
        assert!(plain.get("titleFrom").is_none());
    }

    #[test]
    fn a_title_with_a_wrong_mark_is_dropped_with_the_mark() {
        // 知らない印は、出どころが分からないので、題ごと外す（項目は残す。外した題は控えに書く）
        let d = temp_dir("mark");
        let p = d.join(FILE);
        write_file(
            &p,
            r#"{"g0123456789":[{"kind":"url","url":"https://a.example/","title":"A","titleFrom":"user"}]}"#,
        );
        let t = read(&p).unwrap();
        assert_eq!(t.stored.get(WS), Some(&vec![url("https://a.example/", "")]));
        assert_eq!((t.removed(), t.untitled()), (0, 1));
        // 題の無い印は、印だけを外す（直す）
        write_file(
            &p,
            r#"{"g0123456789":[{"kind":"url","url":"https://a.example/","titleFrom":"page"}]}"#,
        );
        let t = read(&p).unwrap();
        assert_eq!(t.stored.get(WS), Some(&vec![url("https://a.example/", "")]));
        assert_eq!((t.fixed, t.dropped.len()), (1, 0));
        let _ = fs::remove_dir_all(&d);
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
        let t = read(&p).unwrap();
        let got = &t.stored;
        assert_eq!(got.len(), 1);
        assert_eq!(
            got.get(WS),
            Some(&vec![
                url("https://a.example/", "A"),
                dir("dev", "~/work", "")
            ])
        );
        // 外したものは、理由を付けて控えに書くものになる（黙って捨てない）
        let reasons: Vec<(&str, &str)> = t
            .dropped
            .iter()
            .map(|d| (d.workspace.as_str(), d.reason.as_str()))
            .collect();
        assert_eq!(
            reasons,
            vec![
                (WS, "invalid"),
                (WS, "invalid"),
                (WS, "invalid"),
                (WS, "invalid"),
                (WS, "shape"),
                (WS, "shape"),
                (WS, "shape"),
                ("gabcdefghij", "invalid"),
                ("not-an-id", "workspace"),
            ]
        );
        // 項目の数の上限を超えた分は外す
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
        let t = read(&p).unwrap();
        assert_eq!(t.stored.get(WS).map(Vec::len), Some(MAX_ITEMS));
        assert_eq!(t.dropped.len(), 5);
        assert!(t.dropped.iter().all(|d| d.reason == "limit"));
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

    const MEMO: &str = "m0123456789abcdef";
    const MEMO2: &str = "mfedcba9876543210";

    fn memo(id: &str, title: &str) -> Item {
        Item::Memo {
            id: id.into(),
            title: title.into(),
        }
    }

    #[test]
    fn memo_ids_have_one_form() {
        assert!(valid_memo_id(MEMO));
        for bad in [
            "",
            "m",
            "m0123456789abcde",
            "m0123456789abcdef0",
            "x0123456789abcdef",
            "m0123456789abcdeF",
            "m0123456789abcdeg",
            "m../../../etc/pas",
            "m0123456789abc/ef",
        ] {
            assert!(!valid_memo_id(bad), "{bad:?}");
            assert!(!valid(&memo(bad, "")), "{bad:?}");
        }
        assert!(valid(&memo(MEMO, "手順")));
        assert!(!valid(&memo(MEMO, "a\nb")));
        assert!(!valid(&memo(MEMO, "a  b")));
    }

    #[test]
    fn a_memo_file_is_made_when_saved_and_removed_when_no_longer_used() {
        let d = temp_dir("memo");
        let p = d.join(FILE);
        let dir = memo_dir(&p);
        let f = memo_file(&dir, MEMO);
        replace(&p, WS, vec![memo(MEMO, "a")]).unwrap();
        assert_eq!(fs::read(&f).unwrap(), b"");
        {
            use std::os::unix::fs::PermissionsExt;
            let mode = |x: &Path| fs::metadata(x).unwrap().permissions().mode() & 0o777;
            assert_eq!(mode(&f), 0o600);
            assert_eq!(mode(&dir), 0o700);
        }
        // 書いた中身は、覚え直しても消えない
        fs::write(&f, "# memo\n").unwrap();
        replace(&p, WS, vec![memo(MEMO, "b"), url("https://a.example/", "")]).unwrap();
        assert_eq!(fs::read_to_string(&f).unwrap(), "# memo\n");
        // ほかのワークスペースも指していれば、外しても消さない
        replace(&p, WS2, vec![memo(MEMO, "")]).unwrap();
        replace(&p, WS, vec![url("https://a.example/", "")]).unwrap();
        assert!(f.exists());
        // どこからも指されなくなったら消す
        replace(&p, WS2, Vec::new()).unwrap();
        assert!(!f.exists());
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn a_memo_file_must_be_a_plain_small_file() {
        use std::os::unix::fs::symlink;
        let d = temp_dir("memo-check");
        let p = d.join(FILE);
        let dir = memo_dir(&p);
        fs::create_dir_all(&dir).unwrap();
        let secret = d.join("secret.txt");
        fs::write(&secret, "secret").unwrap();
        // シンボリックリンクはたどらない（覚えるのも断り、何も書かない）
        symlink(&secret, memo_file(&dir, MEMO)).unwrap();
        assert!(replace(&p, WS, vec![memo(MEMO, "")]).is_err());
        assert_eq!(load(&p), Ok(Stored::new()));
        assert!(open_memo(&dir, MEMO, false, true).is_err());
        assert!(open_memo(&dir, MEMO, true, true).is_err());
        assert_eq!(fs::read_to_string(&secret).unwrap(), "secret");
        fs::remove_file(memo_file(&dir, MEMO)).unwrap();
        // ハードリンクも断る
        fs::hard_link(&secret, memo_file(&dir, MEMO)).unwrap();
        assert!(open_memo(&dir, MEMO, false, true).is_err());
        fs::remove_file(memo_file(&dir, MEMO)).unwrap();
        // フォルダも断る
        fs::create_dir(memo_file(&dir, MEMO)).unwrap();
        assert!(open_memo(&dir, MEMO, false, true).is_err());
        fs::remove_dir(memo_file(&dir, MEMO)).unwrap();
        // 大きすぎるもの
        fs::write(memo_file(&dir, MEMO), vec![b'x'; MAX_MEMO as usize + 1]).unwrap();
        assert!(open_memo(&dir, MEMO, false, true).is_err());
        // 書くとき（limit でない）は、大きさを見ない（$EDITOR で開いて小さくできるように）
        assert!(open_memo(&dir, MEMO, false, false).is_ok());
        fs::write(memo_file(&dir, MEMO), vec![b'x'; MAX_MEMO as usize]).unwrap();
        assert!(open_memo(&dir, MEMO, false, true).is_ok());
        // メモのフォルダがシンボリックリンクなら断る
        let other = d.join("other");
        fs::create_dir_all(&other).unwrap();
        fs::write(memo_file(&other, MEMO2), "x").unwrap();
        assert!(open_memo(&other, MEMO2, false, true).is_ok());
        let linked = d.join("linked");
        symlink(&other, &linked).unwrap();
        assert!(open_memo(&linked, MEMO2, false, true).is_err());
        // id の形でないものは開かない
        assert!(open_memo(&dir, "../secret", false, true).is_err());
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn a_memo_is_opened_only_when_registered() {
        let d = temp_dir("memo-open");
        let p = d.join(FILE);
        let no_editor = || -> Result<String, String> { panic!("not asked") };
        let preview = vec!["glow".to_string(), "{file}".to_string()];
        assert!(open_memo_for(&p, MEMO, MemoMode::Preview, Some(&preview), no_editor).is_err());
        replace(&p, WS, vec![memo(MEMO, "")]).unwrap();
        let file = memo_file(&memo_dir(&p), MEMO);
        let file = file.to_str().unwrap();
        assert_eq!(
            open_memo_for(&p, MEMO, MemoMode::Preview, Some(&preview), no_editor),
            Ok(MemoOpen::Run {
                argv: vec![
                    SH.into(),
                    "-c".into(),
                    "exec \"$@\"".into(),
                    "sh".into(),
                    "glow".into(),
                    file.into()
                ],
                close_on_exit: false,
            })
        );
        // 指定が無く、$EDITOR が shj でなければ、中身の文字
        fs::write(file, "# a\n\u{1b}[31mb\n").unwrap();
        assert_eq!(
            open_memo_for(&p, MEMO, MemoMode::Preview, None, || Ok("vim".into())),
            Ok(MemoOpen::Text {
                text: "# a\n\u{1b}[31mb\n".into()
            })
        );
        // $EDITOR が shj なら shj --preview
        assert_eq!(
            open_memo_for(&p, MEMO, MemoMode::Preview, None, || Ok(
                "/nix/store/x/bin/shj".into()
            )),
            Ok(MemoOpen::Run {
                argv: shj_preview_argv("/nix/store/x/bin/shj", file),
                close_on_exit: true,
            })
        );
        assert_eq!(
            open_memo_for(&p, MEMO, MemoMode::Edit, Some(&preview), || Ok(
                "nvim".into()
            )),
            Ok(MemoOpen::Run {
                argv: edit_argv("nvim", file),
                close_on_exit: true,
            })
        );
        assert!(open_memo_for(&p, MEMO2, MemoMode::Edit, None, || Ok("nvim".into())).is_err());
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn a_run_answer_tells_the_window_whether_to_close_the_tab() {
        // 画面（memo.ts の memoOpenFrom）が読む形
        assert_eq!(
            serde_json::to_value(MemoOpen::Run {
                argv: vec!["/bin/sh".into()],
                close_on_exit: true,
            })
            .unwrap(),
            serde_json::json!({"kind": "run", "argv": ["/bin/sh"], "closeOnExit": true})
        );
    }

    #[test]
    fn editor_is_shj_only_by_the_name_of_the_command() {
        assert!(editor_is_shj("shj"));
        assert!(editor_is_shj("/opt/bin/shj --x"));
        assert!(!editor_is_shj("vim"));
        assert!(!editor_is_shj("shjx"));
        assert!(!editor_is_shj("vim shj"));
        assert!(!editor_is_shj(""));
    }

    /// 偽の shj（実行できる /bin/sh のスクリプト）を書く。knows は `--help` に `--preview` を書くか（shijimi-editor#718 より後の shj）。
    /// 動かすと、引数を `|` で区切って出す。中身は `cp` に書かせる（locate.rs の write_exe と同じ。ETXTBSY を避ける）。
    fn fake_shj(dir: &Path, name: &str, knows: bool) -> PathBuf {
        use std::os::unix::fs::PermissionsExt;
        let help = if knows {
            "usage: shj [directory | [--preview] [--] file]"
        } else {
            "usage: shj [directory | file]"
        };
        let src = dir.join(format!("{name}.src"));
        fs::write(
            &src,
            format!(
                "#!/bin/sh\nif [ \"$1\" = --help ]; then echo '{help}'; exit 0; fi\nprintf '%s|' \"$@\"\n"
            ),
        )
        .unwrap();
        let p = dir.join(name);
        assert!(std::process::Command::new("cp")
            .arg(&src)
            .arg(&p)
            .status()
            .unwrap()
            .success());
        fs::remove_file(&src).unwrap();
        fs::set_permissions(&p, fs::Permissions::from_mode(0o755)).unwrap();
        p
    }

    // --preview を知らない古い shj（shijimi-editor#718 より前）には、--preview を付けずにメモを開く（空のバッファ「--preview」を開かない）
    #[test]
    fn an_old_shj_opens_the_memo_without_preview() {
        let d = temp_dir("old-shj");
        fs::create_dir_all(&d).unwrap();
        let new = fake_shj(&d, "shj", true);
        let old = fake_shj(&d, "old-shj", false);
        let file = d.join("m 1.md");
        let file = file.to_str().unwrap();
        assert_eq!(
            run(&shj_preview_argv(new.to_str().unwrap(), file), &d),
            format!("--preview|{file}|")
        );
        assert_eq!(
            run(&shj_preview_argv(old.to_str().unwrap(), file), &d),
            format!("{file}|")
        );
        let _ = fs::remove_dir_all(&d);
    }

    /// argv を動かして、標準出力を返す。
    fn run(argv: &[String], dir: &Path) -> String {
        let out = std::process::Command::new(&argv[0])
            .args(&argv[1..])
            .current_dir(dir)
            .output()
            .unwrap();
        assert!(out.status.success(), "{argv:?}");
        String::from_utf8(out.stdout).unwrap()
    }

    // 空白や記号を含むファイルの名前でも、別のコマンドが動かない（ファイルはシェルの文字列に埋め込まず、引数で渡す）
    #[test]
    fn a_file_name_with_symbols_never_runs_another_command() {
        let d = temp_dir("argv");
        fs::create_dir_all(&d).unwrap();
        let shj = fake_shj(&d, "shj", true);
        let shj = shj.to_str().unwrap();
        let names = [
            "a b.md",
            "x'; touch pwned; '.md",
            "x\"; touch pwned; \".md",
            "$(touch pwned).md",
            "`touch pwned`.md",
            "x;touch pwned.md",
            "x|touch pwned.md",
            "x && touch pwned.md",
            "-n.md",
            "*.md",
            "{file}.md",
        ];
        for name in names {
            let file = d.join(name);
            let file = file.to_str().unwrap();
            // プレビューのコマンド（語の中の {file} も、語を分けたあとで置き換える）
            let words = crate::config::preview_words("printf %s|%s {file} x{file}y").unwrap();
            assert_eq!(
                run(&preview_argv(&words, file), &d),
                format!("{file}|x{file}y"),
                "{name}"
            );
            // {file} が無ければ、最後の語として渡す
            let words = crate::config::preview_words("printf <%s>").unwrap();
            assert_eq!(run(&preview_argv(&words, file), &d), format!("<{file}>"));
            // $EDITOR と shj --preview
            assert_eq!(run(&edit_argv("printf %s", file), &d), file, "{name}");
            assert_eq!(
                run(&shj_preview_argv(shj, file), &d),
                format!("--preview|{file}|"),
                "{name}"
            );
            assert!(!d.join("pwned").exists(), "{name}");
        }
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
