//! リーダーの案内を運んでくるキャラクター（実験的）。形式の説明は `docs/mascot.md`。
//!
//! 置き場は、設定のフォルダ（config.rs と同じ決まり）の下の `mascot/<キャラクターの名前>/`。
//! 使うキャラクターは設定ファイルの `[gui] mascot = "<名前>"`（`config.toml` に `config.local.toml` を重ねたもの）。
//! そのディレクトリの `mascot.toml` に、場面（顔を出す・運ぶ・一息つく・休憩・さようなら・押していく）ごとのコマの画像と時間を書く。
//! スキーマが決めるのは見た目だけ。いつどの場面になるかは画面（mascot_carrier.tsx）が決める。
//!
//! 画像のパスは、キャラクターのディレクトリの中だけ。`..`・絶対パス・途中か最後がシンボリックリンクのものは読まない
//! （`mascot/` やキャラクターのディレクトリ自身がリンクなのは、設定のフォルダの決まりと同じく辿る）。
//! 画像は PNG の見た目（先頭の 8 バイト）と大きさ（1 枚 4 MiB まで）を確かめる。
//!
//! 画像は `data:` の URL にせず、独自のスキーム `mascot:`（`mascot://localhost/<世代>-<番号>`）で画面に渡す。
//! 画面が渡すのは番号だけで、パスやファイル名は受け取らない（読めるのは、`mascot_load` が確かめて番号を付けたファイルだけ）。

use std::borrow::Cow;
use std::fs;
use std::io::Read;
use std::path::{Component, Path, PathBuf};
use std::sync::Mutex;

use serde::{Deserialize, Serialize};

/// 1 枚の大きさの上限（これを超える画像は読めないものとして扱う）。
const MAX_BYTES: u64 = 4 * 1024 * 1024;
/// 1 つのキャラクターで使える画像の数（同じファイルは 1 つと数える）の上限。超えた分の画像を使う場面は無いものとして扱う。
const MAX_FILES: usize = 256;
/// `mascot.toml` の大きさの上限。
const MAX_TOML_BYTES: u64 = 256 * 1024;
const PNG_MAGIC: &[u8] = b"\x89PNG\r\n\x1a\n";
/// キャラクターのディレクトリの中の、形式を書くファイル。
pub const TOML_NAME: &str = "mascot.toml";
/// 画像を渡すスキーム。
pub const SCHEME: &str = "mascot";

/// 1 コマの時間（ミリ秒）の既定。
pub const DEFAULT_FRAME_MS: u32 = 200;
/// 動く場面（運ぶ・押していく）の速さ（px/秒）の既定。キャラクターの高さ 72px の 1.25 倍（人がゆっくり歩く速さ）。
pub const DEFAULT_SPEED: f64 = 90.0;
/// 一息つく場面になってから休憩に入るまでの待ち時間（ミリ秒）の既定。
pub const DEFAULT_REST_AFTER_MS: u64 = 3000;

// ---- mascot.toml の形（書いたまま）----

#[derive(Deserialize, Default)]
#[serde(rename_all = "kebab-case")]
struct RawFile {
    peek: Option<RawScene>,
    carry: Option<RawScene>,
    sigh: Option<RawScene>,
    rest: Option<RawGroup>,
    bye: Option<RawGroup>,
    push: Option<RawScene>,
}

#[derive(Deserialize, Clone)]
#[serde(rename_all = "kebab-case")]
struct RawScene {
    frames: Vec<String>,
    frame_ms: Option<u32>,
    #[serde(rename = "loop")]
    loop_: Option<bool>,
    speed: Option<f64>,
}

/// 休憩とさようなら。具体（`[[rest.variants]]`・`[[bye.variants]]`）をいくつでも並べる。
#[derive(Deserialize, Default)]
#[serde(rename_all = "kebab-case")]
struct RawGroup {
    start_after_ms: Option<u64>,
    #[serde(default)]
    variants: Vec<RawScene>,
}

// ---- 確かめた後の形 ----

/// 場面 1 つ。`P` は画像を指すもの（読むときはキャラクターのディレクトリからの相対パス、画面に渡すときは URL の番号）。
#[derive(Debug, Clone, PartialEq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Scene<P> {
    /// コマの画像。1 枚なら静止画
    pub frames: Vec<P>,
    /// 1 コマの時間（ミリ秒）
    pub frame_ms: u32,
    /// 最後のコマのあと最初に戻るか（false は最後のコマで止まる）
    #[serde(rename = "loop")]
    pub loop_: bool,
    /// 動く速さ（px/秒）。動く場面（運ぶ・押していく）だけが使う
    pub speed: f64,
}

