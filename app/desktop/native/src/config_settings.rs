//! 設定の画面（Window の Cmd+,）が、設定ファイルの値を読み、`config.local.toml` に書く（Tauri のコマンド `config_settings`・`config_setting_edit`・
//! `config_shortcut_edit`）。
//!
//! 読むときは、`config.toml` の値と `config.local.toml` の値を分けて返す（画面が、変えたものと元の値を見分ける）。書くのは `config.local.toml` だけ。
//! 値を消すと、`config.toml` の値か、kisui-terminal の元の値に戻る。
//!
//! 書ける設定は [`SETTINGS`] にあるものだけ。画面の一覧は app/desktop/src/features/settings/settings.ts で、同じ名前を使う。
//! 書く前に、値を確かめ（[`check`]）、さらに書いたあとの設定の全部を起動のときと同じに確かめる（[`config::load_with_local`]）。
//! `[server]` は、間違いがあると手元の `kisui serve` が起動しないので、`app/core/settings/settings.go` と同じ決まりで確かめる。
//!
//! ほかの項目・コメント・並びは変えない。消した項目のすぐ上に続くコメントは、その項目のものとして一緒に消す。空の行より前のコメントは残す
//! （`[[gui.machines]]` の項目を消すときと同じ。config_list.rs）。

use std::collections::BTreeMap;
use std::path::Path;

use serde::{Deserialize, Serialize};
use toml_edit::{Array, DocumentMut, Item, Table, TableLike, Value};

use crate::config::{self, ConfigShortcut, FILES};
use crate::config_list::{kept_comments, mend_after_remove, table_positions};
use crate::config_terminal::{expand, runnable};

/// 設定 1 つの値。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(untagged)]
pub enum SettingValue {
    Flag(bool),
    Number(i64),
    Text(String),
    List(Vec<String>),
}

/// 設定に書ける値の種類。
#[derive(Debug, Clone, Copy)]
enum Kind {
    /// 決まった言葉のどれか
    Word(&'static [&'static str]),
    /// 範囲の中の整数
    Number(i64, i64),
    Flag,
    /// 通知の音の名前（空は鳴らさない）
    Sound,
    /// 画像のファイル
    Image,
    /// メモをプレビューするコマンド
    Preview,
    /// フォルダ
    Dir,
    /// シェル
    Shell,
    /// サイトの名前の並び
    Sites,
}

/// 設定の画面で変えられる設定（設定ファイルのキー）と、値の種類。
const SETTINGS: [(&str, Kind); 12] = [
    ("ui-language", Kind::Word(&["en", "ja"])),
    ("gui.panes.gap", Kind::Number(0, 40)),
    ("gui.sidebar.tabs-height", Kind::Number(10, 90)),
    ("gui.window.image", Kind::Image),
    ("gui.notification.sound", Kind::Sound),
    ("gui.context.preview", Kind::Preview),
    ("server.start_dir", Kind::Dir),
    ("server.shell", Kind::Shell),
    ("server.pane_reach", Kind::Word(&["own", "all"])),
    ("server.idle_stop_days", Kind::Number(0, 36500)),
    ("gui.browser.enabled", Kind::Flag),
    ("gui.browser.passkey_sites", Kind::Sites),
];

/// 2 つのファイルに書いてある値。書いていなければ無い。
#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize)]
pub struct Written {
    /// `config.toml`
    #[serde(skip_serializing_if = "Option::is_none")]
    base: Option<SettingValue>,
    /// `config.local.toml`（こちらが勝つ）
    #[serde(skip_serializing_if = "Option::is_none")]
    local: Option<SettingValue>,
}

/// 設定の画面に出すもの。
#[derive(Debug, Default, PartialEq, Eq, Serialize)]
pub struct Settings {
    /// 設定の名前ごとの、書いてある値
    values: BTreeMap<&'static str, Written>,
    /// 設定で足した Shortcut（`config_gui` の `shortcuts` と同じ形）
    shortcuts: Vec<ConfigShortcut>,
}

