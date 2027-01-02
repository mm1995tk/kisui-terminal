//! 手元の設定ファイルの `[[gui.machines]]` と `[gui.browser]`。
//!
//! 読むのは設定のフォルダの `config.toml` と `config.local.toml` の 2 つ。`config.toml` が土台で、
//! `config.local.toml` を上に重ねる（kisui の `app/core/settings/settings.go` と同じファイルを同じ順で読む）。
//! `[[gui.machines]]` の一覧は、項目（マシン）ごとに重ねる。ssh の行き先（`ssh`）が同じ項目が両方にあれば、`config.local.toml` の項目が
//! `config.toml` の項目に丸ごと代わる（項目の中のキーごとには重ねない。`config.toml` にだけ書いた `name` は引き継がない）。
//! 片方にしかない項目は、どちらも残る。並びは `config.toml` の順で、そのあとに `config.local.toml` にだけある項目が続く。
//! Window が `config.local.toml` に 1 件足しても、`config.toml` の一覧が隠れないようにするため（kisui の `pane-apps/db-client/backend/connection/connection.go` の `[[db.connections]]` も、
//! 名前（`name`）ごとに同じように重ねる）。
//! `config.local.toml` の空の一覧（`[gui] machines = []`）は、何も足さず、何も消さない。`config.toml` の項目を `config.local.toml` から消す書き方は無い。
//! 重ねたあとの一覧で名前が重なったら、間違いにする（`config.local.toml` の行を指す）。どちらのファイルも無くてよい。
//! `[gui.browser] enabled`（内蔵ブラウザのタブを使うか。#202）は、書いてあるファイルのものを使い、両方にあれば `config.local.toml` が勝つ。
//! どちらにも無ければ使わない。
//! `[gui.browser] passkey_sites`（パスキーのときに外のブラウザ（Firefox）へ移り、Cookie を写して戻ってよいサイト。#206）も、
//! `enabled` と同じく、書いてあるファイルのものを使い、両方にあれば `config.local.toml` が勝つ。
//! 前の版の `passkey_browser`（移る先のブラウザを選んだ。#433 で Firefox だけにして外した）は、ほかの知らない項目と同じく読み飛ばす。
//! `passkey_sites` に `.google.com`（先頭に `.`）の書き方で公開サフィックス（`.com`・`.github.io`）を書いた項目は、間違いにせず使わない
//! （`passkey_rejected` に入れ、画面が Notice に出す。ほかの項目は使う）。
//! `[gui.sidebar] tabs-height`（タブの段の高さの上限。サイドバーの高さに対する %。10〜90 の整数。#284）も、書いてあるファイルのものを使い、両方にあれば `config.local.toml` が勝つ。
//! `[gui.window] image`（フルスクリーンの Window に敷く画像のファイル。`/` か `~/` で始まるパス）も、書いてあるファイルのものを使う。
//! `[gui.panes] gap`（Pane どうしと、Pane と Window の端の間のすき間。px。0〜40 の整数）も、書いてあるファイルのものを使い、両方にあれば
//! `config.local.toml` が勝つ。
//! `[gui.context] preview`（Workspace context のメモをプレビューするコマンド。`glow {file}` のように書く。#612）も、書いてあるファイルのものを使い、
//! 両方にあれば `config.local.toml` が勝つ。シェルを通さずに語に分け（[`split_words`]）、分けたあとで `{file}` をメモのファイルの絶対パスに
//! 置き換える（workspace_context.rs）。読むのは手元のこの 2 つのファイルだけ（リモートのマシンの設定は読まない）。
//! `[gui.shortcuts]`（Shortcut。`"Ctrl+Shift+N" = "workspace.new"` のように、キー = コマンドの名前）は、キーごとに重ね、同じキーは `config.local.toml` が勝つ。
//! キーの書き方とコマンドの名前が使えるかは、画面側が確かめる（間違いは Notice に出し、起動は止めない）。
//! Window が設定を書くとき（設定の画面。config_settings.rs）は `config.local.toml` に書く（`config.toml` は home-manager が読み取り専用で置くことがある）。
//! `[[gui.machines]]` の項目の `start_dir` と `shell`（そのマシンの新しいターミナルが始まるフォルダとシェル。#485）は、そのマシンでのパスで、
//! 手元では有るかを確かめられないので、形だけを確かめる（`start_dir` は絶対パスか `~`・`~/…`、`shell` は絶対パスか `~/…`。制御文字は書けない）。
//! 手元のマシンの分は `[server] start_dir` と `[server] shell`（kisui と同じ項目。`[server]` はキーごとに重ね、`config.local.toml` が勝つ）。
//! `[[gui.machines]]` の項目の `allow_pane_to`（そのマシンのペインが `kisui pane --machine` で指してよいマシンの名前。`local` は手元の PC）は、
//! 名前の一覧で、省くと空（そのマシンからは、ほかのどのマシンにも届かない）。ここでは空の名前だけを断り、その名前のマシンがあるかは画面が見る
//! （app/desktop/src/features/sessions/machine_reach.ts の `paneRelayAllowed`・`unknownAllowPaneTo`）。項目は丸ごと代わるので、`config.toml` にだけ書いた
//! `allow_pane_to` は、`config.local.toml` に同じ ssh の行き先の項目があれば引き継がない（`name` と同じ）。Window はこのキーを書かない。
//! Window は、新しいターミナルを作るたびに設定を読み直し、そのマシンの `kisui serve` に渡す（app/desktop/src/features/sessions/term_defaults.ts）。
//! `[server]` を確かめるのは kisui（`app/core/settings/settings.go`。間違いがあれば `kisui serve` が起動せず、理由を出す）なので、ここでは
//! 文字列でない値・形の違う値を、書いていないのと同じに扱う（間違いにしない）。
//! GUI が読むのはこの節と `[gui] mascot`（リーダーの案内を運ぶキャラクターの名前。mascot.rs）、`[gui.notification] sound`（通知の音。notify.rs）、`[server]` の上の 2 つだけ。ほかの節と `[server]` のほかの項目は kisui が読む。
//! 知らない項目は間違いにしない（新しい版用に書いた項目があっても起動する）。読み飛ばす。
//! 間違い（TOML の書き方・型の違い・使えない ssh の行き先・重なり）は、
//! 「ファイル:行: 理由」の 1 行の文字列にして返す（2 つのファイルにあれば改行でつなぐ）。画面側はそれを出して、ほかは何もしない（起動しない）。
//! 置き場は `$XDG_CONFIG_HOME` が絶対パスならそれ、なければ `~/.config` の下の `kisui-terminal/`
//! （nightly の GUI は `kisui-terminal-nightly/`、そのフォルダが無ければ `kisui-terminal/`）。
//! shijimi-editor の設定のフォルダ（`shijimi-editor/`）は読まない。

use std::collections::{BTreeMap, HashSet};
use std::fs;
use std::io::ErrorKind;
use std::path::{Path, PathBuf};

use serde::{Deserialize, Serialize};
use toml::Spanned;

use crate::connection::valid_host;

/// 設定ファイルに書いたマシン 1 台。
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct ConfigMachine {
    /// ssh の行き先
    pub ssh: String,
    /// サイドバーに出す名前。省くと ssh の行き先
    pub name: Option<String>,
    /// `config.local.toml` の項目か（両方のファイルにあれば true。`config.local.toml` の項目が代わっている）。
    /// Window が書き換えられるのは、これが true のマシンだけ（`config.toml` には書かない）
    pub local: bool,
    /// このマシンの新しいターミナルが始まるフォルダとシェル（`start_dir`・`shell`）
    #[serde(flatten)]
    pub terminal: TermDefaults,
    /// このマシンのペインが `kisui pane --machine` で指してよいマシンの名前（`allow_pane_to`。`local` は手元の PC）。
    /// 省くと空で、このマシンからは別のマシンのペインに届かない。その名前のマシンがあるかは画面が見る
    #[serde(rename = "allowPaneTo")]
    pub allow_pane_to: Vec<String>,
}

/// マシン 1 台の、新しいターミナルが始まるフォルダとシェル（#485）。書いていない項目は None（そのマシンの設定のまま）。
/// どちらも、そのマシンでのパス（`~` は、そのマシンのホーム）。
#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize)]
pub struct TermDefaults {
    /// 始めるフォルダ（`start_dir`）
    #[serde(rename = "startDir")]
    pub start_dir: Option<String>,
    /// シェル（`shell`。実行できるファイルのパス。引数は書けない）
    pub shell: Option<String>,
}

/// 1 つのファイルから読んだマシン 1 台と、間違いを指すための場所。
struct ParsedMachine {
    ssh: String,
    name: Option<String>,
    terminal: TermDefaults,
    allow_pane_to: Vec<String>,
    /// 一覧の中の番号（0 始まり）
    index: usize,
    /// 名前（無ければ ssh の行き先）を書いた行
    line: usize,
}

impl ParsedMachine {
    /// 出す名前（付けた名前、無ければ ssh の行き先）。
    fn label(&self) -> &str {
        self.name.as_deref().unwrap_or(&self.ssh)
    }
}

#[derive(Deserialize)]
struct File {
    gui: Option<Gui>,
    /// `[server]`。読むのは `start_dir` と `shell` だけ。確かめるのは kisui なので、型を決めずに受ける（表でなくても間違いにしない）
    server: Option<toml::Value>,
}

#[derive(Deserialize)]
struct Gui {
    machines: Option<Vec<Entry>>,
    /// 内蔵ブラウザ（#202）
    browser: Option<Browser>,
    /// Shortcut（キー = コマンドの名前）
    shortcuts: Option<BTreeMap<String, String>>,
    /// サイドバー（#284）
    sidebar: Option<Sidebar>,
    /// Pane の並べ方
    panes: Option<Panes>,
    /// Workspace context（#612）
    context: Option<Context>,
    /// Window の地
    window: Option<WindowGround>,
}

/// `[gui.window]`。
#[derive(Deserialize)]
struct WindowGround {
    /// フルスクリーンの Window（macOS のほかは、いつも）に敷く画像のファイル。書いていなければ、kisui-terminal に付いている絵
    image: Option<Spanned<String>>,
}

/// `[gui.window] image` の大きさの上限（バイト）。
const MAX_WINDOW_IMAGE: u64 = 64 * 1024 * 1024;

/// `[gui.context]`。
#[derive(Deserialize)]
struct Context {
    /// メモをプレビューするコマンド（`glow {file}` のように。`{file}` はメモのファイルの絶対パスに置き換える）
    preview: Option<Spanned<String>>,
}

/// `[gui.sidebar]`。
#[derive(Deserialize)]
struct Sidebar {
    /// shj が動いているときの、タブの段の高さの上限（サイドバーの高さに対する %）。書いていなければ画面の元の値（40）
    #[serde(rename = "tabs-height")]
    tabs_height: Option<Spanned<i64>>,
}

/// `[gui.sidebar] tabs-height` に書ける範囲（%）。app/desktop/src/views/main_window/panes.ts の LIMITS.tabs と同じ。
const TABS_HEIGHT_RANGE: std::ops::RangeInclusive<i64> = 10..=90;

/// `[gui.panes]`。
#[derive(Deserialize)]
struct Panes {
    /// Pane どうしと、Pane と Window の端の間のすき間（px）。書いていなければ画面の元の値（`app/desktop/src/panes/gap.ts`）
    gap: Option<Spanned<i64>>,
}

/// `[gui.panes] gap` に書ける範囲（px）。
const PANE_GAP_RANGE: std::ops::RangeInclusive<i64> = 0..=40;