/// キャラクター 1 つ分。無い場面は None か空の並び。
#[derive(Debug, Clone, PartialEq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Character<P> {
    /// 顔を出す。リーダーを開いたとき、右の端から出てきて、案内を引っ張り出し始めるまで
    pub peek: Option<Scene<P>>,
    /// 運ぶ（必須）。案内の左に立って、右の画面の外から引っ張り出す
    pub carry: Scene<P>,
    /// 一息つく
    pub sigh: Option<Scene<P>>,
    /// 休憩の具体（形式だけ。動きは後で作る）
    pub rest: Vec<Scene<P>>,
    /// 一息つく場面になってから休憩に入るまで（ミリ秒）
    pub rest_after_ms: u64,
    /// さようならの具体（画面が 1 つをランダムに選ぶ）
    pub bye: Vec<Scene<P>>,
    /// 押していく。リーダーを Esc で閉じたとき、案内を左から押して、右の画面の外まで持っていく
    pub push: Option<Scene<P>>,
}

impl<P> Character<P> {
    /// 全部の場面の画像を `f` で置き換える。
    fn map<Q>(self, mut f: impl FnMut(P) -> Q) -> Character<Q> {
        let mut scene = |s: Scene<P>| Scene {
            frames: s.frames.into_iter().map(&mut f).collect(),
            frame_ms: s.frame_ms,
            loop_: s.loop_,
            speed: s.speed,
        };
        Character {
            peek: self.peek.map(&mut scene),
            carry: scene(self.carry),
            sigh: self.sigh.map(&mut scene),
            rest: self.rest.into_iter().map(&mut scene).collect(),
            rest_after_ms: self.rest_after_ms,
            bye: self.bye.into_iter().map(&mut scene).collect(),
            push: self.push.map(&mut scene),
        }
    }
}

/// キャラクターの置き場（`<設定のフォルダ>/mascot/`）。
pub fn mascot_root(
    config_home: Option<&Path>,
    home: Option<&Path>,
    nightly: bool,
) -> Option<PathBuf> {
    crate::config::config_dir(config_home, home, nightly).map(|d| d.join("mascot"))
}

/// 設定ファイルに書くキャラクターの名前として使えるか（1 つのディレクトリの名前だけ）。
pub fn valid_name(name: &str) -> bool {
    !name.is_empty()
        && name != "."
        && name != ".."
        && name.len() <= 255
        && !name.contains(['/', '\\', '\0'])
}

/// `mascot.toml` に書いた画像のパスを、キャラクターのディレクトリからの相対パスとして確かめる。
/// 普通の名前だけからなるもの（`..`・`.`・絶対パスを含まない）だけを通す。
fn relative_path(p: &str) -> Option<PathBuf> {
    if p.is_empty() || p.contains(['\0', '\\']) {
        return None;
    }
    let mut out = PathBuf::new();
    for (i, part) in p.split('/').enumerate() {
        // 絶対パス（先頭の空）・`a//b`・`.`・`..` は通さない
        if part.is_empty() || part == "." || part == ".." {
            return None;
        }
        let c = Path::new(part).components().next();
        if i == 0 && !matches!(c, Some(Component::Normal(_))) {
            return None;
        }
        out.push(part);
    }
    Some(out)
}

/// `dir` の中の `rel` を開く。途中のディレクトリがシンボリックリンクなら開かない。最後の名前がリンクなら開かない（`O_NOFOLLOW`）。
/// FIFO などで開くところで止まらないよう `O_NONBLOCK` で開き、確かめるのは開いたハンドルの `metadata()` にする
/// （確かめてから開くまでの間に差し替えられても、確かめたものを読む）。`max` を超える・普通のファイルでなければ None。
fn open_inside(dir: &Path, rel: &Path, max: u64) -> Option<fs::File> {
    let mut at = dir.to_path_buf();
    let mut parts = rel.components().peekable();
    while let Some(c) = parts.next() {
        at.push(c);
        if parts.peek().is_some() {
            let m = fs::symlink_metadata(&at).ok()?;
            if !m.file_type().is_dir() {
                return None;
            }
        }
    }
    let mut opts = fs::OpenOptions::new();
    opts.read(true);
    #[cfg(unix)]
    {
        use std::os::unix::fs::OpenOptionsExt;
        opts.custom_flags(libc::O_NOFOLLOW | libc::O_NONBLOCK);
    }
    let file = opts.open(&at).ok()?;
    let meta = file.metadata().ok()?;
    if !meta.is_file() || meta.len() > max {
        return None;
    }
    Some(file)
}

/// 画像が使えるか（開けて、PNG の先頭で、大きさが上限まで）だけを確かめる。中身の全部は読まない（Window を開くときに重くしない）。
fn check_png(dir: &Path, rel: &Path) -> bool {
    let Some(file) = open_inside(dir, rel, MAX_BYTES) else {
        return false;
    };
    let mut head = Vec::with_capacity(PNG_MAGIC.len());
    file.take(PNG_MAGIC.len() as u64)
        .read_to_end(&mut head)
        .is_ok()
        && head == PNG_MAGIC
}