/// 書けなかった理由。画面へは `{ kind, detail }` の形で渡す（画面が `kind` で言葉を選ぶ）。
#[derive(Debug, PartialEq, Eq, Serialize)]
#[serde(tag = "kind", content = "detail", rename_all = "lowercase")]
pub enum SettingError {
    /// その設定に書ける値ではない（中身は設定の名前）
    Form(String),
    /// 有るフォルダでない（中身は書こうとした値）
    NotDir(String),
    /// 実行できるファイルでない（中身は書こうとした値）
    NotExec(String),
    /// 有るファイルでない（中身は書こうとした値）
    NotFile(String),
    /// 公開サフィックスなので、サブドメインをまとめて書けない（中身はその項目）
    Suffix(String),
    /// 設定ファイルを読めない・書けない・書いたあとの設定が確かめを通らない（中身は場所を含む説明）
    File(String),
}

impl From<String> for SettingError {
    fn from(s: String) -> Self {
        SettingError::File(s)
    }
}

/// 設定のフォルダ `dir` の 2 つのファイルに書いてある値と Shortcut を読む。
pub fn read(dir: &Path) -> Result<Settings, SettingError> {
    let local = config::read_text(&dir.join(FILES[1]))?.unwrap_or_default();
    read_with_local(dir, &local)
}

/// `config.local.toml` の中身を `local` としたときの、2 つのファイルに書いてある値と Shortcut。
fn read_with_local(dir: &Path, local: &str) -> Result<Settings, SettingError> {
    let shortcuts = config::load_with_local(dir, local)?.shortcuts;
    let base = config::read_text(&dir.join(FILES[0]))?.unwrap_or_default();
    // 上で読めているので、ここで読めないことはない
    let table = |text: &str| text.parse::<toml::Table>().unwrap_or_default();
    let (base, local) = (table(&base), table(local));
    let mut values = BTreeMap::new();
    for (id, kind) in SETTINGS {
        let w = Written {
            base: written(&base, id, kind),
            local: written(&local, id, kind),
        };
        if w != Written::default() {
            values.insert(id, w);
        }
    }
    Ok(Settings { values, shortcuts })
}

/// 1 つのファイルに書いてある、設定 `id` の値。型が違うもの・使えない言葉や数は、書いていないのと同じに扱う（読む側も使わない）。
fn written(file: &toml::Table, id: &str, kind: Kind) -> Option<SettingValue> {
    let mut keys = id.split('.');
    let first = file.get(keys.next()?)?;
    let v = keys.try_fold(first, |t, k| t.get(k))?;
    let v = SettingValue::deserialize(v.clone()).ok()?;
    let ok = match (&v, kind) {
        (SettingValue::Flag(_), Kind::Flag) | (SettingValue::List(_), Kind::Sites) => true,
        (SettingValue::Number(n), Kind::Number(min, max)) => (min..=max).contains(n),
        (SettingValue::Text(s), Kind::Word(words)) => words.contains(&s.as_str()),
        (
            SettingValue::Text(_),
            Kind::Sound | Kind::Image | Kind::Preview | Kind::Dir | Kind::Shell,
        ) => true,
        _ => false,
    };
    ok.then_some(v)
}

/// 書いてよい値か。`home` は `~` を開くための `$HOME`。
fn check(
    id: &str,
    kind: Kind,
    value: &SettingValue,
    home: Option<&Path>,
) -> Result<(), SettingError> {
    let form = || SettingError::Form(id.to_string());
    let fits = |ok: bool| if ok { Ok(()) } else { Err(form()) };
    match (value, kind) {
        (SettingValue::Flag(_), Kind::Flag) => Ok(()),
        (SettingValue::Number(n), Kind::Number(min, max)) => fits((min..=max).contains(n)),
        (SettingValue::Text(s), Kind::Word(words)) => fits(words.contains(&s.as_str())),
        (SettingValue::Text(s), Kind::Sound) => fits(!s.chars().any(char::is_control)),
        (SettingValue::Text(s), Kind::Image) => {
            fits(s.starts_with('/') || s.starts_with("~/"))?;
            if expand(s, home).is_some_and(|p| p.is_file()) {
                Ok(())
            } else {
                Err(SettingError::NotFile(s.clone()))
            }
        }
        (SettingValue::Text(s), Kind::Preview) => {
            // `{file}` は無くてもよい（メモのパスを、最後の語として足す）
            config::preview_words(s).map(drop).map_err(|_| form())
        }
        (SettingValue::Text(s), Kind::Dir) => {
            fits(config::valid_start_dir(s))?;
            if expand(s, home).is_some_and(|p| p.is_dir()) {
                Ok(())
            } else {
                Err(SettingError::NotDir(s.clone()))
            }
        }
        (SettingValue::Text(s), Kind::Shell) => {
            fits(config::valid_shell(s))?;
            if expand(s, home).is_some_and(|p| runnable(&p)) {
                Ok(())
            } else {
                Err(SettingError::NotExec(s.clone()))
            }
        }
        (SettingValue::List(sites), Kind::Sites) => {
            fits(sites.iter().all(|s| config::valid_site(s)))?;
            match sites.iter().find(|s| config::public_suffix_site(s)) {
                Some(s) => Err(SettingError::Suffix(s.clone())),
                None => Ok(()),
            }
        }
        _ => Err(form()),
    }
}