/// `[gui.browser]`。
#[derive(Deserialize)]
struct Browser {
    /// 内蔵ブラウザのタブを使うか。書いていなければ使わない。config.local.toml に書けば、config.toml のものより勝つ
    enabled: Option<bool>,
    /// パスキーのときに外のブラウザへ移り、Cookie を写して戻ってよいサイト（host。#206）
    passkey_sites: Option<Vec<Spanned<String>>>,
}

/// 設定ファイルの GUI の節（`[gui]`）のうち、画面が使うもの。
#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize)]
pub struct GuiConfig {
    pub machines: Vec<ConfigMachine>,
    /// 内蔵ブラウザのタブを使うか（`[gui.browser] enabled`。初めは使わない）
    pub browser: bool,
    /// パスキーのときに外のブラウザへ移ってよいサイト（`[gui.browser] passkey_sites`。native 側だけが使う）
    #[serde(skip)]
    pub passkey_sites: Vec<String>,
    /// `passkey_sites` に書いたが、公開サフィックスなので使わない項目（`.com` など。書いた形のまま。画面が Notice に出す）
    #[serde(rename = "passkeyRejected")]
    pub passkey_rejected: Vec<String>,
    /// 設定で足した Shortcut（`[gui.shortcuts]`。キーの順）
    pub shortcuts: Vec<ConfigShortcut>,
    /// タブの段の高さの上限の元の値（`[gui.sidebar] tabs-height`。サイドバーの高さに対する %）。書いていなければ None（画面が 40 にする）
    #[serde(rename = "sidebarTabsHeight")]
    pub sidebar_tabs_height: Option<u8>,
    /// Pane のすき間（`[gui.panes] gap`。px）。書いていなければ None。画面には命令 `pane_gap` で渡す（Detached Window の画面も使うため）
    #[serde(skip)]
    pub pane_gap: Option<u8>,
    /// フルスクリーンの Window に敷く画像（`[gui.window] image`。書いたままのパス）。画面には命令 `window_image` で中身を渡す
    #[serde(skip)]
    pub window_image: Option<String>,
    /// 手元のマシンの、新しいターミナルが始まるフォルダとシェル（`[server] start_dir`・`[server] shell`）
    #[serde(rename = "localTerminal")]
    pub local_terminal: TermDefaults,
    /// Workspace context のメモをプレビューするコマンドを語に分けたもの（`[gui.context] preview`。#612）。書いていなければ None。
    /// native 側だけが使う（workspace_context.rs。メモを開くたびに読み直す）
    #[serde(skip)]
    pub memo_preview: Option<Vec<String>>,
}

/// 設定ファイルに書いた Shortcut 1 つ。
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct ConfigShortcut {
    /// キー（`Ctrl+Shift+N` など。書き方は画面側が読む）
    pub key: String,
    /// コマンドの名前（`workspace.new`、引数があれば `pane.focus:right`、既定の Shortcut を消すなら `none`）
    pub command: String,
    /// どのファイルに書いたか（0 が `config.toml`、1 が `config.local.toml`）。同じキーを別の書き方（大文字小文字など）で両方に書いたとき、画面が後のものを勝たせる
    pub source: u8,
}

/// 1 つのファイルから読んだもの（書いていない項目は None）。
#[derive(Default)]
struct Parsed {
    machines: Option<Vec<ParsedMachine>>,
    browser: Option<bool>,
    passkey_sites: Option<PasskeySites>,
    shortcuts: Option<BTreeMap<String, String>>,
    sidebar_tabs_height: Option<u8>,
    pane_gap: Option<u8>,
    window_image: Option<String>,
    /// `[server]` の `start_dir` と `shell`（使える形のものだけ）
    local_terminal: TermDefaults,
    /// `[gui.context] preview` を語に分けたもの
    memo_preview: Option<Vec<String>>,
}

/// 1 つのファイルの `[gui.browser] passkey_sites`（`check_sites` が分けたもの）。
struct PasskeySites {
    /// 使う項目
    used: Vec<String>,
    /// 公開サフィックスなので使わない項目
    rejected: Vec<String>,
}

#[derive(Deserialize)]
struct Entry {
    ssh: Spanned<String>,
    name: Option<Spanned<String>>,
    start_dir: Option<Spanned<String>>,
    shell: Option<Spanned<String>>,
    allow_pane_to: Option<Vec<Spanned<String>>>,
}

/// 制御文字が無く、長すぎないか（パスの形の確かめの共通の部分）。
fn plain_path(s: &str) -> bool {
    s.len() <= 4096 && !s.chars().any(|c| c.is_control())
}

/// `start_dir` に書ける形か：絶対パスか、`~`・`~/…`（そのマシンのホーム）。有るかは見ない（リモートのパスは手元で確かめられない）。
pub fn valid_start_dir(s: &str) -> bool {
    plain_path(s) && (s == "~" || s.starts_with("~/") || s.starts_with('/'))
}

/// `shell` に書ける形か：絶対パスか `~/…` の、ファイルのパス。引数は書けない（空白を含むパスは、その名前のファイルとして扱う）。
/// 有るか・実行できるかは見ない（そのマシンの `kisui serve` が、始めるときに確かめる）。
pub fn valid_shell(s: &str) -> bool {
    plain_path(s) && (s.starts_with("~/") || s.starts_with('/')) && !s.ends_with('/')
}

/// 「ローカル」の名前（画面の言葉ごとの、GUI の localLabel。どちらの名前のマシンも出せない）。
const LOCAL_LABELS: [&str; 2] = ["Local", "ローカル"];

/// 設定のフォルダで読むファイル。重ねる順（後のものが勝つ）。
pub const FILES: [&str; 2] = ["config.toml", "config.local.toml"];

/// 設定の置き場所の土台（`$XDG_CONFIG_HOME` が絶対パスならそれ、なければ `~/.config`）。
fn base_dir(config_home: Option<&Path>, home: Option<&Path>) -> Option<PathBuf> {
    Some(match config_home {
        Some(d) if d.is_absolute() => d.to_path_buf(),
        _ => home?.join(".config"),
    })
}

/// `name` の設定フォルダ。nightly は `<name>-nightly`、無ければ `name`。
fn dir_of(base: &Path, name: &str, nightly: bool) -> PathBuf {
    if nightly {
        let n = base.join(format!("{name}-nightly"));
        if n.is_dir() {
            return n;
        }
    }
    base.join(name)
}

/// 設定のフォルダ（kisui-terminal 自身のもの）。`config_home` は `$XDG_CONFIG_HOME`（絶対パスのときだけ使う）、`home` は `$HOME`。
pub fn config_dir(
    config_home: Option<&Path>,
    home: Option<&Path>,
    nightly: bool,
) -> Option<PathBuf> {
    let base = base_dir(config_home, home)?;
    Some(dir_of(&base, "kisui-terminal", nightly))
}

/// 環境（`$XDG_CONFIG_HOME`・`$HOME`・nightly か）。
pub fn env() -> (Option<PathBuf>, Option<PathBuf>, bool) {
    let xdg = std::env::var_os("XDG_CONFIG_HOME").map(PathBuf::from);
    let home = std::env::var_os("HOME").map(PathBuf::from);
    let nightly = matches!(
        crate::locate::split_version(crate::version::get()),
        Some((_, Some(_)))
    );
    (xdg, home, nightly)
}

/// 環境から決めた設定のフォルダ。`$HOME` も `$XDG_CONFIG_HOME` も無ければ None。
pub fn default_dir() -> Option<PathBuf> {
    let (xdg, home, nightly) = env();
    config_dir(xdg.as_deref(), home.as_deref(), nightly)
}

/// 環境から設定のフォルダを決めて読む。
pub fn load_default() -> Result<GuiConfig, String> {
    match default_dir() {
        Some(d) => load_gui(&d),
        None => Ok(GuiConfig::default()),
    }
}

/// 設定のフォルダの 2 つのファイルを読んで重ねる。どちらかに間違いがあれば、全部の間違いを改行でつないで返す。
pub fn load_gui(dir: &Path) -> Result<GuiConfig, String> {
    overlay(dir, FILES.map(|name| load(&dir.join(name))))
}

/// `config.local.toml` の中身を `local_text` にしたときの、重ねたあとの設定。`config.toml` は今あるものを読む。
/// Window が `config.local.toml` を書く前に、これで確かめる（間違いのある設定を書くと、次の起動で Window が出ない）。
pub fn load_with_local(dir: &Path, local_text: &str) -> Result<GuiConfig, String> {
    let [base, local] = FILES;
    overlay(
        dir,
        [
            load(&dir.join(base)),
            parse_at(&dir.join(local), local_text),
        ],
    )
}

/// 2 つのファイルから読んだもの（`FILES` の順）を重ねる。
fn overlay(dir: &Path, files: [Result<Parsed, String>; 2]) -> Result<GuiConfig, String> {
    let mut out = GuiConfig::default();
    let mut errs = Vec::new();
    let mut shortcuts: BTreeMap<String, (String, u8)> = BTreeMap::new();
    for (source, (name, file)) in FILES.into_iter().zip(files).enumerate() {
        match file {
            Ok(p) => {
                // マシンの一覧は ssh の行き先ごとに重ねる（同じ行き先は後のファイルの項目が代わる）
                if let Some(m) = p.machines {
                    if let Err(e) =
                        overlay_machines(&mut out.machines, m, name == FILES[1], &dir.join(name))
                    {
                        errs.push(e);
                    }
                }
                // 書いてあるファイルが、前のファイルのものに勝つ
                if let Some(b) = p.browser {
                    out.browser = b;
                }
                if let Some(s) = p.passkey_sites {
                    out.passkey_sites = s.used;
                    out.passkey_rejected = s.rejected;
                }
                if let Some(h) = p.sidebar_tabs_height {
                    out.sidebar_tabs_height = Some(h);
                }
                if let Some(g) = p.pane_gap {
                    out.pane_gap = Some(g);
                }
                if let Some(i) = p.window_image {
                    out.window_image = Some(i);
                }
                if let Some(w) = p.memo_preview {
                    out.memo_preview = Some(w);
                }
                // `[server]` はキーごとに重ねる（kisui の app/core/settings/settings.go と同じ）
                let t = p.local_terminal;
                if t.start_dir.is_some() {
                    out.local_terminal.start_dir = t.start_dir;
                }
                if t.shell.is_some() {
                    out.local_terminal.shell = t.shell;
                }
                // Shortcut はキーごとに重ねる（同じキーは後のファイルが勝つ）
                if let Some(m) = p.shortcuts {
                    shortcuts.extend(m.into_iter().map(|(k, c)| (k, (c, source as u8))));
                }
            }
            Err(e) => errs.push(e),
        }
    }
    out.shortcuts = shortcuts
        .into_iter()
        .map(|(key, (command, source))| ConfigShortcut {
            key,
            command,
            source,
        })
        .collect();
    if errs.is_empty() {
        Ok(out)
    } else {
        Err(errs.join("\n"))
    }
}