/// 画像を全部読む（画面に渡すとき）。読めない・PNG でなければ None。
fn read_png(dir: &Path, rel: &Path) -> Option<Vec<u8>> {
    let file = open_inside(dir, rel, MAX_BYTES)?;
    let mut buf = Vec::new();
    file.take(MAX_BYTES + 1).read_to_end(&mut buf).ok()?;
    (buf.len() as u64 <= MAX_BYTES && buf.starts_with(PNG_MAGIC)).then_some(buf)
}

/// 場面 1 つを確かめる。コマが無い・パスがディレクトリの外を指す・画像が 1 枚でも読めない・値が使えないなら None（場面が無いのと同じ）。
/// `files` は、ここまでに使うと決めた画像（数の上限を数える）。
fn scene(dir: &Path, raw: RawScene, files: &mut Vec<PathBuf>) -> Option<Scene<PathBuf>> {
    if raw.frames.is_empty() {
        return None;
    }
    let frame_ms = raw.frame_ms.unwrap_or(DEFAULT_FRAME_MS);
    let speed = raw.speed.unwrap_or(DEFAULT_SPEED);
    if frame_ms == 0 || !(speed.is_finite() && speed > 0.0) {
        return None;
    }
    let frames: Vec<PathBuf> = raw
        .frames
        .iter()
        .map(|p| relative_path(p).filter(|r| check_png(dir, r)))
        .collect::<Option<_>>()?;
    let mut added: Vec<&PathBuf> = Vec::new();
    for f in &frames {
        if !files.contains(f) && !added.contains(&f) {
            added.push(f);
        }
    }
    if files.len() + added.len() > MAX_FILES {
        return None;
    }
    files.extend(added.into_iter().cloned());
    Some(Scene {
        frames,
        frame_ms,
        loop_: raw.loop_.unwrap_or(true),
        speed,
    })
}

/// キャラクターのディレクトリ `dir` を読む。`mascot.toml` が無い・読めない・運ぶ場面が無いときは Err（理由）。
pub fn load_character(dir: &Path) -> Result<Character<PathBuf>, String> {
    let toml_path = dir.join(TOML_NAME);
    let mut text = String::new();
    open_inside(dir, Path::new(TOML_NAME), MAX_TOML_BYTES)
        .ok_or_else(|| format!("{}: 読めません", toml_path.display()))?
        .read_to_string(&mut text)
        .map_err(|e| format!("{}: 読めません（{e}）", toml_path.display()))?;
    let raw: RawFile =
        toml::from_str(&text).map_err(|e| format!("{}: {}", toml_path.display(), e.message()))?;
    let mut files = Vec::new();
    let carry = raw
        .carry
        .and_then(|s| scene(dir, s, &mut files))
        .ok_or_else(|| {
            format!(
                "{}: 運ぶ場面（[carry]）が無いか、読めない画像があります",
                toml_path.display()
            )
        })?;
    let sigh = raw.sigh.and_then(|s| scene(dir, s, &mut files));
    let push = raw.push.and_then(|s| scene(dir, s, &mut files));
    let peek = raw.peek.and_then(|s| scene(dir, s, &mut files));
    let rest = raw.rest.unwrap_or_default();
    let rest_after_ms = rest.start_after_ms.unwrap_or(DEFAULT_REST_AFTER_MS);
    let rest = rest
        .variants
        .into_iter()
        .filter_map(|s| scene(dir, s, &mut files))
        .collect();
    let bye = raw
        .bye
        .unwrap_or_default()
        .variants
        .into_iter()
        .filter_map(|s| scene(dir, s, &mut files))
        .collect();
    Ok(Character {
        peek,
        carry,
        sigh,
        rest,
        rest_after_ms,
        bye,
        push,
    })
}

/// 確かめた画像の組 1 つ（キャラクター 1 つ分）。
#[derive(Default)]
struct Slot {
    /// 0 は空
    generation: u64,
    dir: PathBuf,
    files: Vec<PathBuf>,
}

/// `mascot_load` と `mascot_reload` が確かめた画像。スキーム `mascot:` はここにあるものだけを返す。
/// 読み直したもの（`pending`）は、画面が画像をデコードし終えて `mascot_commit` を呼ぶまで、使っているもの（`current`）を置き換えない
/// （デコードできずに前のキャラクターを使い続けるとき、前の画像の URL が 404 にならないように）。
struct Registry {
    /// 読むたびに増やす（前の番号の URL を使い回さない）
    last: u64,
    current: Slot,
    pending: Slot,
}

