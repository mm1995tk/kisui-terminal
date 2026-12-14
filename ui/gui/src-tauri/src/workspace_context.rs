//! Workspace context（#607）。ワークスペースごとに覚える、作業に使う URL と、ほかのフォルダへのパス。
//! Window のある PC のデータのフォルダの `workspace-context.json` に覚える（ブックマークの `browser-bookmarks.json` と同じ場所。
//! フォルダは 0700、ファイルは 0600）。
//! 並び・足す・消すは画面（`ui/gui/src/features/workspace-context/`）が決め、ここは確かめて読む・書くだけ。
//!
//! ファイルは手で書き換えられるので、読むときにも確かめる：ワークスペースの id の形、ワークスペースと項目の数の上限、
//! 項目 1 つずつ（URL は `parse_url` に通るもの、パスは絶対パスか `~`・`~/…`、どれも制御文字が無く長すぎない）。
//! 確かめに通らない項目は捨てる（ファイルそのものが読めない・JSON でない・版が違うときは、空にせずに断る。`load`）。パスが今もフォルダかは、ここでは確かめない（開くときに、そのマシンの `kisui serve` が確かめる）。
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

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager, Webview};

use crate::caller::from_main;
use crate::open_url::parse_url;

/// 覚えるファイル（データのフォルダの中）。
const FILE: &str = "workspace-context.json";
/// メモのフォルダ（覚えるファイルと同じフォルダの中）。
const MEMO_DIR: &str = "workspace-context-memos";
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
/// URL・パス・マシン・題の長さの上限（バイト）。
const MAX_URL: usize = 4096;
const MAX_PATH: usize = 4096;
const MAX_MACHINE: usize = 1024;
const MAX_TITLE: usize = 1024;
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

fn path(app: &AppHandle) -> Result<PathBuf, String> {
    app.path()
        .app_data_dir()
        .map(|d| d.join(FILE))
        .map_err(|e| e.to_string())
}

/// 制御文字か、見えない字を含むか（見えない字の決まりは has_hidden）。
fn has_unsafe_char(s: &str) -> bool {
    s.chars().any(char::is_control) || has_hidden(s)
}

/// 見えない字か：Unicode の書式の字（Cf。ゼロ幅の字・タグ文字・向きの印・U+202A〜U+202E・U+2066〜U+2069 など）、
/// 行・段落の区切り（Zl・Zp）、既定で表示しない字（Default_Ignorable_Code_Point。異体字セレクタ・ハングルのフィラーなど）。
/// Rust の標準には字の種類の表が無いので、Unicode 17 の範囲を書き並べる（画面の正規表現と、Go の unicode の表と同じ範囲）。
fn is_hidden(c: char) -> bool {
    matches!(
        c as u32,
        0x00AD
            | 0x034F
            | 0x0600..=0x0605
            | 0x061C
            | 0x06DD
            | 0x070F
            | 0x0890..=0x0891
            | 0x08E2
            | 0x115F..=0x1160
            | 0x17B4..=0x17B5
            | 0x180B..=0x180F
            | 0x200B..=0x200F
            | 0x2028..=0x202E
            | 0x2060..=0x206F
            | 0x3164
            | 0xFE00..=0xFE0F
            | 0xFEFF
            | 0xFFA0
            | 0xFFF0..=0xFFFB
            | 0x110BD
            | 0x110CD
            | 0x13430..=0x1343F
            | 0x1BCA0..=0x1BCA3
            | 0x1D173..=0x1D17A
            | 0xE0000..=0xE0FFF
    )
}

/// 絵文字か文字かの出し方を選ぶ字（U+FE0E・U+FE0F）か。
fn is_emoji_selector(c: char) -> bool {
    c == '\u{fe0e}' || c == '\u{fe0f}'
}

/// 見えない字を含むか（画面の items.ts の hasHidden と、ui/cli/workspace_context.go の hiddenContextText と同じ決まり）。
/// 見えない字は、確認の欄に出ない文を、あとで Workspace context を読むエージェントに渡せるので、覚えない。
/// ただし絵文字に要る 2 つは、見える字の直後に 1 つだけ書ける：U+FE0E・U+FE0F と、ゼロ幅の接合子（U+200D。
/// 見える字のあとの U+FE0E・U+FE0F のあとにも書ける）。
fn has_hidden(s: &str) -> bool {
    let cs: Vec<char> = s.chars().collect();
    let visible = |i: usize| !is_hidden(cs[i]);
    cs.iter().enumerate().any(|(i, &c)| {
        if !is_hidden(c) {
            return false;
        }
        if is_emoji_selector(c) {
            return !(i >= 1 && visible(i - 1));
        }
        if c == '\u{200d}' {
            return !((i >= 1 && visible(i - 1))
                || (i >= 2 && is_emoji_selector(cs[i - 1]) && visible(i - 2)));
        }
        true
    })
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
        && !has_unsafe_char(p)
        && (p.starts_with('/') || p == "~" || p.starts_with("~/"))
}