/// 前のファイルまでのマシンの一覧 `base` に、`path` のファイル（`local`：`config.local.toml` か）の一覧 `over` を重ねる。
/// ssh の行き先が同じ項目は、その場所で `over` の項目に代える。`base` に無い項目は、後ろに足す。
/// 重ねたあとに名前が重なったら Err（`over` の項目の行を指す。1 つのファイルの中の重なりは `check_machines` が先に断っている）。
fn overlay_machines(
    base: &mut Vec<ConfigMachine>,
    over: Vec<ParsedMachine>,
    local: bool,
    path: &Path,
) -> Result<(), String> {
    for m in &over {
        let machine = ConfigMachine {
            ssh: m.ssh.clone(),
            name: m.name.clone(),
            local,
            terminal: m.terminal.clone(),
            allow_pane_to: m.allow_pane_to.clone(),
        };
        match base.iter_mut().find(|b| b.ssh == m.ssh) {
            Some(b) => *b = machine,
            None => base.push(machine),
        }
    }
    for m in &over {
        let taken = base
            .iter()
            .any(|b| b.ssh != m.ssh && b.name.as_deref().unwrap_or(&b.ssh) == m.label());
        if taken {
            return Err(format!(
                "{}:{}: gui.machines[{}]: 名前 {} は {} のマシンで使っています",
                path.display(),
                m.line,
                m.index,
                m.label(),
                FILES[0]
            ));
        }
    }
    Ok(())
}

/// `load_gui` のマシンの一覧だけ。
#[cfg(test)]
fn load_dir(dir: &Path) -> Result<Vec<ConfigMachine>, String> {
    load_gui(dir).map(|g| g.machines)
}

/// 設定ファイルを 1 つ読む。無ければ何も書いていないものとする。
fn load(path: &Path) -> Result<Parsed, String> {
    match read_text(path)? {
        Some(text) => parse_at(path, &text),
        None => Ok(Parsed::default()),
    }
}

/// ファイルの中身。無ければ None。
pub fn read_text(path: &Path) -> Result<Option<String>, String> {
    match fs::read(path) {
        Ok(b) => String::from_utf8(b)
            .map(Some)
            .map_err(|_| format!("{}: UTF-8 で読めません", path.display())),
        Err(e) if e.kind() == ErrorKind::NotFound => Ok(None),
        Err(e) => Err(format!("{}: 読めません（{e}）", path.display())),
    }
}

/// `path` のファイルの中身 `text` を読む。間違いは「ファイル:行: 理由」にする。
fn parse_at(path: &Path, text: &str) -> Result<Parsed, String> {
    parse_all(text).map_err(|(line, why)| match line {
        Some(l) => format!("{}:{l}: {why}", path.display()),
        None => format!("{}: {why}", path.display()),
    })
}

/// 画面の言葉（`ui-language`。`"en"` か `"ja"`）。kisui（`app/core/settings/settings.go`）と同じ項目で、同じ 2 つのファイルから読む。
/// `config.local.toml` に書いてあれば、そちらが勝つ。書いていない・`"en"` と `"ja"` のどちらでもない値は、英語にする。
/// 読めないファイルや文字列でない値は、書いていないのと同じに扱う（マシンの一覧の間違いとは分ける。間違いは kisui が知らせる）。
pub fn ui_language(dir: &Path) -> &'static str {
    let mut lang = "en";
    for file in FILES {
        let Ok(text) = fs::read_to_string(dir.join(file)) else {
            continue;
        };
        let Ok(table) = text.parse::<toml::Table>() else {
            continue;
        };
        match table.get("ui-language").and_then(|v| v.as_str()) {
            Some("en") => lang = "en",
            Some("ja") => lang = "ja",
            _ => {}
        }
    }
    lang
}

/// Pane のすき間（`[gui.panes] gap`。px）。書いていない・設定に間違いがあるときは None（画面が元の値を使う）。
/// 間違いは、Main Window の画面が `config_gui` の返事で出す。
pub fn pane_gap_default() -> Option<u8> {
    load_default().ok()?.pane_gap
}

/// フルスクリーンの Window に敷く画像のファイル（`[gui.window] image`。`~/` はホームのフォルダに直す）。書いていない・設定に
/// 間違いがあるときは None。
pub fn window_image_default() -> Option<PathBuf> {
    let image = load_default().ok()?.window_image?;
    match image.strip_prefix("~/") {
        Some(rest) => env().1.map(|home| home.join(rest)),
        None => Some(PathBuf::from(image)),
    }
}

/// `[gui.window] image` のファイルを読む。普通のファイルでないもの・大きすぎるものは断る（画像として読めるかは、画面が確かめる）。
pub fn read_window_image(path: &Path) -> Result<Vec<u8>, String> {
    let fail = |e: &dyn std::fmt::Display| format!("{}: {e}", path.display());
    let meta = std::fs::metadata(path).map_err(|e| fail(&e))?;
    if !meta.is_file() {
        return Err(fail(&"not a file"));
    }
    if meta.len() > MAX_WINDOW_IMAGE {
        return Err(fail(&format!(
            "larger than {} MiB",
            MAX_WINDOW_IMAGE / 1024 / 1024
        )));
    }
    std::fs::read(path).map_err(|e| fail(&e))
}

/// 環境から設定のフォルダを決めて、画面の言葉を答える。フォルダが決まらなければ英語。
pub fn ui_language_default() -> &'static str {
    let (xdg, home, nightly) = env();
    match config_dir(xdg.as_deref(), home.as_deref(), nightly) {
        Some(d) => ui_language(&d),
        None => "en",
    }
}

/// `[gui] mascot`（使うキャラクターの名前）。`config.local.toml` に書いてあれば、そちらが勝つ（空の文字列も。キャラクターを出さない）。
/// 書いていなければ None。実験的な機能なので、読めないファイルや文字列でない値は、書いていないのと同じに扱う（マシンの一覧の間違いとは分ける）。
pub fn mascot_name(dir: &Path) -> Option<String> {
    let mut name = None;
    for file in FILES {
        let Ok(text) = fs::read_to_string(dir.join(file)) else {
            continue;
        };
        let Ok(table) = text.parse::<toml::Table>() else {
            continue;
        };
        if let Some(s) = table
            .get("gui")
            .and_then(|g| g.get("mascot"))
            .and_then(|v| v.as_str())
        {
            name = Some(s.to_string());
        }
    }
    name.filter(|n| !n.is_empty())
}

/// `[gui.notification] sound`（通知で鳴らす音の名前）。`config.local.toml` に書いてあれば、そちらが勝つ。
/// 書いていなければ None（OS の既定の音）。空の文字列は鳴らさない。名前は OS にそのまま渡す（macOS は
/// `/System/Library/Sounds` と `~/Library/Sounds` の音の名前）。読めないファイルや文字列でない値は、書いていないのと同じに扱う。
/// 通知を出すたびに読むので、書き換えは次の通知から効く。
pub fn notification_sound(dir: &Path) -> Option<String> {
    let mut sound = None;
    for file in FILES {
        let Ok(text) = fs::read_to_string(dir.join(file)) else {
            continue;
        };
        let Ok(table) = text.parse::<toml::Table>() else {
            continue;
        };
        if let Some(s) = table
            .get("gui")
            .and_then(|g| g.get("notification"))
            .and_then(|n| n.get("sound"))
            .and_then(|v| v.as_str())
        {
            sound = Some(s.to_string());
        }
    }
    sound
}

/// 選んだキャラクターの名前を、`config.local.toml` の `[gui] mascot` に書く（`config.toml` には書かない。home-manager が置く
/// 読み取り専用のファイルのことがあるため）。ほかの項目・コメント・並びは変えない。ファイルが無ければ作る。
/// 読めない・TOML として壊れているファイルは、上書きせずに Err を返す。
pub fn write_mascot_name(dir: &Path, name: &str) -> Result<(), String> {
    use toml_edit::{Item, Table, Value};
    edit_local(dir, |doc, path| {
        let gui = doc
            .entry("gui")
            .or_insert_with(|| Item::Table(Table::new()));
        if let Some(t) = gui.as_table_mut() {
            // `[gui.browser]` だけを書いたファイルでは `[gui]` の見出しは省かれているので、`mascot` を書くために出す
            t.set_implicit(false);
        }
        let table = gui
            .as_table_like_mut()
            .ok_or_else(|| format!("{}: [gui] が表ではありません", path.display()))?;
        match table.get_mut("mascot").and_then(|i| i.as_value_mut()) {
            // 前の値の前後の空白と、行末のコメントを残す
            Some(v) => {
                let decor = v.decor().clone();
                let mut nv = Value::from(name);
                *nv.decor_mut() = decor;
                *v = nv;
            }
            None => {
                table.insert("mascot", Item::Value(Value::from(name)));
            }
        }
        Ok(())
    })
}

/// `config.local.toml` を読み、`edit` で書き換えて、書き戻す（Window が設定を書く処理は、どれもここを通す）。
/// `edit` には、読んだ中身（コメント・並びを持ったまま）と、ファイルのパス（間違いの文に使う）を渡す。
/// ファイルが無ければ空の中身から始め、設定のフォルダごと作る。読めない・TOML として壊れているファイルは、上書きせずに Err を返す。
/// `edit` が Err を返したら、何も書かない。
/// 読んでから書くまでの間に、この Window のほかの書き込みが挟まらないよう、1 つずつ行う。
pub fn edit_local<E: From<String>>(
    dir: &Path,
    edit: impl FnOnce(&mut toml_edit::DocumentMut, &Path) -> Result<(), E>,
) -> Result<(), E> {
    static WRITING: std::sync::Mutex<()> = std::sync::Mutex::new(());
    let _one_at_a_time = WRITING.lock().unwrap_or_else(|e| e.into_inner());
    let path = dir.join(FILES[1]);
    let text = read_text(&path)?.unwrap_or_default();
    let mut doc: toml_edit::DocumentMut = text
        .parse()
        .map_err(|e: toml_edit::TomlError| unreadable(&path, &text, e.span()))?;
    edit(&mut doc, &path)?;
    fs::create_dir_all(dir).map_err(|e| format!("{}: 作れません（{e}）", dir.display()))?;
    replace_file(&path, doc.to_string().as_bytes())
        .map_err(|e| format!("{}: 書けません（{e}）", path.display()))?;
    Ok(())
}

/// `path` の中身を `bytes` に置き換える。同じフォルダの一時ファイルに書いてから名前を付け替えるので、途中で落ちても、
/// 書きかけを `kisui serve` が読んでも、元の中身か新しい中身のどちらかが見える。
/// `path` がシンボリックリンクなら、リンクの先を置き換える（リンクは外さない）。元の権限は引き継ぐ。
/// 一時ファイルを作れない（フォルダに書けない）ときは、そのまま書き込む。
fn replace_file(path: &Path, bytes: &[u8]) -> std::io::Result<()> {
    use std::io::Write;
    let target = fs::canonicalize(path).unwrap_or_else(|_| path.to_path_buf());
    let (Some(dir), Some(name)) = (target.parent(), target.file_name()) else {
        return fs::write(path, bytes);
    };
    let tmp = dir.join(format!(
        ".{}.kisui-{}",
        name.to_string_lossy(),
        std::process::id()
    ));
    // 作るときは持ち主だけが読み書きできる権限で作り、書き終えてから元の権限に揃える（書いている間、ほかのユーザーに読ませない）
    let mut opts = fs::OpenOptions::new();
    opts.write(true).create_new(true);
    #[cfg(unix)]
    {
        use std::os::unix::fs::OpenOptionsExt;
        opts.mode(0o600);
    }
    // 前に落ちて残った一時ファイルがあれば消してから作る
    let _ = fs::remove_file(&tmp);
    let written = opts.open(&tmp).and_then(|mut f| {
        f.write_all(bytes)?;
        if let Ok(m) = fs::metadata(&target) {
            fs::set_permissions(&tmp, m.permissions())?;
        }
        f.sync_all()
    });
    match written.and_then(|()| fs::rename(&tmp, &target)) {
        Ok(()) => Ok(()),
        Err(_) => {
            let _ = fs::remove_file(&tmp);
            fs::write(&target, bytes)
        }
    }
}