static REGISTRY: Mutex<Registry> = Mutex::new(Registry {
    last: 0,
    current: Slot {
        generation: 0,
        dir: PathBuf::new(),
        files: Vec::new(),
    },
    pending: Slot {
        generation: 0,
        dir: PathBuf::new(),
        files: Vec::new(),
    },
});

/// 読んだキャラクターの画像に番号を付けて覚え、画面に渡す形（画像は `<世代>-<番号>`）にする。同じファイルは同じ番号。
/// `commit` が false なら、`pending` に覚える（使っているものは置き換えない）。
fn register_as(dir: PathBuf, c: Character<PathBuf>, commit: bool) -> Character<String> {
    let mut reg = REGISTRY.lock().unwrap_or_else(|e| e.into_inner());
    reg.last += 1;
    let generation = reg.last;
    let mut slot = Slot {
        generation,
        dir,
        files: Vec::new(),
    };
    let out = c.map(|p| {
        let i = match slot.files.iter().position(|f| *f == p) {
            Some(i) => i,
            None => {
                slot.files.push(p);
                slot.files.len() - 1
            }
        };
        format!("{generation}-{i}")
    });
    if commit {
        reg.current = slot;
        reg.pending = Slot::default();
    } else {
        reg.pending = slot;
    }
    out
}

/// すぐ使うものとして覚える（Window を開いたときの読み込み）。
fn register(dir: PathBuf, c: Character<PathBuf>) -> Character<String> {
    register_as(dir, c, true)
}

/// 読み直したものを、使うものにする。`generation` が `pending` のものでなければ何もしない。
fn commit(generation: u64) {
    let mut reg = REGISTRY.lock().unwrap_or_else(|e| e.into_inner());
    if generation != 0 && reg.pending.generation == generation {
        reg.current = std::mem::take(&mut reg.pending);
    }
}

/// 画面がデコードし終えた、読み直したキャラクターの世代（`mascot_reload` が返した画像の番号の `<世代>`）を、使うものにする。
#[tauri::command]
pub fn mascot_commit(webview: tauri::Webview, generation: u64) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    commit(generation);
    Ok(())
}

/// URL のパス（`/<世代>-<番号>`）の画像のバイト列。使っている世代か、読み直した世代の番号でなければ None。
fn lookup(path: &str) -> Option<Vec<u8>> {
    let (g, i) = path.strip_prefix('/').unwrap_or(path).split_once('-')?;
    let (g, i): (u64, usize) = (g.parse().ok()?, i.parse().ok()?);
    let (dir, rel) = {
        let reg = REGISTRY.lock().unwrap_or_else(|e| e.into_inner());
        let slot = [&reg.current, &reg.pending]
            .into_iter()
            .find(|s| s.generation != 0 && s.generation == g)?;
        (slot.dir.clone(), slot.files.get(i)?.clone())
    };
    read_png(&dir, &rel)
}

/// スキーム `mascot:` の応答。メイン Window の画面にだけ返す。
pub fn respond(webview: &str, path: &str) -> tauri::http::Response<Cow<'static, [u8]>> {
    use tauri::http::{header, Response, StatusCode};
    let data = if webview == "main" {
        lookup(path)
    } else {
        None
    };
    match data {
        Some(data) => Response::builder()
            .header(header::CONTENT_TYPE, "image/png")
            .header(header::CACHE_CONTROL, "no-store")
            .body(Cow::Owned(data)),
        None => Response::builder()
            .status(StatusCode::NOT_FOUND)
            .body(Cow::Borrowed(&[][..])),
    }
    .expect("static response")
}

/// 設定のフォルダと、キャラクターの置き場（`mascot/`）。
fn locate() -> Result<(PathBuf, PathBuf), String> {
    let (xdg, home, nightly) = crate::config::env();
    let config = crate::config::config_dir(xdg.as_deref(), home.as_deref(), nightly)
        .ok_or("設定のフォルダが分かりません（HOME が無い）")?;
    let root = mascot_root(xdg.as_deref(), home.as_deref(), nightly)
        .ok_or("設定のフォルダが分かりません（HOME が無い）")?;
    Ok((config, root))
}

/// `name` のキャラクターのディレクトリ（`mascot/<name>/`）。名前が使えなければ Err。
fn character_dir(root: &Path, name: &str) -> Result<PathBuf, String> {
    if valid_name(name) {
        Ok(root.join(name))
    } else {
        Err(format!("名前 {name:?} は使えません"))
    }
}

/// 設定で選んだキャラクターを読んで、画面に渡す形にする。選んでいないときは Ok(None)。
/// 名前が使えない・ディレクトリや `mascot.toml` が使えないときは Err（理由）。`commit` は `register_as` と同じ。
fn load_selected(commit: bool) -> Result<Option<Character<String>>, String> {
    let (config, root) = locate()?;
    let Some(name) = crate::config::mascot_name(&config) else {
        return Ok(None);
    };
    let dir = character_dir(&root, &name)?;
    let c = load_character(&dir)?;
    Ok(Some(register_as(dir, c, commit)))
}