/// 設定 `id` の値を `config.local.toml` に書く。`value` が無ければ、そこから消す。書いたあとの [`read`] と同じものを返す。
pub fn write(
    dir: &Path,
    home: Option<&Path>,
    id: &str,
    value: Option<SettingValue>,
) -> Result<Settings, SettingError> {
    let (id, kind) = *SETTINGS
        .iter()
        .find(|(name, _)| *name == id)
        .ok_or_else(|| SettingError::Form(id.to_string()))?;
    if let Some(v) = &value {
        check(id, kind, v, home)?;
    }
    let keys: Vec<&str> = id.split('.').collect();
    edit(dir, &keys, value.map(to_toml))
}

/// Shortcut `key` で行うコマンドを `config.local.toml` の `[gui.shortcuts]` に書く。`command` が無ければ、そこから消す。
/// 書き方とコマンドの名前が使えるかは、画面が確かめる（起動のときと同じ）。書いたあとの [`read`] と同じものを返す。
pub fn write_shortcut(
    dir: &Path,
    key: &str,
    command: Option<String>,
) -> Result<Settings, SettingError> {
    let bad = |s: &str| s.is_empty() || s.chars().any(char::is_control);
    if bad(key) || command.as_deref().is_some_and(bad) {
        return Err(SettingError::Form("gui.shortcuts".into()));
    }
    edit(dir, &["gui", "shortcuts", key], command.map(Value::from))
}

fn to_toml(v: SettingValue) -> Value {
    match v {
        SettingValue::Flag(b) => Value::from(b),
        SettingValue::Number(n) => Value::from(n),
        SettingValue::Text(s) => Value::from(s),
        SettingValue::List(l) => Value::Array(l.into_iter().collect::<Array>()),
    }
}

/// `config.local.toml` の `keys`（表の名前と、最後にキー）を `value` にする（無ければ消す）。書く前に、書いたあとの設定の全部を確かめる。
fn edit(dir: &Path, keys: &[&str], value: Option<Value>) -> Result<Settings, SettingError> {
    let mut after = Settings::default();
    config::edit_local(dir, |doc, path| {
        match value {
            Some(v) => set(doc, keys, v).map_err(|table| {
                SettingError::File(format!("{}: [{table}] が表ではありません", path.display()))
            })?,
            None => unset(doc, keys),
        }
        after = read_with_local(dir, &doc.to_string())?;
        Ok::<(), SettingError>(())
    })?;
    Ok(after)
}

/// `keys` の値を `value` にする。前の値があれば、その前後の空白と行末のコメントを残す。途中の表が無ければ作る。
/// 途中に表でないものがあれば、その名前を返す。
fn set(doc: &mut DocumentMut, keys: &[&str], value: Value) -> Result<(), String> {
    let (key, tables) = keys.split_last().expect("キーは 1 つ以上ある");
    let mut at: &mut dyn TableLike = doc.as_table_mut();
    for (i, name) in tables.iter().enumerate() {
        let item = at.entry(name).or_insert_with(|| {
            let mut t = Table::new();
            // 見出しを書くのは、値の入る表だけ（`[gui.panes]` を足すのに、`[gui]` は書かない）
            t.set_implicit(i + 1 < tables.len());
            Item::Table(t)
        });
        at = item
            .as_table_like_mut()
            .ok_or_else(|| tables[..=i].join("."))?;
    }
    match at.get_mut(key).and_then(Item::as_value_mut) {
        Some(old) => {
            let decor = old.decor().clone();
            *old = match (old.as_array(), value) {
                (Some(was), Value::Array(new)) => Value::Array(keep_lines(was, new)),
                (_, value) => value,
            };
            *old.decor_mut() = decor;
        }
        None => {
            at.insert(key, Item::Value(value));
        }
    }
    Ok(())
}