/// TOML として読めないときの理由。場所（行）だけを言い、間違いの文は入れない（その行の中身、たとえば手で書いたパスワードを含むため）。
pub fn unreadable(path: &Path, text: &str, span: Option<std::ops::Range<usize>>) -> String {
    match span {
        Some(r) => format!(
            "{}:{}: TOML として読めません",
            path.display(),
            line_of(text, r.start)
        ),
        None => format!("{}: TOML として読めません", path.display()),
    }
}

/// 1 始まりの行番号。
pub fn line_of(text: &str, offset: usize) -> usize {
    let end = offset.min(text.len());
    text.as_bytes()[..end]
        .iter()
        .filter(|&&b| b == b'\n')
        .count()
        + 1
}

/// 1 つのファイルの `[[gui.machines]]`。書いていなければ None。
#[cfg(test)]
fn parse_file(text: &str) -> Result<Option<Vec<ConfigMachine>>, (Option<usize>, String)> {
    let machines = |list: Vec<ParsedMachine>| {
        list.into_iter()
            .map(|m| ConfigMachine {
                ssh: m.ssh,
                name: m.name,
                local: false,
                terminal: m.terminal,
                allow_pane_to: m.allow_pane_to,
            })
            .collect()
    };
    parse_all(text).map(|p| p.machines.map(machines))
}

/// 1 つのファイルの `[gui]` の、画面が使う項目。
fn parse_all(text: &str) -> Result<Parsed, (Option<usize>, String)> {
    let file: File = toml::from_str(text).map_err(|e| {
        (
            e.span().map(|s| line_of(text, s.start)),
            e.message().to_string(),
        )
    })?;
    let server_text = |key: &str, valid: fn(&str) -> bool| {
        let v = file.server.as_ref()?.get(key)?.as_str()?;
        valid(v).then(|| v.to_string())
    };
    let local_terminal = TermDefaults {
        start_dir: server_text("start_dir", valid_start_dir),
        shell: server_text("shell", valid_shell),
    };
    let Some(gui) = file.gui else {
        return Ok(Parsed {
            local_terminal,
            ..Parsed::default()
        });
    };
    let (browser, passkey_sites) = match gui.browser {
        Some(b) => (
            b.enabled,
            b.passkey_sites.map(|s| check_sites(text, &s)).transpose()?,
        ),
        None => (None, None),
    };
    let shortcuts = gui.shortcuts;
    let sidebar_tabs_height = match gui.sidebar.and_then(|s| s.tabs_height) {
        Some(h) => Some(check_tabs_height(text, &h)?),
        None => None,
    };
    let pane_gap = match gui.panes.and_then(|p| p.gap) {
        Some(g) => Some(check_pane_gap(text, &g)?),
        None => None,
    };
    let window_image = match gui.window.and_then(|w| w.image) {
        Some(i) => Some(check_window_image(text, &i)?),
        None => None,
    };
    let machines = match gui.machines {
        Some(entries) => Some(check_machines(text, entries)?),
        None => None,
    };
    let memo_preview = match gui.context.and_then(|c| c.preview) {
        Some(p) => Some(check_preview(text, &p)?),
        None => None,
    };
    Ok(Parsed {
        machines,
        browser,
        passkey_sites,
        shortcuts,
        sidebar_tabs_height,
        pane_gap,
        window_image,
        local_terminal,
        memo_preview,
    })
}

/// `[gui.context] preview` の長さの上限（バイト）。
const MAX_PREVIEW: usize = 4096;
/// `[gui.context] preview` の中で、メモのファイルの絶対パスに置き換える印。
pub const FILE_SLOT: &str = "{file}";

/// コマンドの文字列を語に分ける（シェルは通さない。#612）。空白とタブで分け、`'…'` の中はそのまま、`"…"` の中は `\"` と `\\` だけを
/// 1 文字に直し、引用の外の `\` は次の 1 文字をそのまま使う。`$`・`;`・`|`・`*` などは、ただの文字として語に入る（展開しない）。
/// 閉じていない引用・最後の `\` は間違い。語が 1 つも無ければ空の一覧。
pub fn split_words(s: &str) -> Result<Vec<String>, String> {
    let mut words = Vec::new();
    let mut cur = String::new();
    // 語を読んでいる途中か（`""` だけの空の語も 1 語に数える）
    let mut in_word = false;
    let mut chars = s.chars();
    while let Some(c) = chars.next() {
        match c {
            ' ' | '\t' => {
                if in_word {
                    words.push(std::mem::take(&mut cur));
                    in_word = false;
                }
            }
            '\'' => {
                in_word = true;
                loop {
                    match chars.next() {
                        Some('\'') => break,
                        Some(x) => cur.push(x),
                        None => return Err("a ' is not closed".into()),
                    }
                }
            }
            '"' => {
                in_word = true;
                loop {
                    match chars.next() {
                        Some('"') => break,
                        Some('\\') => match chars.next() {
                            Some(x @ ('"' | '\\')) => cur.push(x),
                            Some(x) => {
                                cur.push('\\');
                                cur.push(x);
                            }
                            None => return Err("a \" is not closed".into()),
                        },
                        Some(x) => cur.push(x),
                        None => return Err("a \" is not closed".into()),
                    }
                }
            }
            '\\' => {
                in_word = true;
                match chars.next() {
                    Some(x) => cur.push(x),
                    None => return Err("the command ends with \\".into()),
                }
            }
            x => {
                in_word = true;
                cur.push(x);
            }
        }
    }
    if in_word {
        words.push(cur);
    }
    Ok(words)
}

/// `[gui.context] preview` を確かめて語に分ける。長すぎる・制御文字（タブのほか）がある・語に分けられない・語が無い・
/// 最初の語（動かすコマンド）が空か、`-` で始まるか、`{file}` を含むものは間違い。
pub fn preview_words(v: &str) -> Result<Vec<String>, String> {
    if v.len() > MAX_PREVIEW {
        return Err(format!("too long (at most {MAX_PREVIEW} bytes)"));
    }
    if v.chars().any(|c| c.is_control() && c != '\t') {
        return Err("a control character cannot be written".into());
    }
    let words = split_words(v)?;
    let Some(first) = words.first() else {
        return Err("no command".into());
    };
    if first.is_empty() || first.starts_with('-') || first.contains(FILE_SLOT) {
        return Err("the first word must be the command".into());
    }
    Ok(words)
}

/// `[gui.context] preview` を確かめる（間違いは、その行を指す）。
fn check_preview(text: &str, p: &Spanned<String>) -> Result<Vec<String>, (Option<usize>, String)> {
    preview_words(p.get_ref()).map_err(|why| {
        (
            Some(line_of(text, p.span().start)),
            format!(
                "gui.context.preview: {why}（メモをプレビューするコマンド。glow {{file}} のように書きます。{{file}} はメモのファイルに置き換わります）"
            ),
        )
    })
}

/// host の名前として使えるか。小文字の英数字・`-`・`.` だけで、`.` で始まらず終わらず、`..` を含まない。
fn valid_host_name(s: &str) -> bool {
    !s.is_empty()
        && s.len() <= 253
        && !s.starts_with('.')
        && !s.ends_with('.')
        && !s.contains("..")
        && s.chars()
            .all(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || c == '-' || c == '.')
}

/// サイトの名前として使えるか。`github.com` のような host（ページの host と完全に同じものに当たる）か、
/// 先頭に `.` を 1 つ付けた `.google.com`（そのドメインとすべてのサブドメインに当たる。passkey.rs の `site_matches`）。
/// scheme・ポート・パス・`*` は書けない。
pub fn valid_site(s: &str) -> bool {
    valid_host_name(s.strip_prefix('.').unwrap_or(s))
}

/// `.google.com` の書き方の項目で、ドメイン（`.` の後ろ）が公開サフィックス（Public Suffix List にあり、誰でもその下に
/// サブドメインを持てる名前。`com`・`co.jp`・`github.io`）か。そう書くと、他人のサイトの Cookie まで写す対象になる。
/// 一覧に無い最上位のドメイン（`internal` など）も、一覧の決まり（`*`）どおり公開サフィックスと見る。
/// 名前そのものは公開サフィックスでなくても、一覧に `*.<名前>` の決まりがあるもの（`kobe.jp`。`x.kobe.jp` はどれも公開サフィックス）も
/// 同じに扱う（その下は他人のサイト）。
/// `github.com` の書き方（host と完全に同じものだけに当たる）は見ない（false）。
pub fn public_suffix_site(s: &str) -> bool {
    let Some(name) = s.strip_prefix('.') else {
        return false;
    };
    let is_suffix = |n: &str| crate::public_suffix::public_suffix(n) == n;
    // 一覧に無い名前を 1 つ下に付けて、`*.<名前>` の決まりに当たるかを見る
    is_suffix(name) || is_suffix(&format!("kisui-terminal-probe.{name}"))
}

/// `[gui.browser] passkey_sites` を確かめる（重なりは 1 つにまとめる）。使う項目と、公開サフィックスなので使わない項目に分ける。
fn check_sites(
    text: &str,
    sites: &[Spanned<String>],
) -> Result<PasskeySites, (Option<usize>, String)> {
    let mut used: Vec<String> = Vec::new();
    let mut rejected: Vec<String> = Vec::new();
    for (i, s) in sites.iter().enumerate() {
        let v = s.get_ref();
        if !valid_site(v) {
            return Err((
                Some(line_of(text, s.span().start)),
                format!(
                    "gui.browser.passkey_sites[{i}]: サイトの名前（github.com のような host か、サブドメインもまとめる .google.com。小文字。https:// やパスは書かない）ではありません"
                ),
            ));
        }
        let to = if public_suffix_site(v) {
            &mut rejected
        } else {
            &mut used
        };
        if !to.contains(v) {
            to.push(v.clone());
        }
    }
    Ok(PasskeySites { used, rejected })
}

/// `[gui.panes] gap` を確かめる（範囲外は間違いにする）。
fn check_pane_gap(text: &str, g: &Spanned<i64>) -> Result<u8, (Option<usize>, String)> {
    let v = *g.get_ref();
    if PANE_GAP_RANGE.contains(&v) {
        Ok(v as u8)
    } else {
        Err((
            Some(line_of(text, g.span().start)),
            format!(
                "gui.panes.gap: {}〜{} の整数（px）を書きます",
                PANE_GAP_RANGE.start(),
                PANE_GAP_RANGE.end()
            ),
        ))
    }
}

/// `[gui.window] image` を確かめる（どのフォルダから数えるか決まらない、相対のパスは間違いにする）。
fn check_window_image(text: &str, i: &Spanned<String>) -> Result<String, (Option<usize>, String)> {
    let v = i.get_ref();
    if v.starts_with('/') || v.starts_with("~/") {
        Ok(v.clone())
    } else {
        Err((
            Some(line_of(text, i.span().start)),
            "gui.window.image: 画像のファイルを、/ か ~/ で始まるパスで書きます".into(),
        ))
    }
}

/// `[gui.sidebar] tabs-height` を確かめる（範囲外は間違いにする）。
fn check_tabs_height(text: &str, h: &Spanned<i64>) -> Result<u8, (Option<usize>, String)> {
    let v = *h.get_ref();
    if TABS_HEIGHT_RANGE.contains(&v) {
        Ok(v as u8)
    } else {
        Err((
            Some(line_of(text, h.span().start)),
            format!(
                "gui.sidebar.tabs-height: {}〜{} の整数（サイドバーの高さに対する %）を書きます",
                TABS_HEIGHT_RANGE.start(),
                TABS_HEIGHT_RANGE.end()
            ),
        ))
    }
}