/// 覚えてよい項目か。
fn valid(item: &Item) -> bool {
    let title_ok = |t: &str| t.len() <= MAX_TITLE && !has_unsafe_char(t);
    match item {
        Item::Url {
            url,
            title,
            title_from,
        } => {
            // 題の出どころの印は `page` だけで、題があるときだけ付く
            let from_ok = match title_from.as_deref() {
                None => true,
                Some(f) => f == TITLE_FROM_PAGE && !title.is_empty(),
            };
            // parse_url は前後の空白を落として確かめるので、空白の付いたものは先に断る（覚えたものと開くものを同じにする）
            title_ok(title)
                && from_ok
                && url.len() <= MAX_URL
                && url.trim() == url
                && !has_unsafe_char(url)
                && parse_url(url).is_ok()
        }
        Item::Path {
            machine,
            path,
            title,
        } => {
            title_ok(title)
                && !machine.is_empty()
                && machine.len() <= MAX_MACHINE
                && !has_unsafe_char(machine)
                && valid_path(path)
        }
        Item::Memo { id, title } => title_ok(title) && valid_memo_id(id),
    }
}

/// 読んだ項目のうち、覚えておいてよいもの。題だけが確かめに通らなければ、項目は捨てずに題を空にする
/// （題を断る字が増えたとき、前の版で覚えた項目と、メモのファイルを失わないため。画面の `itemFromSeen` が、
/// 通らない題を付けないのと同じ扱い）。
fn loadable(mut item: Item) -> Option<Item> {
    if valid(&item) {
        return Some(item);
    }
    match &mut item {
        Item::Url {
            title, title_from, ..
        } => {
            // 出どころの印が決まりに合わない題は、出どころが分からないので、印と一緒に捨てる
            // （利用者が付けた題として出さないため）
            title.clear();
            *title_from = None;
        }
        Item::Path { title, .. } | Item::Memo { title, .. } => title.clear(),
    }
    valid(&item).then_some(item)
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
    path.parent().unwrap_or(Path::new(".")).join(MEMO_DIR)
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
        crate::clipboard_history::create_private_dir(dir)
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
    if !READABLE_VERSIONS.contains(&f.version) {
        return Err(format!(
            "{} has format version {} (this kisui-terminal reads version {FORMAT_VERSION} or older)",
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
            .filter_map(loadable)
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
/// メモ（#612）：新しく指されたメモは、覚える前に空のファイルを作る（作れなければ、何も書かずに断る）。覚えたあとで、
/// このワークスペースから外れ、ほかのどのワークスペースからも指されなくなったメモのファイルを消す。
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
    let before = memo_ids(&all);
    let dir = memo_dir(path);
    for i in &items {
        if let Item::Memo { id, .. } = i {
            if !before.contains(id) {
                open_memo(&dir, id, true, true)?;
            }
        }
    }
    let dropped: Vec<String> = all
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
    for id in dropped.iter().filter(|id| !after.contains(*id)) {
        remove_memo(&dir, id);
    }
    Ok(())
}

/// メモを開くときに、ペインで動かすもの（#612）。
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(tag = "kind", rename_all = "lowercase")]
pub enum MemoOpen {
    /// 手元のマシンの新しい Terminal tab で、この argv を動かす（最初の語は絶対パス）
    Run { argv: Vec<String> },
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
        }),
        (MemoMode::Edit, _) => Ok(MemoOpen::Run {
            argv: edit_argv(&editor()?, file),
        }),
        (MemoMode::Preview, None) => {
            let e = editor()?;
            Ok(if editor_is_shj(&e) {
                MemoOpen::Run {
                    argv: shj_preview_argv(&e, file),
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
    if !memo_ids(&load(path)?).contains(id) {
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

/// Workspace context のメモ id を書く・プレビューするのに、手元のマシンのペインで動かすもの（#612）。
#[tauri::command(async)]
pub fn workspace_context_memo(
    app: AppHandle,
    webview: Webview,
    id: String,
    mode: MemoMode,
) -> Result<MemoOpen, String> {
    from_main(&webview)?;
    let cfg = crate::config::load_default()?;
    open_memo_for(&path(&app)?, &id, mode, cfg.memo_preview.as_deref(), || {
        local_editor(cfg.local_terminal.shell.as_deref())
    })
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
    fn invisible_characters_are_not_valid() {
        for c in [
            '\u{00ad}',
            '\u{061c}',
            '\u{200b}',
            '\u{200c}',
            '\u{200e}',
            '\u{200f}',
            '\u{2028}',
            '\u{2029}',
            '\u{202a}',
            '\u{202e}',
            '\u{2060}',
            '\u{2066}',
            '\u{2069}',
            '\u{206a}',
            '\u{feff}',
            '\u{e0001}',
            '\u{e0041}',
            '\u{e007f}',
            '\u{034f}',
            '\u{180f}',
            '\u{3164}',
            '\u{ffa0}',
            '\u{fe00}',
            '\u{e0100}',
            '\u{e0000}',
            '\u{e0fff}',
        ] {
            assert!(
                !valid(&url("https://example.com/", &format!("a{c}b"))),
                "{c:?}"
            );
            assert!(
                !valid(&url(&format!("https://example.com/#a{c}"), "")),
                "{c:?}"
            );
            assert!(!valid(&dir("dev", &format!("/srv/{c}a"), "")), "{c:?}");
            assert!(!valid(&dir(&format!("dev{c}"), "/srv", "")), "{c:?}");
        }
        // ゼロ幅の接合子（U+200D）は、絵文字をつなぐのに使うので題に書ける
        assert!(valid(&url("https://example.com/", "👩\u{200d}💻")));
    }

    #[test]
    fn characters_emoji_need_are_valid_only_right_after_a_visible_one() {
        for t in [
            "👩\u{200d}💻",
            "❤\u{fe0f}",
            "☎\u{fe0e}",
            "1\u{fe0f}\u{20e3}",
            "👨\u{200d}❤\u{fe0f}\u{200d}👨",
        ] {
            assert!(valid(&url("https://example.com/", t)), "{t:?}");
        }
        for t in [
            "\u{200d}a",
            "\u{fe0f}a",
            "a\u{200d}\u{200d}",
            "a\u{fe0f}\u{fe0f}",
            "a\u{200d}\u{fe0f}",
            "a\u{fe0f}\u{200d}\u{200d}",
            "\u{fe0f}\u{200d}a",
            "a\u{200b}\u{200d}",
        ] {
            assert!(!valid(&url("https://example.com/", t)), "{t:?}");
        }
    }

    #[test]
    fn an_item_whose_title_only_is_not_valid_is_kept_without_the_title() {
        assert_eq!(
            loadable(url("https://example.com/", "a\u{200b}b")),
            Some(url("https://example.com/", ""))
        );
        assert_eq!(
            loadable(memo("m0123456789abcdef", "a\u{3164}")),
            Some(memo("m0123456789abcdef", ""))
        );
        assert_eq!(loadable(url("https://example.com/\u{200b}", "a")), None);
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
        assert_eq!(loadable(item.clone()), Some(item.clone()));
        let written = serde_json::to_value(&item).unwrap();
        assert_eq!(written["titleFrom"], "page");
        // 印の無い題は、印を書かない
        let plain = serde_json::to_value(url("https://a.example/", "A")).unwrap();
        assert!(plain.get("titleFrom").is_none());
    }

    #[test]
    fn a_title_with_a_wrong_mark_is_dropped_with_the_mark() {
        // 知らない印・題の無い印は、出どころが分からないので、題ごと捨てる（項目は残す）
        for bad in [
            page_titled("https://a.example/", "A", Some("user")),
            page_titled("https://a.example/", "", Some(TITLE_FROM_PAGE)),
        ] {
            assert_eq!(loadable(bad), Some(url("https://a.example/", "")));
        }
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
                ]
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
                argv: shj_preview_argv("/nix/store/x/bin/shj", file)
            })
        );
        assert_eq!(
            open_memo_for(&p, MEMO, MemoMode::Edit, Some(&preview), || Ok(
                "nvim".into()
            )),
            Ok(MemoOpen::Run {
                argv: edit_argv("nvim", file)
            })
        );
        assert!(open_memo_for(&p, MEMO2, MemoMode::Edit, None, || Ok("nvim".into())).is_err());
        let _ = fs::remove_dir_all(&d);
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