/// 並び `was` を `new` の中身にする。`was` を 1 行に 1 つずつ書いてあれば、残る値の行と、そのコメントを残す
/// （消す値の行のコメントは、値と一緒に消す）。
fn keep_lines(was: &Array, new: Array) -> Array {
    let part = |s: Option<&toml_edit::RawString>| -> String {
        s.and_then(|s| s.as_str()).unwrap_or("").into()
    };
    let end = part(Some(was.trailing()));
    // 値ごとの、（上の行からの字, 値の行の終わりの字）。`,` のあとの字は、行の終わりまでが前の値のもの
    let mut lines: Vec<(String, String)> = Vec::new();
    let mut open = String::new();
    let mut carried = String::new();
    for v in was.iter() {
        let before = carried + &part(v.decor().prefix());
        let (tail, own) = before.split_at(before.find('\n').unwrap_or(0));
        match lines.last_mut() {
            Some(last) => last.1 = tail.into(),
            None => open = tail.into(),
        }
        lines.push((own.into(), String::new()));
        carried = part(v.decor().suffix());
    }
    let after = carried + &end;
    let (tail, close) = after.split_at(after.find('\n').unwrap_or(0));
    let Some(last) = lines.last_mut() else {
        return new;
    };
    last.1 = tail.into();
    let indent = lines
        .iter()
        .find_map(|(own, _)| own.rfind('\n').map(|at| own[at..].to_string()));
    let many_lines = close.contains('\n');
    if indent.is_none() && !many_lines {
        return new;
    }
    let indent = indent.unwrap_or_else(|| "\n  ".into());
    let mut out = Array::new();
    let mut tail = open;
    for v in new {
        let line = was
            .iter()
            .position(|w| w.as_str() == v.as_str())
            .map(|i| lines[i].clone());
        let (own, next) = line.unwrap_or_else(|| (indent.clone(), String::new()));
        // 行の途中に書いてあった値を、コメントの後ろに続けない
        let own = if tail.contains('#') && !own.contains('\n') {
            indent.clone()
        } else {
            own
        };
        out.push_formatted(v.decorated(format!("{tail}{own}"), ""));
        tail = next;
    }
    // `]` も、コメントの後ろに続けない
    let commented = tail.contains('#') && !many_lines;
    let close = if commented { "\n" } else { close };
    out.set_trailing(format!("{tail}{close}"));
    out.set_trailing_comma(many_lines || commented);
    out
}

/// `keys` の値を消す。値が無くなった表は、コメントが付いていなければ、見出しごと消す。無ければ何もしない。
fn unset(doc: &mut DocumentMut, keys: &[&str]) {
    let (key, tables) = keys.split_last().expect("キーは 1 つ以上ある");
    let mut positions = Vec::new();
    table_positions(doc.as_table(), &mut positions);
    let Some(parent) = table_at(doc, tables) else {
        unset_inline(doc.as_table_mut(), keys);
        return;
    };
    let position = parent.position();
    let after: Option<String> = parent
        .iter()
        .skip_while(|(k, _)| k != key)
        .nth(1)
        .filter(|(_, i)| i.is_value())
        .map(|(k, _)| k.to_string());
    let Some((gone, _)) = parent.remove_entry(key) else {
        return;
    };
    let kept = kept_comments(gone.leaf_decor().prefix().and_then(|p| p.as_str()));
    if let Some(mut next) = after.and_then(|k| parent.key_mut(&k)) {
        let decor = next.leaf_decor_mut();
        let old = decor.prefix().and_then(|p| p.as_str()).unwrap_or("");
        let new = format!("{kept}{old}");
        decor.set_prefix(new);
    } else {
        // 表の終わりの項目なら、残すコメントは、ファイルの中で次に来る表の前に付ける
        mend_after_remove(doc, &positions, position.unwrap_or(-1), &kept, false);
    }
    for depth in (1..=tables.len()).rev() {
        let Some(t) = table_at(doc, &tables[..depth]) else {
            return;
        };
        let commented = [t.decor().prefix(), t.decor().suffix()]
            .into_iter()
            .flatten()
            .any(|d| d.as_str().is_some_and(|s| s.contains('#')));
        if !t.is_empty() || commented {
            return;
        }
        // 見出しを書かない表（`[gui.panes]` だけのときの `[gui]`）は、消しても、ファイルの中身は変わらない
        let gone = (!t.is_implicit()).then(|| t.position()).flatten();
        let name = tables[depth - 1];
        match depth {
            1 => doc.as_table_mut().remove(name),
            _ => table_at(doc, &tables[..depth - 1]).and_then(|t| t.remove(name)),
        };
        if let Some(p) = gone {
            let at_start = doc.as_table().iter().all(|(_, i)| !i.is_value())
                && positions.iter().all(|&q| q >= p);
            mend_after_remove(doc, &positions, p, "", at_start);
        }
    }
}