/// 1 つのファイルの `[[gui.machines]]` を確かめる（2 つのファイルを重ねたあとの名前の重なりは `overlay_machines` が見る）。
fn check_machines(
    text: &str,
    entries: Vec<Entry>,
) -> Result<Vec<ParsedMachine>, (Option<usize>, String)> {
    let mut out: Vec<ParsedMachine> = Vec::new();
    let mut targets = HashSet::new();
    let mut labels = HashSet::new();
    for (i, e) in entries.into_iter().enumerate() {
        let at = |s: &Spanned<String>| Some(line_of(text, s.span().start));
        let ssh = e.ssh.get_ref().clone();
        if !valid_host(&ssh) {
            return Err((
                at(&e.ssh),
                format!(
                    "gui.machines[{i}].ssh: ssh の行き先に使えません（空・- や @ で始まる・空白や制御文字を含む・長すぎる、のどれか）"
                ),
            ));
        }
        if !targets.insert(ssh.clone()) {
            return Err((
                at(&e.ssh),
                format!("gui.machines[{i}].ssh: {ssh} は前にも書いてあります"),
            ));
        }
        let name = match &e.name {
            None => None,
            Some(n) => {
                let t = n.get_ref().trim();
                if t.is_empty() {
                    return Err((
                        at(n),
                        format!(
                            "gui.machines[{i}].name: 名前が空です（省くと ssh の行き先を出します）"
                        ),
                    ));
                }
                Some(t.to_string())
            }
        };
        let label = name.clone().unwrap_or_else(|| ssh.clone());
        if LOCAL_LABELS.contains(&label.as_str()) || !labels.insert(label.clone()) {
            let n = e.name.as_ref().unwrap_or(&e.ssh);
            return Err((
                at(n),
                format!("gui.machines[{i}]: 名前 {label} はほかのマシンで使っています"),
            ));
        }
        let path = |key: &str, v: &Option<Spanned<String>>, valid: fn(&str) -> bool, form: &str| {
            match v {
            None => Ok(None),
            Some(s) if valid(s.get_ref()) => Ok(Some(s.get_ref().clone())),
            Some(s) => Err((
                at(s),
                format!(
                    "gui.machines[{i}].{key}: {form}を書きます（そのマシンでのパス。制御文字は書けません。省くと、そのマシンの設定のまま）"
                ),
            )),
        }
        };
        let terminal = TermDefaults {
            start_dir: path(
                "start_dir",
                &e.start_dir,
                valid_start_dir,
                "絶対パスか、~ で始まるパス",
            )?,
            shell: path(
                "shell",
                &e.shell,
                valid_shell,
                "シェルのファイルの絶対パスか、~/ で始まるパス（引数は書けません）",
            )?,
        };
        let line = line_of(text, e.name.as_ref().unwrap_or(&e.ssh).span().start);
        // 前後の空白を除き、重なりは 1 つにまとめる
        let mut allow_pane_to: Vec<String> = Vec::new();
        for (j, m) in e.allow_pane_to.iter().flatten().enumerate() {
            let t = m.get_ref().trim();
            if t.is_empty() {
                return Err((
                    at(m),
                    format!("gui.machines[{i}].allow_pane_to[{j}]: 名前が空です"),
                ));
            }
            if !allow_pane_to.iter().any(|x| x == t) {
                allow_pane_to.push(t.to_string());
            }
        }
        out.push(ParsedMachine {
            ssh,
            name,
            terminal,
            allow_pane_to,
            index: i,
            line,
        });
    }
    Ok(out)
}

#[cfg(test)]
mod tests {
    use super::*;

    /// 1 つのファイルの一覧（書いていなければ空）。
    fn parse(text: &str) -> Result<Vec<ConfigMachine>, (Option<usize>, String)> {
        parse_file(text).map(Option::unwrap_or_default)
    }

    fn err(text: &str) -> (Option<usize>, String) {
        parse(text).unwrap_err()
    }

    #[test]
    fn no_gui_section_is_empty() {
        assert_eq!(parse("theme = \"x\"\n[editor]\nfoo = 1\n").unwrap(), vec![]);
        assert_eq!(parse("").unwrap(), vec![]);
    }

    #[test]
    fn reads_machines_and_ignores_other_sections() {
        let got = parse(
            "theme = \"x\"\n[server]\nidle_stop_days = 1\n\n[[gui.machines]]\nssh = \"dev-vm\"\nname = \"dev\"\n\n[[gui.machines]]\nssh = \"build\"\n",
        )
        .unwrap();
        assert_eq!(
            got,
            vec![
                ConfigMachine {
                    ssh: "dev-vm".into(),
                    name: Some("dev".into()),
                    local: false,
                    terminal: TermDefaults::default(),
                    allow_pane_to: vec![],
                },
                ConfigMachine {
                    ssh: "build".into(),
                    name: None,
                    local: false,
                    terminal: TermDefaults::default(),
                    allow_pane_to: vec![],
                },
            ]
        );
    }

    #[test]
    fn syntax_error_has_a_line() {
        let (line, _) = err("a = 1\nb = \n");
        assert!(line.is_some());
    }

    #[test]
    fn wrong_type_has_a_line() {
        let (line, _) = err("[[gui.machines]]\nssh = 1\n");
        assert_eq!(line, Some(2));
    }

    #[test]
    fn unknown_keys_are_skipped() {
        let got = parse("[[gui.machines]]\nssh = \"a\"\nhost = \"b\"\n[gui]\ncolor = 1\n").unwrap();
        assert_eq!(got.len(), 1);
    }

    #[test]
    fn missing_ssh_is_an_error() {
        let (_, why) = err("[[gui.machines]]\nname = \"a\"\n");
        assert!(why.contains("ssh"), "{why}");
    }

    #[test]
    fn bad_target_names_and_repeats() {
        let (line, _) = err("[[gui.machines]]\nssh = \"-oProxy\"\n");
        assert_eq!(line, Some(2));
        let (line, _) = err("[[gui.machines]]\nssh = \"a\"\n[[gui.machines]]\nssh = \"a\"\n");
        assert_eq!(line, Some(4));
        let (line, _) = err("[[gui.machines]]\nssh = \"a\"\nname = \"x\"\n[[gui.machines]]\nssh = \"b\"\nname = \"x\"\n");
        assert_eq!(line, Some(6));
        let (line, _) = err("[[gui.machines]]\nssh = \"a\"\nname = \"ローカル\"\n");
        assert_eq!(line, Some(3));
        let (line, _) = err("[[gui.machines]]\nssh = \"a\"\nname = \"Local\"\n");
        assert_eq!(line, Some(3));
        let (line, _) = err("[[gui.machines]]\nssh = \"a\"\nname = \"  \"\n");
        assert_eq!(line, Some(3));
        // 名前を省いたマシンの行き先と、別のマシンの名前が重なる
        let (line, _) =
            err("[[gui.machines]]\nssh = \"a\"\n[[gui.machines]]\nssh = \"b\"\nname = \"a\"\n");
        assert_eq!(line, Some(5));
    }

    #[test]
    fn path_is_kisui_terminals_own() {
        let home = Path::new("/home/u");
        assert_eq!(
            config_dir(None, Some(home), false).unwrap(),
            Path::new("/home/u/.config/kisui-terminal")
        );
        assert_eq!(
            config_dir(Some(Path::new("/x")), Some(home), false).unwrap(),
            Path::new("/x/kisui-terminal")
        );
        // 絶対パスでない XDG_CONFIG_HOME は使わない
        assert_eq!(
            config_dir(Some(Path::new("rel")), Some(home), false).unwrap(),
            Path::new("/home/u/.config/kisui-terminal")
        );
        assert!(config_dir(None, None, false).is_none());
    }

    #[test]
    fn nightly_dir_only_when_it_exists() {
        let tmp = std::env::temp_dir().join(format!("kisui-gui-cfg-{}", std::process::id()));
        let _ = fs::remove_dir_all(&tmp);
        fs::create_dir_all(tmp.join("kisui-terminal")).unwrap();
        assert_eq!(
            config_dir(Some(&tmp), None, true).unwrap(),
            tmp.join("kisui-terminal")
        );
        fs::create_dir_all(tmp.join("kisui-terminal-nightly")).unwrap();
        assert_eq!(
            config_dir(Some(&tmp), None, true).unwrap(),
            tmp.join("kisui-terminal-nightly")
        );
        assert_eq!(
            config_dir(Some(&tmp), None, false).unwrap(),
            tmp.join("kisui-terminal")
        );
        let _ = fs::remove_dir_all(&tmp);
    }

    #[test]
    fn missing_dir_is_empty() {
        assert_eq!(load_dir(Path::new("/nonexistent")).unwrap(), vec![]);
    }

    // 以前の版の `[gui] url_open` が残っていても、間違いにしない（値が何でも無視する）
    #[test]
    fn old_url_open_is_ignored() {
        for v in ["\"builtin\"", "\"external\"", "\"firefox\"", "1"] {
            let text = format!("[gui]\nurl_open = {v}\n[[gui.machines]]\nssh = \"a\"\n");
            let m = parse(&text).unwrap();
            assert_eq!(m.len(), 1, "{v}");
            assert_eq!(m[0].ssh, "a", "{v}");
        }
    }

    /// 空の一時フォルダを作る。
    fn temp_dir(name: &str) -> PathBuf {
        let d = std::env::temp_dir().join(format!("kisui-gui-{name}-{}", std::process::id()));
        let _ = fs::remove_dir_all(&d);
        fs::create_dir_all(&d).unwrap();
        d
    }

    fn machine(ssh: &str) -> ConfigMachine {
        ConfigMachine {
            ssh: ssh.into(),
            name: None,
            local: false,
            terminal: TermDefaults::default(),
            allow_pane_to: vec![],
        }
    }

    /// config.local.toml のマシン。
    fn local(ssh: &str, name: Option<&str>) -> ConfigMachine {
        ConfigMachine {
            ssh: ssh.into(),
            name: name.map(str::to_string),
            local: true,
            terminal: TermDefaults::default(),
            allow_pane_to: vec![],
        }
    }