/// 設定で選んだキャラクター。選んでいない・使えないときは None（案内だけが出る。Window を開いたときの 1 回。理由は標準エラーに書く）。
/// ファイルを読むので、メインスレッドの外で動かす。
#[tauri::command(async)]
pub fn mascot_load(webview: tauri::Webview) -> Result<Option<Character<String>>, String> {
    crate::caller::from_main(&webview)?;
    Ok(load_selected(true).unwrap_or_else(|e| {
        eprintln!("kisui-terminal: mascot: {e}");
        None
    }))
}

/// 今選んでいるキャラクターを読み直す（リーダーの `c r`）。`mascot_load` と同じ読み方で、使えないときは理由を返す
/// （画面が Notice に出す。前のキャラクターはそのまま使う）。選んでいなければ Ok(None)。
/// 返した画像は、画面がデコードし終えて `mascot_commit` を呼ぶまで、使っているキャラクターの画像を置き換えない。
#[tauri::command(async)]
pub fn mascot_reload(webview: tauri::Webview) -> Result<Option<Character<String>>, String> {
    crate::caller::from_main(&webview)?;
    load_selected(false)
}

/// 一覧の 1 行（`mascot/` の中のキャラクターのディレクトリ 1 つ）。
#[derive(Debug, Clone, PartialEq, Serialize)]
pub struct Entry {
    /// ディレクトリの名前（設定ファイルに書く名前）
    pub name: String,
    /// 使えないときの理由（`mascot.toml` が無い・読めない・運ぶ場面が無い、など）。使えれば None
    pub error: Option<String>,
}

/// リーダーの `c s` の一覧。
#[derive(Debug, Clone, PartialEq, Serialize)]
pub struct Listing {
    /// キャラクターの置き場（`mascot/`。一覧が空のとき、どこに置くかを伝えるため）
    pub root: String,
    /// 今選んでいるキャラクターの名前（選んでいなければ None）
    pub current: Option<String>,
    /// 名前の順
    pub entries: Vec<Entry>,
}

/// `root` の中のキャラクターのディレクトリを、名前の順に並べる。
/// 並べるのはディレクトリ（シンボリックリンクの先がディレクトリのものも）で、名前が `.` で始まるもの・設定ファイルに書けない名前のものは除く。
/// `mascot.toml` が使えないものも、理由を付けて並べる。`root` が無ければ空。
fn list_characters(root: &Path) -> Vec<Entry> {
    let Ok(rd) = fs::read_dir(root) else {
        return Vec::new();
    };
    let mut entries: Vec<Entry> = rd
        .filter_map(|e| e.ok())
        .filter_map(|e| {
            let name = e.file_name().into_string().ok()?;
            if name.starts_with('.') || !valid_name(&name) {
                return None;
            }
            // 辿った先がディレクトリのものだけ（`mascot/` の中のリンクは、置き場の決まりと同じく辿る）
            fs::metadata(e.path()).ok()?.is_dir().then_some(())?;
            let error = load_character(&e.path()).err();
            Some(Entry { name, error })
        })
        .collect();
    entries.sort_by(|a, b| a.name.cmp(&b.name));
    entries
}

/// 選べるキャラクターの一覧と、今選んでいるもの。ファイルを読むので、メインスレッドの外で動かす。
#[tauri::command(async)]
pub fn mascot_list(webview: tauri::Webview) -> Result<Listing, String> {
    crate::caller::from_main(&webview)?;
    let (config, root) = locate()?;
    Ok(Listing {
        entries: list_characters(&root),
        current: crate::config::mascot_name(&config),
        root: root.display().to_string(),
    })
}