/// `{ … }` の形の表の中の `keys` の値を消す。値が無くなった表も消す。無ければ何もしない。
fn unset_inline(table: &mut dyn TableLike, keys: &[&str]) {
    let Some((key, rest)) = keys.split_first() else {
        return;
    };
    if rest.is_empty() {
        table.remove(key);
        return;
    }
    let Some(inner) = table.get_mut(key).and_then(Item::as_table_like_mut) else {
        return;
    };
    let had = !inner.is_empty();
    unset_inline(inner, rest);
    if had && inner.is_empty() {
        table.remove(key);
    }
}

/// `names` をたどった先の表（`[a.b]` の形のもの）。無ければ None。
fn table_at<'a>(doc: &'a mut DocumentMut, names: &[&str]) -> Option<&'a mut Table> {
    names.iter().try_fold(doc.as_table_mut(), |t, name| {
        t.get_mut(name).and_then(Item::as_table_mut)
    })
}

/// この OS で選べる、通知の音の名前（名前の順）。
pub fn sounds(home: Option<&Path>) -> Vec<String> {
    let dirs: Vec<std::path::PathBuf> = if cfg!(target_os = "macos") {
        ["/System/Library/Sounds", "/Library/Sounds"]
            .into_iter()
            .map(Into::into)
            .chain(home.map(|h| h.join("Library/Sounds")))
            .collect()
    } else {
        vec!["/usr/share/sounds/freedesktop/stereo".into()]
    };
    sounds_in(&dirs)
}