    // 2 つのファイルの一覧は、ssh の行き先ごとに重ねる。同じ行き先は config.local.toml の項目が代わり、片方にしかない項目は残る
    #[test]
    fn local_merges_machines_by_ssh() {
        let d = temp_dir("local-merges");
        fs::write(
            d.join("config.toml"),
            "[[gui.machines]]\nssh = \"a\"\n[[gui.machines]]\nssh = \"b\"\nname = \"bee\"\n[[gui.machines]]\nssh = \"c\"\n",
        )
        .unwrap();
        let named = |ssh: &str, name: &str| ConfigMachine {
            name: Some(name.into()),
            ..machine(ssh)
        };
        let base = vec![machine("a"), named("b", "bee"), machine("c")];
        assert_eq!(load_dir(&d).unwrap(), base);
        // 一覧の無い config.local.toml は、config.toml の一覧を変えない
        fs::write(
            d.join("config.local.toml"),
            "[server]\nidle_stop_days = 1\n",
        )
        .unwrap();
        assert_eq!(load_dir(&d).unwrap(), base);
        // 空の一覧も、何も足さず、何も消さない
        fs::write(d.join("config.local.toml"), "[gui]\nmachines = []\n").unwrap();
        assert_eq!(load_dir(&d).unwrap(), base);
        // config.toml の順のまま、同じ行き先（b）はその場所で代わり、config.local.toml にだけある項目（d）は後ろに続く
        fs::write(
            d.join("config.local.toml"),
            "[[gui.machines]]\nssh = \"d\"\n[[gui.machines]]\nssh = \"b\"\nname = \"B\"\n",
        )
        .unwrap();
        assert_eq!(
            load_dir(&d).unwrap(),
            vec![
                machine("a"),
                local("b", Some("B")),
                machine("c"),
                local("d", None)
            ]
        );
        // 項目は丸ごと代わる。config.toml にだけ書いた名前は引き継がない
        fs::write(
            d.join("config.local.toml"),
            "[[gui.machines]]\nssh = \"b\"\n",
        )
        .unwrap();
        assert_eq!(
            load_dir(&d).unwrap(),
            vec![machine("a"), local("b", None), machine("c")]
        );
        // config.local.toml だけでもよい
        fs::remove_file(d.join("config.toml")).unwrap();
        assert_eq!(load_dir(&d).unwrap(), vec![local("b", None)]);
        let _ = fs::remove_dir_all(&d);
    }

    // 重ねたあとに名前が重なったら、config.local.toml の行を指して間違いにする。代わった項目の前の名前とは重ならない
    #[test]
    fn merged_machine_names_must_differ() {
        let d = temp_dir("local-names");
        fs::write(
            d.join("config.toml"),
            "[[gui.machines]]\nssh = \"a\"\nname = \"x\"\n[[gui.machines]]\nssh = \"b\"\n",
        )
        .unwrap();
        let local_path = d.join("config.local.toml");
        // 名前が config.toml のマシンの名前と同じ
        fs::write(&local_path, "[[gui.machines]]\nssh = \"c\"\nname = \"x\"\n").unwrap();
        let e = load_dir(&d).unwrap_err();
        assert!(
            e.starts_with(&format!("{}:3: gui.machines[0]: ", local_path.display())),
            "{e}"
        );
        // 名前を省いた項目の ssh の行き先が、config.toml のマシンの名前と同じ
        fs::write(
            &local_path,
            "[[gui.machines]]\nssh = \"z\"\n[[gui.machines]]\nssh = \"x\"\n",
        )
        .unwrap();
        let e = load_dir(&d).unwrap_err();
        assert!(
            e.starts_with(&format!("{}:4: gui.machines[1]: ", local_path.display())),
            "{e}"
        );
        // 名前が config.toml のマシンの ssh の行き先と同じ
        fs::write(&local_path, "[[gui.machines]]\nssh = \"c\"\nname = \"b\"\n").unwrap();
        assert!(load_dir(&d).is_err());
        // a を代えた項目は、a の前の名前（x）を使える。a が手放した名前は、ほかの項目が使える
        fs::write(&local_path, "[[gui.machines]]\nssh = \"a\"\nname = \"x\"\n").unwrap();
        assert_eq!(
            load_dir(&d).unwrap(),
            vec![local("a", Some("x")), machine("b")]
        );
        fs::write(
            &local_path,
            "[[gui.machines]]\nssh = \"a\"\nname = \"y\"\n[[gui.machines]]\nssh = \"c\"\nname = \"x\"\n",
        )
        .unwrap();
        assert_eq!(
            load_dir(&d).unwrap(),
            vec![local("a", Some("y")), machine("b"), local("c", Some("x"))]
        );
        // 書く前の確かめ（load_with_local）も同じ結果になる。ファイルは変えない
        assert!(load_with_local(&d, "[[gui.machines]]\nssh = \"c\"\nname = \"x\"\n").is_err());
        assert!(load_with_local(&d, "[[gui.machines]]\nssh = \"c\"\n").is_ok());
        assert!(load_with_local(&d, "[[gui.machines]]\nssh = \"-o\"\n").is_err());
        assert_eq!(load_dir(&d).unwrap().len(), 3);
        let _ = fs::remove_dir_all(&d);
    }

    // 間違いは、どちらのファイルのものも、ファイルの場所を付けて出す
    #[test]
    fn errors_of_both_files() {
        let d = temp_dir("errs");
        fs::write(d.join("config.toml"), "[[gui.machines]]\nssh = 1\n").unwrap();
        fs::write(d.join("config.local.toml"), "a = \n").unwrap();
        let e = load_dir(&d).unwrap_err();
        let lines: Vec<&str> = e.lines().collect();
        assert_eq!(lines.len(), 2, "{e}");
        assert!(
            lines[0].starts_with(&format!("{}:2: ", d.join("config.toml").display())),
            "{e}"
        );
        assert!(
            lines[1].starts_with(&format!("{}:1: ", d.join("config.local.toml").display())),
            "{e}"
        );
        let _ = fs::remove_dir_all(&d);
    }

    // [gui.notification] sound は config.local.toml が勝つ。空の文字列は鳴らさない（Some("")）
    #[test]
    fn notification_sound_local_wins() {
        let d = temp_dir("notification-sound");
        assert_eq!(notification_sound(&d), None);
        fs::write(
            d.join("config.toml"),
            "[gui.notification]\nsound = \"Glass\"\n",
        )
        .unwrap();
        assert_eq!(notification_sound(&d).as_deref(), Some("Glass"));
        fs::write(
            d.join("config.local.toml"),
            "[gui.notification]\nsound = \"Ping\"\n",
        )
        .unwrap();
        assert_eq!(notification_sound(&d).as_deref(), Some("Ping"));
        // 文字列でない値は、書いていないのと同じ（config.toml の値を使う）
        fs::write(
            d.join("config.local.toml"),
            "[gui.notification]\nsound = 5\n",
        )
        .unwrap();
        assert_eq!(notification_sound(&d).as_deref(), Some("Glass"));
        fs::write(
            d.join("config.local.toml"),
            "[gui.notification]\nsound = \"\"\n",
        )
        .unwrap();
        assert_eq!(notification_sound(&d).as_deref(), Some(""));
        // マシンの一覧の読み取りは、この節を読み飛ばす
        fs::write(
            d.join("config.toml"),
            "[gui.notification]\nsound = \"Glass\"\n[[gui.machines]]\nssh = \"a\"\n",
        )
        .unwrap();
        assert!(load_gui(&d).is_ok());
        let _ = fs::remove_dir_all(&d);
    }

    // [gui] mascot は config.local.toml が勝つ。空の文字列は出さない
    #[test]
    fn mascot_name_local_wins() {
        let d = temp_dir("mascot");
        assert_eq!(mascot_name(&d), None);
        fs::write(d.join("config.toml"), "[gui]\nmascot = \"neko\"\n").unwrap();
        assert_eq!(mascot_name(&d).as_deref(), Some("neko"));
        fs::write(
            d.join("config.local.toml"),
            "[server]\nidle_stop_days = 1\n",
        )
        .unwrap();
        assert_eq!(mascot_name(&d).as_deref(), Some("neko"));
        fs::write(d.join("config.local.toml"), "[gui]\nmascot = \"inu\"\n").unwrap();
        assert_eq!(mascot_name(&d).as_deref(), Some("inu"));
        // 文字列でない値は、書いていないのと同じ（config.toml の値を使う）
        fs::write(d.join("config.local.toml"), "[gui]\nmascot = 5\n").unwrap();
        assert_eq!(mascot_name(&d).as_deref(), Some("neko"));
        fs::write(d.join("config.local.toml"), "[gui]\nmascot = \"\"\n").unwrap();
        assert_eq!(mascot_name(&d), None);
        // マシンの一覧は mascot を読み飛ばす
        fs::write(
            d.join("config.toml"),
            "[gui]\nmascot = \"neko\"\n[[gui.machines]]\nssh = \"a\"\n",
        )
        .unwrap();
        fs::remove_file(d.join("config.local.toml")).unwrap();
        assert_eq!(load_dir(&d).unwrap(), vec![machine("a")]);
        let _ = fs::remove_dir_all(&d);
    }

    // `ui-language`（#174）。無い・分からない値は英語、config.local.toml が勝つ
    #[test]
    fn ui_language_local_wins() {
        let d = temp_dir("ui-language");
        assert_eq!(ui_language(&d), "en");
        fs::write(d.join("config.toml"), "ui-language = \"ja\"\n").unwrap();
        assert_eq!(ui_language(&d), "ja");
        fs::write(d.join("config.local.toml"), "ui-language = \"en\"\n").unwrap();
        assert_eq!(ui_language(&d), "en");
        // 分からない値・文字列でない値は、書いていないのと同じ（前のファイルの値を使う）
        fs::write(d.join("config.local.toml"), "ui-language = \"fr\"\n").unwrap();
        assert_eq!(ui_language(&d), "ja");
        fs::write(d.join("config.local.toml"), "ui-language = 5\n").unwrap();
        assert_eq!(ui_language(&d), "ja");
        // マシンの一覧は ui-language を読み飛ばす
        fs::write(
            d.join("config.toml"),
            "ui-language = \"ja\"\n[[gui.machines]]\nssh = \"a\"\n",
        )
        .unwrap();
        fs::remove_file(d.join("config.local.toml")).unwrap();
        assert_eq!(load_dir(&d).unwrap(), vec![machine("a")]);
        let _ = fs::remove_dir_all(&d);
    }

    // [gui.shortcuts]（#199）。キーごとに重ね、同じキーは config.local.toml が勝つ。間違った型は間違いにする
    #[test]
    fn shortcuts_merge_by_key() {
        let d = temp_dir("shortcuts");
        assert!(load_gui(&d).unwrap().shortcuts.is_empty());
        fs::write(
            d.join("config.toml"),
            "[gui.shortcuts]\n\"Ctrl+Shift+N\" = \"workspace.new\"\n\"Cmd+D\" = \"none\"\n",
        )
        .unwrap();
        fs::write(
            d.join("config.local.toml"),
            "[gui.shortcuts]\n\"Ctrl+Shift+N\" = \"pane.focus:left\"\n\"Alt+J\" = \"pane.focus:down\"\n",
        )
        .unwrap();
        let got: Vec<(String, String)> = load_gui(&d)
            .unwrap()
            .shortcuts
            .into_iter()
            .map(|s| (s.key, s.command))
            .collect();
        let pair = |k: &str, c: &str| (k.to_string(), c.to_string());
        assert_eq!(
            got,
            vec![
                pair("Alt+J", "pane.focus:down"),
                pair("Cmd+D", "none"),
                pair("Ctrl+Shift+N", "pane.focus:left"),
            ]
        );
        fs::write(d.join("config.local.toml"), "[gui.shortcuts]\nx = 1\n").unwrap();
        assert!(load_gui(&d).is_err());
        let _ = fs::remove_dir_all(&d);
    }

    // config.nix は読まない
    #[test]
    fn config_nix_is_not_read() {
        let d = temp_dir("nix");
        fs::write(
            d.join("config.nix"),
            "{ gui.machines = [ { ssh = \"a\"; } ]; }\n",
        )
        .unwrap();
        assert_eq!(load_dir(&d).unwrap(), vec![]);
        let _ = fs::remove_dir_all(&d);
    }