/// キャラクターを選ぶ（リーダーの `c s`）。`name` が使えることを確かめ、`config.local.toml` の `[gui] mascot` に書く。
/// 読み込みは、画面が続けて `mascot_reload` を呼ぶ。
#[tauri::command(async)]
pub fn mascot_select(webview: tauri::Webview, name: String) -> Result<(), String> {
    crate::caller::from_main(&webview)?;
    let (config, root) = locate()?;
    load_character(&character_dir(&root, &name)?)?;
    crate::config::write_mascot_name(&config, &name)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn tmp(tag: &str) -> PathBuf {
        let d = std::env::temp_dir().join(format!("kisui-mascot-{tag}-{}", std::process::id()));
        let _ = fs::remove_dir_all(&d);
        fs::create_dir_all(&d).unwrap();
        d
    }

    fn png(extra: &[u8]) -> Vec<u8> {
        [PNG_MAGIC, extra].concat()
    }

    /// `names` の画像（中身は PNG の先頭と名前）と `mascot.toml` を置いたキャラクターのディレクトリ。
    fn character(tag: &str, names: &[&str], toml: &str) -> PathBuf {
        let d = tmp(tag);
        for n in names {
            let p = d.join(n);
            fs::create_dir_all(p.parent().unwrap()).unwrap();
            fs::write(p, png(n.as_bytes())).unwrap();
        }
        fs::write(d.join(TOML_NAME), toml).unwrap();
        d
    }

    #[test]
    fn root_follows_config_dir_rules() {
        let home = Path::new("/home/u");
        assert_eq!(
            mascot_root(None, Some(home), false).unwrap(),
            Path::new("/home/u/.config/kisui-terminal/mascot")
        );
        assert_eq!(
            mascot_root(Some(Path::new("/x")), Some(home), false).unwrap(),
            Path::new("/x/kisui-terminal/mascot")
        );
    }

    #[test]
    fn names() {
        assert!(valid_name("neko"));
        assert!(valid_name("ねこ 2"));
        for n in ["", ".", "..", "a/b", "/a", "a\\b", "a\0"] {
            assert!(!valid_name(n), "{n:?}");
        }
    }

    // 一覧は名前の順。使えないものも理由を付けて並べ、ファイルと「.」で始まるものは並べない
    #[test]
    fn lists_characters_with_reasons() {
        let root = tmp("list");
        for (n, png_name, toml) in [
            ("neko", "w.png", "[carry]\nframes = [\"w.png\"]\n"),
            ("inu", "w.png", "[carry]\nframes = [\"w.png\"]\n"),
            ("broken", "w.png", "[carry\n"),
        ] {
            let d = root.join(n);
            fs::create_dir_all(&d).unwrap();
            fs::write(d.join(png_name), png(b"")).unwrap();
            fs::write(d.join(TOML_NAME), toml).unwrap();
        }
        fs::create_dir_all(root.join("empty")).unwrap();
        fs::create_dir_all(root.join(".hidden")).unwrap();
        fs::write(root.join("file.txt"), "x").unwrap();
        let list = list_characters(&root);
        let names: Vec<&str> = list.iter().map(|e| e.name.as_str()).collect();
        assert_eq!(names, ["broken", "empty", "inu", "neko"]);
        let ok: Vec<bool> = list.iter().map(|e| e.error.is_none()).collect();
        assert_eq!(ok, [false, false, true, true]);
        assert!(list[0].error.as_ref().unwrap().contains("mascot.toml"));
        // 置き場が無ければ空
        assert!(list_characters(&root.join("none")).is_empty());
        let _ = fs::remove_dir_all(&root);
    }

    #[test]
    fn relative_paths_stay_inside() {
        assert_eq!(relative_path("a.png").unwrap(), Path::new("a.png"));
        assert_eq!(relative_path("f/a.png").unwrap(), Path::new("f/a.png"));
        for p in [
            "",
            "../a.png",
            "f/../../a.png",
            "/etc/passwd",
            "./a.png",
            "a//b.png",
            "a\\..\\b.png",
            ".",
        ] {
            assert!(relative_path(p).is_none(), "{p:?}");
        }
    }

    #[test]
    fn defaults_and_free_names() {
        let d = character(
            "defaults",
            &["w1.png", "w2.png", "w3.png"],
            "[carry]\nframes = [\"w1.png\", \"w2.png\", \"w3.png\"]\n",
        );
        let c = load_character(&d).unwrap();
        assert_eq!(c.carry.frames.len(), 3);
        assert_eq!(c.carry.frame_ms, 200);
        assert_eq!(c.carry.speed, 90.0);
        assert!(c.carry.loop_);
        assert_eq!(c.peek, None);
        assert_eq!(c.sigh, None);
        assert_eq!(c.push, None);
        assert!(c.rest.is_empty() && c.bye.is_empty());
        assert_eq!(c.rest_after_ms, 3000);
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn reads_every_scene() {
        let d = character(
            "all",
            &[
                "w1.png", "w2.png", "s.png", "c1.png", "c2.png", "wave.png", "door.png", "p.png",
                "peek.png",
            ],
            r#"
# コメントを書ける
[peek]
frames = ["peek.png"]
frame-ms = 100

[carry]
frames = ["w1.png", "w2.png"]
frame-ms = 150
speed = 120.5

[sigh]
frames = ["s.png"]
loop = false

[rest]
start-after-ms = 5000
[[rest.variants]]
frames = ["c1.png", "c2.png"]
frame-ms = 400

[[bye.variants]]
frames = ["wave.png", "w1.png"]
[[bye.variants]]
frames = ["door.png"]

[push]
frames = ["p.png"]
speed = 200
unknown = 1
"#,
        );
        let c = load_character(&d).unwrap();
        assert_eq!(c.peek.as_ref().unwrap().frame_ms, 100);
        assert_eq!(c.carry.frame_ms, 150);
        assert_eq!(c.carry.speed, 120.5);
        assert!(!c.sigh.as_ref().unwrap().loop_);
        assert_eq!(c.rest.len(), 1);
        assert_eq!(c.rest[0].frame_ms, 400);
        assert_eq!(c.rest_after_ms, 5000);
        assert_eq!(c.bye.len(), 2);
        assert_eq!(c.push.as_ref().unwrap().speed, 200.0);
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn without_toml_or_carry_there_is_no_character() {
        let d = tmp("no-toml");
        assert!(load_character(&d).is_err());
        let d2 = character("no-carry", &["s.png"], "[sigh]\nframes = [\"s.png\"]\n");
        assert!(load_character(&d2).is_err());
        let d3 = character("bad-toml", &["a.png"], "[carry]\nframes = \n");
        assert!(load_character(&d3).is_err());
        // 運ぶ場面の画像が 1 枚でも読めなければ、キャラクターは出ない
        let d4 = character(
            "carry-missing",
            &["a.png"],
            "[carry]\nframes = [\"a.png\", \"b.png\"]\n",
        );
        assert!(load_character(&d4).is_err());
        assert!(load_character(Path::new("/nonexistent/kisui-mascot")).is_err());
        for d in [d, d2, d3, d4] {
            let _ = fs::remove_dir_all(&d);
        }
    }

    #[test]
    fn a_scene_with_a_bad_image_is_missing() {
        let d = character(
            "bad-scene",
            &["a.png", "s.png"],
            "[carry]\nframes = [\"a.png\"]\n[sigh]\nframes = [\"s.png\", \"gone.png\"]\n\
             [[bye.variants]]\nframes = [\"text.png\"]\n[[bye.variants]]\nframes = [\"s.png\"]\n\
             [push]\nframes = [\"a.png\"]\nspeed = 0\n[peek]\nframes = [\"gone.png\"]\n[[rest.variants]]\nframes = []\n",
        );
        fs::write(d.join("text.png"), b"not a png").unwrap();
        let c = load_character(&d).unwrap();
        assert_eq!(c.sigh, None);
        // 読めない具体だけを外す
        assert_eq!(c.bye.len(), 1);
        assert_eq!(c.bye[0].frames, vec![PathBuf::from("s.png")]);
        assert_eq!(c.push, None);
        assert_eq!(c.peek, None);
        assert!(c.rest.is_empty());
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn paths_outside_the_directory_are_not_read() {
        let outside = tmp("outside");
        fs::write(outside.join("o.png"), png(b"o")).unwrap();
        fs::create_dir_all(outside.join("sub")).unwrap();
        fs::write(outside.join("sub/o.png"), png(b"o")).unwrap();
        let d = character("escape", &["a.png", "f/b.png"], "");
        let mut cases = vec![
            format!("../kisui-mascot-outside-{}/o.png", std::process::id()),
            outside.join("o.png").display().to_string(),
        ];
        #[cfg(unix)]
        {
            std::os::unix::fs::symlink(outside.join("o.png"), d.join("link.png")).unwrap();
            std::os::unix::fs::symlink(outside.join("sub"), d.join("linkdir")).unwrap();
            cases.push("link.png".into());
            cases.push("linkdir/o.png".into());
        }
        for p in &cases {
            fs::write(
                d.join(TOML_NAME),
                format!("[carry]\nframes = [\"a.png\"]\n[sigh]\nframes = [{p:?}]\n"),
            )
            .unwrap();
            assert_eq!(load_character(&d).unwrap().sigh, None, "{p}");
        }
        // 中のサブディレクトリは読む
        fs::write(
            d.join(TOML_NAME),
            "[carry]\nframes = [\"a.png\"]\n[sigh]\nframes = [\"f/b.png\"]\n",
        )
        .unwrap();
        assert!(load_character(&d).unwrap().sigh.is_some());
        // mascot.toml 自身がリンクなら読まない
        #[cfg(unix)]
        {
            fs::write(outside.join("m.toml"), "[carry]\nframes = [\"a.png\"]\n").unwrap();
            fs::remove_file(d.join(TOML_NAME)).unwrap();
            std::os::unix::fs::symlink(outside.join("m.toml"), d.join(TOML_NAME)).unwrap();
            assert!(load_character(&d).is_err());
        }
        let _ = fs::remove_dir_all(&d);
        let _ = fs::remove_dir_all(&outside);
    }

    #[test]
    fn rejects_non_png_oversize_and_special_files() {
        let d = tmp("bad");
        let p = |n: &str| PathBuf::from(n);
        fs::write(d.join("a.png"), b"not a png").unwrap();
        assert!(!check_png(&d, &p("a.png")));
        fs::write(d.join("big.png"), png(&vec![0; MAX_BYTES as usize])).unwrap();
        assert!(!check_png(&d, &p("big.png")));
        fs::write(d.join("real.png"), png(b"x")).unwrap();
        assert!(check_png(&d, &p("real.png")));
        assert_eq!(read_png(&d, &p("real.png")).unwrap(), png(b"x"));
        // FIFO は開くところで止まらず、読まない
        #[cfg(unix)]
        {
            let fifo = std::ffi::CString::new(d.join("fifo.png").to_str().unwrap()).unwrap();
            assert_eq!(unsafe { libc::mkfifo(fifo.as_ptr(), 0o600) }, 0);
            assert!(!check_png(&d, &p("fifo.png")));
        }
        fs::create_dir_all(d.join("dir.png")).unwrap();
        assert!(!check_png(&d, &p("dir.png")));
        assert!(!check_png(&d, &p("missing.png")));
        let _ = fs::remove_dir_all(&d);
    }

    #[test]
    fn too_many_images_drop_the_scene() {
        let names: Vec<String> = (0..=MAX_FILES).map(|i| format!("f{i}.png")).collect();
        let refs: Vec<&str> = names.iter().map(String::as_str).collect();
        let list = |r: &[String]| {
            r.iter()
                .map(|n| format!("{n:?}"))
                .collect::<Vec<_>>()
                .join(", ")
        };
        let d = character(
            "many",
            &refs,
            &format!(
                "[carry]\nframes = [{}]\n[sigh]\nframes = [{}, \"f0.png\"]\n",
                list(&names[..MAX_FILES]),
                list(&names[MAX_FILES..]),
            ),
        );
        let c = load_character(&d).unwrap();
        assert_eq!(c.carry.frames.len(), MAX_FILES);
        assert_eq!(c.sigh, None);
        let _ = fs::remove_dir_all(&d);
    }

    // REGISTRY を使うテストはこれだけ（並べて動くほかのテストと取り合わない）
    #[test]
    fn scheme_serves_only_registered_files_of_this_generation() {
        let d = character(
            "serve",
            &["a.png", "b.png"],
            "[carry]\nframes = [\"a.png\", \"b.png\"]\n[[bye.variants]]\nframes = [\"b.png\", \"a.png\"]\n",
        );
        let s = register(d.clone(), load_character(&d).unwrap());
        // 同じファイルは同じ番号
        assert_eq!(s.bye[0].frames[1], s.carry.frames[0]);
        assert_ne!(s.carry.frames[0], s.carry.frames[1]);
        let url = s.carry.frames[1].clone();
        assert_eq!(lookup(&format!("/{url}")).unwrap(), png(b"b.png"));
        assert_eq!(respond("main", &format!("/{url}")).status(), 200);
        // メイン Window のほかの画面には返さない
        assert_eq!(
            respond("clipboard-history", &format!("/{url}")).status(),
            404
        );
        // 番号の外・パスは返さない
        let g = url.split('-').next().unwrap().to_string();
        for bad in [
            format!("/{g}-9"),
            "/a.png".into(),
            "/../a.png".into(),
            format!("/{g}-"),
        ] {
            assert!(lookup(&bad).is_none(), "{bad}");
        }
        // 読み直すと前の世代の URL は使えない
        let _ = register(d.clone(), load_character(&d).unwrap());
        assert!(lookup(&format!("/{url}")).is_none());
        // 読み直したもの（pending）は、確定するまで使っているものを置き換えない。どちらの URL も返す
        let cur = register(d.clone(), load_character(&d).unwrap());
        let pend = register_as(d.clone(), load_character(&d).unwrap(), false);
        let (cu, pu) = (cur.carry.frames[0].clone(), pend.carry.frames[0].clone());
        assert_ne!(cu, pu);
        assert!(lookup(&format!("/{cu}")).is_some());
        assert!(lookup(&format!("/{pu}")).is_some());
        // デコードできず確定しないまま、もう一度読み直しても、使っているものは残る
        let again = register_as(d.clone(), load_character(&d).unwrap(), false);
        assert!(lookup(&format!("/{cu}")).is_some());
        assert!(lookup(&format!("/{pu}")).is_none());
        // 確定すると、前の世代は使えなくなる。ほかの世代の確定は何もしない
        let au = again.carry.frames[0].clone();
        commit(0);
        commit(1);
        assert!(lookup(&format!("/{cu}")).is_some());
        commit(au.split('-').next().unwrap().parse().unwrap());
        assert!(lookup(&format!("/{au}")).is_some());
        assert!(lookup(&format!("/{cu}")).is_none());
        let _ = fs::remove_dir_all(&d);
    }
}