/// `dirs` にある音のファイルの、拡張子を除いた名前（名前の順）。
fn sounds_in(dirs: &[std::path::PathBuf]) -> Vec<String> {
    let mut names: Vec<String> = dirs
        .iter()
        .filter_map(|d| std::fs::read_dir(d).ok())
        .flatten()
        .filter_map(|e| {
            let path = e.ok()?.path();
            let ext = path.extension()?.to_str()?.to_ascii_lowercase();
            if !["aiff", "aif", "caf", "wav", "oga", "ogg"].contains(&ext.as_str()) {
                return None;
            }
            path.file_stem()?.to_str().map(Into::into)
        })
        .collect();
    names.sort();
    names.dedup();
    names
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs;
    use std::path::PathBuf;

    /// 設定のフォルダと、ホーム（テストが終わったら消す）。
    struct Dirs {
        root: PathBuf,
        dir: PathBuf,
        home: PathBuf,
    }

    impl Dirs {
        fn new(name: &str) -> Self {
            let root = std::env::temp_dir().join(format!(
                "kisui-config-settings-{name}-{}",
                std::process::id()
            ));
            let _ = fs::remove_dir_all(&root);
            let (dir, home) = (root.join("config"), root.join("home"));
            fs::create_dir_all(&dir).unwrap();
            fs::create_dir_all(home.join("work")).unwrap();
            Self { root, dir, home }
        }

        fn base(&self, text: &str) {
            fs::write(self.dir.join(FILES[0]), text).unwrap();
        }

        fn local(&self, text: &str) {
            fs::write(self.dir.join(FILES[1]), text).unwrap();
        }

        fn local_text(&self) -> String {
            fs::read_to_string(self.dir.join(FILES[1])).unwrap_or_default()
        }

        fn write(&self, id: &str, v: Option<SettingValue>) -> Result<Settings, SettingError> {
            write(&self.dir, Some(&self.home), id, v)
        }
    }

    impl Drop for Dirs {
        fn drop(&mut self) {
            let _ = fs::remove_dir_all(&self.root);
        }
    }

    fn text(s: &str) -> Option<SettingValue> {
        Some(SettingValue::Text(s.into()))
    }

    fn number(n: i64) -> Option<SettingValue> {
        Some(SettingValue::Number(n))
    }

    #[test]
    fn reads_the_two_files_apart() {
        let d = Dirs::new("read");
        d.base("ui-language = \"ja\"\n[gui.panes]\ngap = 10\n[gui.shortcuts]\n\"Ctrl+Alt+N\" = \"workspace.new\"\n");
        d.local("[gui.panes]\ngap = 4\n[gui.browser]\npasskey_sites = [\"github.com\"]\n");
        let got = read(&d.dir).unwrap();
        assert_eq!(
            serde_json::to_value(&got).unwrap(),
            serde_json::json!({
                "values": {
                    "ui-language": { "base": "ja" },
                    "gui.panes.gap": { "base": 10, "local": 4 },
                    "gui.browser.passkey_sites": { "local": ["github.com"] },
                },
                "shortcuts": [{ "key": "Ctrl+Alt+N", "command": "workspace.new", "source": 0 }],
            })
        );
    }

    #[test]
    fn ignores_values_of_another_type_and_reports_a_broken_file() {
        let d = Dirs::new("odd");
        d.local("ui-language = 3\nserver = 1\n");
        assert_eq!(read(&d.dir).unwrap(), Settings::default());
        d.local("[gui.panes]\ngap = 99\n");
        assert!(matches!(read(&d.dir), Err(SettingError::File(_))));
        d.local("oops");
        assert!(matches!(read(&d.dir), Err(SettingError::File(_))));
        assert!(matches!(
            d.write("gui.panes.gap", number(3)),
            Err(SettingError::File(_))
        ));
        assert_eq!(d.local_text(), "oops");
    }

    #[test]
    fn writes_only_config_local_and_keeps_comments_and_order() {
        let d = Dirs::new("keep");
        let base = "[gui.panes]\ngap = 10\n";
        d.base(base);
        d.local(
            "# mine\n\n[[gui.machines]]\nssh = \"a\" # work\n\n# look\n[gui.panes]\n# wide\ngap = 8 # px\n",
        );
        let got = d.write("gui.panes.gap", number(12)).unwrap();
        assert_eq!(
            got.values["gui.panes.gap"],
            Written {
                base: number(10),
                local: number(12)
            }
        );
        d.write("gui.sidebar.tabs-height", number(50)).unwrap();
        d.write("server.pane_reach", text("all")).unwrap();
        assert_eq!(
            d.local_text(),
            "# mine\n\n[[gui.machines]]\nssh = \"a\" # work\n\n# look\n[gui.panes]\n# wide\ngap = 12 # px\n\n[gui.sidebar]\ntabs-height = 50\n\n[server]\npane_reach = \"all\"\n"
        );
        assert_eq!(fs::read_to_string(d.dir.join(FILES[0])).unwrap(), base);
    }

    #[test]
    fn removing_a_value_drops_the_empty_table_but_not_free_comments() {
        let d = Dirs::new("remove");
        // 書いて消すと、元の中身に戻る
        for before in [
            "",
            "[[gui.machines]]\nssh = \"a\"\n",
            "# head\n\n[server]\nidle_stop_days = 3\n",
            "[gui]\nmascot = \"cat\"\n",
        ] {
            d.local(before);
            d.write("gui.panes.gap", number(3)).unwrap();
            assert_ne!(d.local_text(), before);
            d.write("gui.panes.gap", None).unwrap();
            assert_eq!(d.local_text(), before);
        }
        // 項目のすぐ上のコメントは消え、空の行より前のコメントは残る
        d.local("[server]\n# note\n\n# days\nidle_stop_days = 3\nshell = \"/bin/sh\"\n");
        d.write("server.idle_stop_days", None).unwrap();
        assert_eq!(d.local_text(), "[server]\n# note\n\nshell = \"/bin/sh\"\n");
        d.local("[server]\n# note\n\nidle_stop_days = 3\n\n[gui.panes]\ngap = 1\n");
        d.write("server.idle_stop_days", None).unwrap();
        assert!(d.local_text().contains("# note\n"));
        // コメントの付いた見出しは残す
        d.local("# my server\n[server]\nidle_stop_days = 3\n");
        d.write("server.idle_stop_days", None).unwrap();
        assert_eq!(d.local_text(), "# my server\n[server]\n");
        // 消したあとも、読める
        read(&d.dir).unwrap();
        // 書いていない設定を消しても、何も変わらない
        d.local("# only\n");
        d.write("ui-language", None).unwrap();
        assert_eq!(d.local_text(), "# only\n");
    }

    #[test]
    fn writes_into_every_shape_of_table() {
        let d = Dirs::new("shape");
        d.local("gui = { panes = { gap = 1 } }\n");
        d.write("gui.panes.gap", number(2)).unwrap();
        d.write("gui.sidebar.tabs-height", number(50)).unwrap();
        let got = read(&d.dir).unwrap();
        assert_eq!(got.values["gui.panes.gap"].local, number(2));
        assert_eq!(got.values["gui.sidebar.tabs-height"].local, number(50));
        d.write("gui.panes.gap", None).unwrap();
        let got = read(&d.dir).unwrap();
        assert!(!got.values.contains_key("gui.panes.gap"));
        assert_eq!(got.values["gui.sidebar.tabs-height"].local, number(50));
        d.local("[gui]\npanes.gap = 1\n");
        d.write("gui.panes.gap", number(2)).unwrap();
        assert_eq!(d.local_text(), "[gui]\npanes.gap = 2\n");
        d.write("gui.panes.gap", None).unwrap();
        assert!(!d.local_text().contains("gap"));
        d.local("server = 1\n");
        assert!(matches!(
            d.write("server.idle_stop_days", number(1)),
            Err(SettingError::File(_))
        ));
        assert_eq!(d.local_text(), "server = 1\n");
    }

    #[test]
    fn refuses_what_would_not_work() {
        let d = Dirs::new("refuse");
        fs::write(d.home.join("plain"), "x").unwrap();
        let form = |id: &str| Err(SettingError::Form(id.into()));
        for (id, v) in [
            ("ui-language", text("fr")),
            ("ui-language", number(1)),
            ("gui.panes.gap", number(41)),
            ("gui.sidebar.tabs-height", number(9)),
            ("gui.window.image", text("wall.jpg")),
            ("gui.context.preview", text("'glow {file}")),
            ("server.start_dir", text("work")),
            ("server.shell", text("zsh")),
            ("server.pane_reach", text("everything")),
            ("server.idle_stop_days", number(-1)),
            (
                "gui.browser.passkey_sites",
                Some(SettingValue::List(vec!["https://github.com".into()])),
            ),
            ("gui.mascot", text("cat")),
        ] {
            assert_eq!(d.write(id, v), form(id), "{id}");
        }
        assert_eq!(
            d.write("server.start_dir", text("~/none")),
            Err(SettingError::NotDir("~/none".into()))
        );
        assert_eq!(
            d.write("gui.window.image", text("~/none.png")),
            Err(SettingError::NotFile("~/none.png".into()))
        );
        #[cfg(unix)]
        assert_eq!(
            d.write("server.shell", text("~/plain")),
            Err(SettingError::NotExec("~/plain".into()))
        );
        assert_eq!(
            d.write(
                "gui.browser.passkey_sites",
                Some(SettingValue::List(vec![
                    "github.com".into(),
                    ".github.io".into()
                ]))
            ),
            Err(SettingError::Suffix(".github.io".into()))
        );
        assert!(!d.dir.join(FILES[1]).exists());
        // 使える値は書ける
        d.write("gui.window.image", text("~/plain")).unwrap();
        d.write("server.start_dir", text("~/work")).unwrap();
        d.write("gui.context.preview", text("glow {file}")).unwrap();
        d.write("gui.context.preview", text("glow")).unwrap();
        d.write("gui.notification.sound", text("")).unwrap();
        assert_eq!(
            read(&d.dir).unwrap().values["gui.notification.sound"].local,
            text("")
        );
    }

    #[test]
    fn keeps_the_comments_in_a_list() {
        let d = Dirs::new("list-comments");
        let write = |sites: &[&str]| {
            let sites = sites.iter().map(|s| s.to_string()).collect();
            d.write("gui.browser.passkey_sites", Some(SettingValue::List(sites)))
                .unwrap();
            fs::read_to_string(d.dir.join(FILES[1])).unwrap()
        };
        let start = "[gui.browser]\npasskey_sites = [ # sites\n    # work\n    \"a.com\", # why a\n    \"b.com\" # why b\n    # end\n] # all\n";
        d.local(start);
        assert_eq!(
            write(&["a.com", "b.com", "c.com"]),
            "[gui.browser]\npasskey_sites = [ # sites\n    # work\n    \"a.com\", # why a\n    \"b.com\", # why b\n    \"c.com\",\n    # end\n] # all\n"
        );
        assert_eq!(
            write(&["a.com", "c.com"]),
            "[gui.browser]\npasskey_sites = [ # sites\n    # work\n    \"a.com\", # why a\n    \"c.com\",\n    # end\n] # all\n"
        );
        assert_eq!(
            write(&["c.com"]),
            "[gui.browser]\npasskey_sites = [ # sites\n    \"c.com\",\n    # end\n] # all\n"
        );
        d.local(
            "[gui.browser]\npasskey_sites = [\n  \"a.com\", # why a\n  \"b.com\", \"c.com\"]\n",
        );
        assert_eq!(
            write(&["a.com", "c.com"]),
            "[gui.browser]\npasskey_sites = [\n  \"a.com\", # why a\n  \"c.com\"]\n"
        );
        assert_eq!(
            write(&["a.com"]),
            "[gui.browser]\npasskey_sites = [\n  \"a.com\", # why a\n]\n"
        );
        // 1 行に書いたもの
        d.local("[gui.browser]\npasskey_sites = [\"a.com\"] # all\n");
        assert_eq!(
            write(&["a.com", "b.com"]),
            "[gui.browser]\npasskey_sites = [\"a.com\", \"b.com\"] # all\n"
        );
    }

    #[test]
    fn writes_and_removes_shortcuts() {
        let d = Dirs::new("shortcuts");
        d.base("[gui.shortcuts]\n\"Ctrl+Alt+N\" = \"workspace.new\"\n");
        let put = |key: &str, c: Option<&str>| {
            write_shortcut(&d.dir, key, c.map(Into::into))
                .unwrap()
                .shortcuts
                .into_iter()
                .map(|s| (s.key, s.command, s.source))
                .collect::<Vec<_>>()
        };
        let s = |k: &str, c: &str, n: u8| (k.to_string(), c.to_string(), n);
        assert_eq!(
            put("Cmd+.", Some("none")),
            [s("Cmd+.", "none", 1), s("Ctrl+Alt+N", "workspace.new", 0)]
        );
        assert_eq!(
            put("Ctrl+Alt+N", Some("tab.new")),
            [s("Cmd+.", "none", 1), s("Ctrl+Alt+N", "tab.new", 1)]
        );
        assert_eq!(
            d.local_text(),
            "[gui.shortcuts]\n\"Cmd+.\" = \"none\"\n\"Ctrl+Alt+N\" = \"tab.new\"\n"
        );
        put("Cmd+.", None);
        assert_eq!(
            put("Ctrl+Alt+N", None),
            [s("Ctrl+Alt+N", "workspace.new", 0)]
        );
        assert_eq!(d.local_text(), "");
        assert!(write_shortcut(&d.dir, "", None).is_err());
    }

    #[test]
    fn lists_sounds_by_name() {
        let d = Dirs::new("sounds");
        for f in ["Tink.aiff", "Basso.aiff", "readme.txt", "bell.oga"] {
            fs::write(d.home.join(f), "").unwrap();
        }
        assert_eq!(
            sounds_in(&[d.home.clone(), d.home.join("none")]),
            ["Basso", "Tink", "bell"]
        );
    }
}