    // 選んだキャラクターは config.local.toml に書く。config.toml は触らない（読み取り専用でもよい）。ほかの項目とコメントは残す
    #[test]
    fn write_mascot_name_keeps_the_rest() {
        use std::os::unix::fs::PermissionsExt;
        let d = temp_dir("write-mascot");
        // ファイルが無ければ作る。config.toml は作らない
        write_mascot_name(&d, "neko").unwrap();
        assert_eq!(
            fs::read_to_string(d.join("config.local.toml")).unwrap(),
            "[gui]\nmascot = \"neko\"\n"
        );
        assert!(!d.join("config.toml").exists());
        // 読み取り専用の config.toml があっても書ける。config.toml の名前より勝つ
        fs::write(d.join("config.toml"), "[gui]\nmascot = \"inu\"\n").unwrap();
        fs::set_permissions(d.join("config.toml"), fs::Permissions::from_mode(0o444)).unwrap();
        write_mascot_name(&d, "tori").unwrap();
        assert_eq!(mascot_name(&d).as_deref(), Some("tori"));
        assert_eq!(
            fs::read_to_string(d.join("config.toml")).unwrap(),
            "[gui]\nmascot = \"inu\"\n"
        );
        // 前の値だけを替える。行末のコメントも、ほかの項目と表も残す
        let src = "# 自分の設定\n[gui]\nmascot = \"inu\" # 前のキャラクター\n\n[gui.browser]\nenabled = true\n\n[[gui.machines]]\nssh = \"a\"\n";
        fs::write(d.join("config.local.toml"), src).unwrap();
        write_mascot_name(&d, "neko").unwrap();
        assert_eq!(
            fs::read_to_string(d.join("config.local.toml")).unwrap(),
            src.replace("\"inu\"", "\"neko\"")
        );
        // `[gui]` の見出しが無いファイル（`[gui.browser]` だけ）には、見出しごと足す
        let src = "# コメント\n[gui.browser]\nenabled = true\n";
        fs::write(d.join("config.local.toml"), src).unwrap();
        write_mascot_name(&d, "neko").unwrap();
        let out = fs::read_to_string(d.join("config.local.toml")).unwrap();
        assert!(out.contains("# コメント\n"), "{out}");
        assert!(out.contains("enabled = true"), "{out}");
        assert_eq!(mascot_name(&d).as_deref(), Some("neko"));
        assert!(load_gui(&d).unwrap().browser);
        // [gui] の無いファイル
        fs::write(d.join("config.local.toml"), "# だけ\n").unwrap();
        write_mascot_name(&d, "neko").unwrap();
        assert_eq!(mascot_name(&d).as_deref(), Some("neko"));
        // 壊れたファイルは上書きしない
        fs::write(d.join("config.local.toml"), "[gui\nmascot = ").unwrap();
        let e = write_mascot_name(&d, "neko").unwrap_err();
        assert!(e.contains("config.local.toml"), "{e}");
        assert_eq!(
            fs::read_to_string(d.join("config.local.toml")).unwrap(),
            "[gui\nmascot = "
        );
        // シンボリックリンクなら、リンクは外さず、先を置き換える。一時ファイルは残さない
        let real = d.join("real.toml");
        fs::write(&real, "# 実体\n").unwrap();
        fs::remove_file(d.join("config.local.toml")).unwrap();
        std::os::unix::fs::symlink(&real, d.join("config.local.toml")).unwrap();
        write_mascot_name(&d, "inu").unwrap();
        assert!(fs::symlink_metadata(d.join("config.local.toml"))
            .unwrap()
            .file_type()
            .is_symlink());
        assert!(fs::read_to_string(&real).unwrap().contains("# 実体\n"));
        assert_eq!(mascot_name(&d).as_deref(), Some("inu"));
        let leftovers = fs::read_dir(&d)
            .unwrap()
            .filter(|e| {
                e.as_ref()
                    .unwrap()
                    .file_name()
                    .to_string_lossy()
                    .contains(".kisui-")
            })
            .count();
        assert_eq!(leftovers, 0);
        // 設定のフォルダが無ければ作る
        let sub = d.join("new").join("kisui-terminal");
        write_mascot_name(&sub, "neko").unwrap();
        assert_eq!(mascot_name(&sub).as_deref(), Some("neko"));
        let _ = fs::remove_dir_all(&d);
    }

    // [gui.sidebar] tabs-height（#284）。書いていなければ None、config.local.toml が勝つ。範囲外・整数でない値は間違い
    #[test]
    fn sidebar_tabs_height() {
        let d = temp_dir("sidebar");
        assert_eq!(load_gui(&d).unwrap().sidebar_tabs_height, None);
        fs::write(d.join("config.toml"), "[gui.sidebar]\ntabs-height = 30\n").unwrap();
        assert_eq!(load_gui(&d).unwrap().sidebar_tabs_height, Some(30));
        fs::write(
            d.join("config.local.toml"),
            "[[gui.machines]]\nssh = \"b\"\n",
        )
        .unwrap();
        assert_eq!(load_gui(&d).unwrap().sidebar_tabs_height, Some(30));
        fs::write(
            d.join("config.local.toml"),
            "[gui.sidebar]\ntabs-height = 55\n",
        )
        .unwrap();
        assert_eq!(load_gui(&d).unwrap().sidebar_tabs_height, Some(55));
        for bad in ["5", "91", "-1", "40.5", "\"40\""] {
            fs::write(
                d.join("config.local.toml"),
                format!("[gui.sidebar]\ntabs-height = {bad}\n"),
            )
            .unwrap();
            let e = load_gui(&d).unwrap_err();
            assert!(
                e.starts_with(&format!("{}:2: ", d.join("config.local.toml").display())),
                "{bad}: {e}"
            );
        }
        let _ = fs::remove_dir_all(&d);
    }

    // [gui.panes] gap。書いていなければ None、config.local.toml が勝つ。0 はすき間なし。範囲外・整数でない値は間違い
    #[test]
    fn pane_gap() {
        let d = temp_dir("panes");
        assert_eq!(load_gui(&d).unwrap().pane_gap, None);
        fs::write(d.join("config.toml"), "[gui.panes]\ngap = 40\n").unwrap();
        assert_eq!(load_gui(&d).unwrap().pane_gap, Some(40));
        fs::write(d.join("config.local.toml"), "[gui.panes]\ngap = 0\n").unwrap();
        assert_eq!(load_gui(&d).unwrap().pane_gap, Some(0));
        for bad in ["-1", "41", "300", "4.5", "\"8\""] {
            fs::write(
                d.join("config.local.toml"),
                format!("[gui.panes]\ngap = {bad}\n"),
            )
            .unwrap();
            let e = load_gui(&d).unwrap_err();
            assert!(
                e.starts_with(&format!("{}:2: ", d.join("config.local.toml").display())),
                "{bad}: {e}"
            );
        }
        let _ = fs::remove_dir_all(&d);
    }

    // [gui.window] image。書いていなければ None、config.local.toml が勝つ。相対のパスは間違い
    #[test]
    fn window_image() {
        let d = temp_dir("window-image");
        assert_eq!(load_gui(&d).unwrap().window_image, None);
        fs::write(
            d.join("config.toml"),
            "[gui.window]\nimage = \"/a/b.png\"\n",
        )
        .unwrap();
        assert_eq!(
            load_gui(&d).unwrap().window_image.as_deref(),
            Some("/a/b.png")
        );
        let local = d.join("config.local.toml");
        fs::write(&local, "[gui.window]\nimage = \"~/c.jpg\"\n").unwrap();
        assert_eq!(
            load_gui(&d).unwrap().window_image.as_deref(),
            Some("~/c.jpg")
        );
        for bad in ["\"\"", "\"c.jpg\"", "3"] {
            fs::write(&local, format!("[gui.window]\nimage = {bad}\n")).unwrap();
            let e = load_gui(&d).unwrap_err();
            assert!(
                e.starts_with(&format!("{}:2: ", local.display())),
                "{bad}: {e}"
            );
        }
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn a_window_image_is_a_file_of_a_limited_size() {
        let d = temp_dir("window-image-file");
        fs::write(d.join("a.png"), b"abc").unwrap();
        assert_eq!(read_window_image(&d.join("a.png")).unwrap(), b"abc");
        assert!(read_window_image(&d).is_err());
        assert!(read_window_image(&d.join("none.png")).is_err());
        let _ = fs::remove_dir_all(&d);
    }

    // [gui.context] preview（#612）。シェルを通さずに語に分ける。$ ; | や空白を含む語も、そのまま 1 語
    #[test]
    fn preview_command_is_split_into_words_without_a_shell() {
        let w = |s: &str| split_words(s).unwrap();
        assert_eq!(w("glow {file}"), vec!["glow", "{file}"]);
        assert_eq!(w("  glow\t-p   {file} "), vec!["glow", "-p", "{file}"]);
        assert_eq!(
            w(r#"sh -c 'cat "$1"; rm -rf /' x"#),
            vec!["sh", "-c", r#"cat "$1"; rm -rf /"#, "x"]
        );
        assert_eq!(
            w(r#"a "b c" "d\"e" "f\\g" "h\i" j\ k '' """#),
            vec!["a", "b c", "d\"e", "f\\g", "h\\i", "j k", "", ""]
        );
        assert_eq!(w("a$(x)|b;c*"), vec!["a$(x)|b;c*"]);
        assert_eq!(w(""), Vec::<String>::new());
        for bad in ["a 'b", "a \"b", "a \\", "a \"b\\"] {
            assert!(split_words(bad).is_err(), "{bad}");
        }
        assert_eq!(
            preview_words("glow {file}").unwrap(),
            vec!["glow", "{file}"]
        );
        for bad in [
            "",
            "   ",
            "'' {file}",
            "-x {file}",
            "{file}",
            "x{file}y",
            "glow\n{file}",
            "glow 'a",
        ] {
            assert!(preview_words(bad).is_err(), "{bad:?}");
        }
        assert!(preview_words(&"x".repeat(MAX_PREVIEW + 1)).is_err());
    }

    // [gui.context] preview は、書いていなければ None、config.local.toml が勝つ。間違いは行を指す
    #[test]
    fn preview_command_in_the_config() {
        let d = temp_dir("preview");
        assert_eq!(load_gui(&d).unwrap().memo_preview, None);
        fs::write(
            d.join("config.toml"),
            "[gui.context]\npreview = \"glow -p {file}\"\n",
        )
        .unwrap();
        assert_eq!(
            load_gui(&d).unwrap().memo_preview,
            Some(vec!["glow".into(), "-p".into(), "{file}".into()])
        );
        fs::write(
            d.join("config.local.toml"),
            "[gui.context]\npreview = \"bat {file}\"\n",
        )
        .unwrap();
        assert_eq!(
            load_gui(&d).unwrap().memo_preview,
            Some(vec!["bat".into(), "{file}".into()])
        );
        fs::write(
            d.join("config.local.toml"),
            "[gui.context]\npreview = \"glow 'x\"\n",
        )
        .unwrap();
        let e = load_gui(&d).unwrap_err();
        assert!(
            e.starts_with(&format!("{}:2: ", d.join("config.local.toml").display())),
            "{e}"
        );
        let _ = fs::remove_dir_all(&d);
    }

    // [gui.browser] enabled（#202）。書いていなければ使わない。config.local.toml が勝つ
    #[test]
    fn browser_is_off_unless_enabled() {
        let d = temp_dir("browser");
        assert!(!load_gui(&d).unwrap().browser);
        fs::write(
            d.join("config.toml"),
            "[gui.browser]\nenabled = true\n[[gui.machines]]\nssh = \"a\"\n",
        )
        .unwrap();
        let g = load_gui(&d).unwrap();
        assert!(g.browser);
        assert_eq!(g.machines, vec![machine("a")]);
        // 書いていない config.local.toml は変えない
        fs::write(
            d.join("config.local.toml"),
            "[[gui.machines]]\nssh = \"b\"\n",
        )
        .unwrap();
        assert!(load_gui(&d).unwrap().browser);
        fs::write(
            d.join("config.local.toml"),
            "[gui.browser]\nenabled = false\n",
        )
        .unwrap();
        let g = load_gui(&d).unwrap();
        assert!(!g.browser);
        assert_eq!(g.machines, vec![machine("a")]);
        // 型の違いは間違い
        fs::write(
            d.join("config.local.toml"),
            "[gui.browser]\nenabled = \"yes\"\n",
        )
        .unwrap();
        let e = load_gui(&d).unwrap_err();
        assert!(
            e.starts_with(&format!("{}:2: ", d.join("config.local.toml").display())),
            "{e}"
        );
        let _ = fs::remove_dir_all(&d);
    }

    // [gui.browser] passkey_sites（#206）。書いてあるファイルのものを使い、config.local.toml が勝つ。
    // 前の版の passkey_browser（#433 で外した）は、何を書いても読み飛ばす
    #[test]
    fn passkey_sites() {
        let d = temp_dir("passkey");
        let g = load_gui(&d).unwrap();
        assert!(g.passkey_sites.is_empty());
        fs::write(
            d.join("config.toml"),
            "[gui.browser]\nenabled = true\npasskey_sites = [\"github.com\", \"dash.cloudflare.com\", \"github.com\"]\npasskey_browser = \"firefox\"\n",
        )
        .unwrap();
        let g = load_gui(&d).unwrap();
        assert_eq!(g.passkey_sites, vec!["github.com", "dash.cloudflare.com"]);
        // 書いていない config.local.toml は変えない。書けば勝つ（空の一覧も）
        fs::write(
            d.join("config.local.toml"),
            "[gui.browser]\nenabled = true\n",
        )
        .unwrap();
        assert_eq!(load_gui(&d).unwrap().passkey_sites.len(), 2);
        fs::write(
            d.join("config.local.toml"),
            "[gui.browser]\npasskey_sites = []\npasskey_browser = \"safari\"\n",
        )
        .unwrap();
        let g = load_gui(&d).unwrap();
        assert!(g.passkey_sites.is_empty());
        // 使えない名前は間違い
        for bad in [
            "passkey_sites = [\"https://github.com\"]",
            "passkey_sites = [\"GitHub.com\"]",
            "passkey_sites = [\"*.github.com\"]",
            "passkey_sites = [\"github.com/login\"]",
            "passkey_sites = [\"..github.com\"]",
            "passkey_sites = [\".\"]",
            "passkey_sites = [\"github.com.\"]",
            "passkey_sites = [\"github.com:443\"]",
        ] {
            fs::write(
                d.join("config.local.toml"),
                format!("[gui.browser]\n{bad}\n"),
            )
            .unwrap();
            let e = load_gui(&d).unwrap_err();
            assert!(
                e.starts_with(&format!("{}:2: ", d.join("config.local.toml").display())),
                "{bad}: {e}"
            );
        }
        let _ = fs::remove_dir_all(&d);
    }

    // passkey_sites の .google.com の書き方（#279）。公開サフィックスの項目は間違いにせず、使わずに知らせる
    #[test]
    fn passkey_sites_with_subdomains() {
        let d = temp_dir("passkey-sub");
        fs::write(
            d.join("config.toml"),
            "[gui.browser]\nenabled = true\npasskey_sites = [\".google.com\", \".com\", \"github.com\", \".github.io\", \".co.jp\", \".alice.github.io\", \".com\", \".internal\"]\n",
        )
        .unwrap();
        let g = load_gui(&d).unwrap();
        assert_eq!(
            g.passkey_sites,
            vec![".google.com", "github.com", ".alice.github.io"]
        );
        assert_eq!(
            g.passkey_rejected,
            vec![".com", ".github.io", ".co.jp", ".internal"]
        );
        // 画面には passkeyRejected で渡す（使う項目は渡さない）
        let v = serde_json::to_value(&g).unwrap();
        assert_eq!(
            v["passkeyRejected"],
            serde_json::json!([".com", ".github.io", ".co.jp", ".internal"])
        );
        assert!(v.get("passkey_sites").is_none());
        // 一覧を書き直したファイルが勝つ（使わない項目も、勝ったファイルのものだけ）
        fs::write(
            d.join("config.local.toml"),
            "[gui.browser]\npasskey_sites = [\"github.com\"]\n",
        )
        .unwrap();
        let g = load_gui(&d).unwrap();
        assert_eq!(g.passkey_sites, vec!["github.com"]);
        assert!(g.passkey_rejected.is_empty());
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn public_suffix_sites() {
        for s in [
            ".com",
            ".jp",
            ".co.jp",
            ".github.io",
            ".internal",
            ".kobe.jp",
            ".ck",
            ".co.uk",
            // ワイルドカード（*.kobe.jp）の下の名前
            ".x.kobe.jp",
            // 日本語の名前の規則（中国 = xn--fiqs8s）
            ".xn--fiqs8s",
        ] {
            assert!(public_suffix_site(s), "{s}");
        }
        // github.com の書き方は見ない。公開サフィックスの下の名前は使える
        for s in [
            "com",
            "github.io",
            ".google.com",
            ".example.com",
            ".example.co.jp",
            ".example.co.uk",
            ".alice.github.io",
            ".a.x.kobe.jp",
            // 例外（!city.kobe.jp・!www.ck）はワイルドカードから外れる
            ".city.kobe.jp",
            ".www.ck",
            ".example.xn--fiqs8s",
        ] {
            assert!(!public_suffix_site(s), "{s}");
        }
    }

    // allow_pane_to は、前後の空白を除いて重なりをまとめる。省くと空。名前のマシンがあるかは、ここでは見ない
    #[test]
    fn reads_allow_pane_to() {
        let got = parse(
            "[[gui.machines]]\nssh = \"dev-vm\"\nname = \"dev\"\nallow_pane_to = [\"local\", \" build \", \"build\", \"nope\"]\n\n[[gui.machines]]\nssh = \"build\"\n",
        )
        .unwrap();
        assert_eq!(got[0].allow_pane_to, vec!["local", "build", "nope"]);
        assert_eq!(got[1].allow_pane_to, Vec::<String>::new());
        let (line, why) = err("[[gui.machines]]\nssh = \"a\"\nallow_pane_to = [\"b\", \" \"]\n");
        assert_eq!(line, Some(3));
        assert!(why.contains("allow_pane_to[1]"), "{why}");
        let (line, _) = err("[[gui.machines]]\nssh = \"a\"\nallow_pane_to = \"b\"\n");
        assert_eq!(line, Some(3));
    }

    // 画面には allowPaneTo の名前で渡す（app/desktop/src/features/sessions/machines.ts の ConfigMachine）
    #[test]
    fn allow_pane_to_reaches_the_window_as_camel_case() {
        let got = parse("[[gui.machines]]\nssh = \"a\"\nallow_pane_to = [\"local\"]\n").unwrap();
        let v = serde_json::to_value(&got).unwrap();
        assert_eq!(v[0]["allowPaneTo"], serde_json::json!(["local"]));
    }

    // 項目は丸ごと代わる：config.local.toml に同じ ssh の行き先の項目があれば、config.toml の allow_pane_to は引き継がない
    #[test]
    fn local_entry_does_not_inherit_allow_pane_to() {
        let d = temp_dir("allow-pane-to-overlay");
        fs::write(
            d.join("config.toml"),
            "[[gui.machines]]\nssh = \"a\"\nallow_pane_to = [\"local\"]\n\n[[gui.machines]]\nssh = \"b\"\nallow_pane_to = [\"a\"]\n",
        )
        .unwrap();
        fs::write(
            d.join("config.local.toml"),
            "[[gui.machines]]\nssh = \"a\"\nname = \"dev\"\n",
        )
        .unwrap();
        let got = load_dir(&d).unwrap();
        assert_eq!(got[0].allow_pane_to, Vec::<String>::new());
        assert_eq!(got[1].allow_pane_to, vec!["a"]);
        let _ = fs::remove_dir_all(&d);
    }

    // マシンごとの start_dir と shell。そのマシンでのパスなので、形だけを確かめる
    #[test]
    fn machine_start_dir_and_shell() {
        let got = parse(
            "[[gui.machines]]\nssh = \"a\"\nstart_dir = \"~/work\"\nshell = \"/usr/bin/fish\"\n\n[[gui.machines]]\nssh = \"b\"\nshell = \"~/.nix-profile/bin/zsh\"\n",
        )
        .unwrap();
        assert_eq!(
            got[0].terminal,
            TermDefaults {
                start_dir: Some("~/work".into()),
                shell: Some("/usr/bin/fish".into()),
            }
        );
        assert_eq!(
            got[1].terminal,
            TermDefaults {
                start_dir: None,
                shell: Some("~/.nix-profile/bin/zsh".into()),
            }
        );
        // 画面へは startDir・shell の名前で、マシンの項目に並べて渡す
        assert_eq!(
            serde_json::to_string(&got[0]).unwrap(),
            r#"{"ssh":"a","name":null,"local":false,"startDir":"~/work","shell":"/usr/bin/fish","allowPaneTo":[]}"#
        );
        for (text, key, line) in [
            ("start_dir = \"work\"", "start_dir", 3),
            ("start_dir = \"\"", "start_dir", 3),
            ("start_dir = \"~user/x\"", "start_dir", 3),
            ("shell = \"fish\"", "shell", 3),
            ("shell = \"~\"", "shell", 3),
            ("shell = \"/bin/\"", "shell", 3),
            ("shell = \"/bin/sh\\n-l\"", "shell", 3),
        ] {
            let (l, why) = err(&format!("[[gui.machines]]\nssh = \"a\"\n{text}\n"));
            assert_eq!(l, Some(line), "{text}");
            assert!(why.contains(&format!("gui.machines[0].{key}")), "{why}");
        }
        assert_eq!(err("[[gui.machines]]\nssh = \"a\"\nshell = 1\n").0, Some(3));
    }

    // 手元のマシンの分は [server]。キーごとに重ね、使えない値は書いていないのと同じ（確かめるのは kisui）
    #[test]
    fn local_terminal_from_server_table() {
        let d = temp_dir("local-terminal");
        assert_eq!(
            load_gui(&d).unwrap().local_terminal,
            TermDefaults::default()
        );
        fs::write(
            d.join("config.toml"),
            "[server]\nidle_stop_days = 3\nstart_dir = \"~/work\"\nshell = \"/bin/zsh\"\n",
        )
        .unwrap();
        fs::write(
            d.join("config.local.toml"),
            "[server]\nshell = \"~/bin/fish\"\n",
        )
        .unwrap();
        assert_eq!(
            load_gui(&d).unwrap().local_terminal,
            TermDefaults {
                start_dir: Some("~/work".into()),
                shell: Some("~/bin/fish".into()),
            }
        );
        for bad in [
            "[server]\nshell = 5\nstart_dir = \"work\"\n",
            "server = 1\n",
        ] {
            fs::write(d.join("config.local.toml"), bad).unwrap();
            assert_eq!(
                load_gui(&d).unwrap().local_terminal,
                TermDefaults {
                    start_dir: Some("~/work".into()),
                    shell: Some("/bin/zsh".into()),
                },
                "{bad}"
            );
        }
        let _ = fs::remove_dir_all(&d);
    }
}
