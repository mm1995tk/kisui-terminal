//! Workspace context の値（URL・パス・題・名前）の「正しい形」の決まりと、値をその形に直す処理。
//!
//! 決まりは、断る字を並べるのではなく、許す字を決める：Unicode の文字・結合記号・数字・句読点・記号のうち、描かれる字
//! （範囲は `context_rule_table.rs`。もとは `app/core/contextrule/allowed.json` で、`app/core/contextrule/gen` が作る）と、
//! ただ 1 つの空白 U+0020（2 つ続かず、先頭と末尾に無い）。制御文字・書式の字（ゼロ幅の字・文字の向きを変える字）・
//! ほかの空白・行の区切り・私用領域・未割り当ては、どの範囲にも無いので、ここに並べなくても通らない。
//!
//! 同じ決まりを 3 か所に書いている：kisui（`app/core/contextrule`）・画面（`app/desktop/src/features/workspace_context/shape.ts`）・ここ。
//! 3 か所とも、同じ表（`app/core/contextrule/cases.json`）でテストする。値を直すのは、ここだけ（画面は、ここが直した値を
//! 人に見せて覚える。`workspace_context.rs` の `workspace_context_fix`）。URL が、読んで書き戻した形（href）と同じかを
//! 確かめるのも、ここだけ（kisui と画面は、URL を字の決まりだけで見る）。

use serde::Serialize;

use crate::context_rule_table::{ALLOWED, NAME_BYTES, PATH_BYTES, SPACES, TITLE_CHARS, URL_BYTES};
use crate::open_url::parse_url;

/// 値が正しい形でない理由（画面が、これを文にして出す）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum Problem {
    /// http か https の URL として読めない
    Url,
    /// URL にユーザー名かパスワードがある
    Userinfo,
    /// 絶対パスでも `~`・`~/…` でもない
    Path,
    /// 許す字でない字がある
    Chars,
    /// 空白が続いている、または先頭か末尾にある
    Spaces,
    /// URL・パス・名前が長すぎる
    Long,
    /// 題が長すぎる
    TitleLong,
    /// そのほか、項目の形が違う（Machine が空・メモの id の形・題の出どころの印）
    Form,
}

fn in_ranges(table: &[(u32, u32)], c: char) -> bool {
    let c = c as u32;
    let i = table.partition_point(|&(_, hi)| hi < c);
    table.get(i).is_some_and(|&(lo, _)| lo <= c)
}

/// 許す字か（U+0020 は入らない）。
fn allowed(c: char) -> bool {
    in_ranges(ALLOWED, c)
}

/// 絵文字か文字かの出し方を選ぶ字（U+FE0E・U+FE0F）か。
fn is_emoji_selector(c: char) -> bool {
    c == '\u{fe0e}' || c == '\u{fe0f}'
}

/// 許す字と、その間の 1 つずつの U+0020 だけでできているか（先頭と末尾に空白は無い）。だめなら理由。
/// 絵文字に要る 3 つの字は、どの範囲にも無いが、決まった場所にだけ書ける：出し方を選ぶ字（U+FE0E・U+FE0F）は許す字の直後、
/// ゼロ幅の接合子（U+200D）は、許す字の直後か、そういう出し方を選ぶ字の直後。
fn text_problem(s: &str) -> Option<Problem> {
    let cs: Vec<char> = s.chars().collect();
    let at = |i: usize| allowed(cs[i]);
    let mut spaces = false;
    for (i, &c) in cs.iter().enumerate() {
        match c {
            ' ' => spaces |= i == 0 || i == cs.len() - 1 || cs[i - 1] == ' ',
            c if is_emoji_selector(c) => {
                if !(i >= 1 && at(i - 1)) {
                    return Some(Problem::Chars);
                }
            }
            '\u{200d}' => {
                if !((i >= 1 && at(i - 1)) || (i >= 2 && is_emoji_selector(cs[i - 1]) && at(i - 2)))
                {
                    return Some(Problem::Chars);
                }
            }
            c if !allowed(c) => return Some(Problem::Chars),
            _ => {}
        }
    }
    spaces.then_some(Problem::Spaces)
}

/// 題が正しい形でない理由（空の題は正しい形）。
pub fn title_problem(s: &str) -> Option<Problem> {
    text_problem(s).or((s.chars().count() > TITLE_CHARS).then_some(Problem::TitleLong))
}

/// 名前（Machine）が正しい形でない理由（空の名前も形は正しい。空でよいかは呼ぶ側が決める）。
pub fn name_problem(s: &str) -> Option<Problem> {
    text_problem(s).or((s.len() > NAME_BYTES).then_some(Problem::Long))
}

/// パスが正しい形でない理由。絶対パスか `~`・`~/…` で、許す字と 1 つずつの空白だけ、末尾に空白は無い。
/// パスは直さない（1 字でも変えると、別のフォルダを指すため）。
pub fn path_problem(s: &str) -> Option<Problem> {
    if !(s.starts_with('/') || s == "~" || s.starts_with("~/")) {
        return Some(Problem::Path);
    }
    text_problem(s).or((s.len() > PATH_BYTES).then_some(Problem::Long))
}

/// URL が、字の決まりに合わない理由（kisui と画面も、同じ決まりで見る）：ASCII の見える字（U+0021〜U+007E）だけ、
/// 小文字の `http://` か `https://` で始まり、ホストの部分（次の `/`・`?`・`#`・`\` まで）が空でなく、`@` が無い。
fn url_shape(s: &str) -> Option<Problem> {
    if s.len() > URL_BYTES {
        return Some(Problem::Long);
    }
    if !s.bytes().all(|b| (0x21..=0x7e).contains(&b)) {
        return Some(Problem::Chars);
    }
    let Some(rest) = s
        .strip_prefix("https://")
        .or_else(|| s.strip_prefix("http://"))
    else {
        return Some(Problem::Url);
    };
    let host = rest.split(['/', '?', '#', '\\']).next().unwrap_or("");
    if host.is_empty() {
        return Some(Problem::Url);
    }
    host.contains('@').then_some(Problem::Userinfo)
}

/// URL を、読んで書き戻した形（href）に直す。前後の空白は消え、空白や ASCII でない字は `%20` などになり、
/// `https://example.com` は `https://example.com/` になる。読めない・直しても字の決まりに合わなければ理由。
/// 読むのは `open_url.rs` の `parse_url`（開くときと同じ決まり。制御文字・ユーザー名とパスワード・http と https のほかを断る）。
pub fn fix_url(s: &str) -> Result<String, Problem> {
    let href = match parse_url(s) {
        Ok(u) => String::from(u),
        Err(_) => {
            let userinfo = tauri::Url::parse(s.trim())
                .is_ok_and(|u| !u.username().is_empty() || u.password().is_some());
            return Err(if userinfo {
                Problem::Userinfo
            } else {
                Problem::Url
            });
        }
    };
    match url_shape(&href) {
        None => Ok(href),
        Some(p) => Err(p),
    }
}

/// URL が正しい形でない理由。正しい形は、字の決まりに合い、読んで書き戻しても同じ文字列（覚えたものと開くものが同じ）。
/// 覚えるときの判定（`workspace_context.rs` の `valid`）は、`fix_url` で直しても変わらないことで、同じことを確かめる。
#[cfg(test)]
pub fn url_problem(s: &str) -> Option<Problem> {
    if let Some(p) = url_shape(s) {
        return Some(p);
    }
    match fix_url(s) {
        Ok(href) if href == s => None,
        Ok(_) => Some(Problem::Url),
        Err(p) => Some(p),
    }
}

/// 題を正しい形に直す：Unicode の空白（全角の空白・タブ・改行・NBSP など。`SPACES`）を U+0020 に替え、続く空白を 1 つにし、
/// 前後を削る。直しても正しい形でなければ理由（見えない字は削らない。削ると前後の字がつながって、別の文になるため）。
pub fn fix_title(s: &str) -> Result<String, Problem> {
    let mut out = String::with_capacity(s.len());
    for c in s.chars() {
        if in_ranges(SPACES, c) {
            if !out.is_empty() && !out.ends_with(' ') {
                out.push(' ');
            }
        } else {
            out.push(c);
        }
    }
    if out.ends_with(' ') {
        out.pop();
    }
    match title_problem(&out) {
        None => Ok(out),
        Some(p) => Err(p),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::context_rule_table::UNICODE_VERSION;
    use serde::Deserialize;
    use std::path::PathBuf;

    /// `app/core/contextrule/` のファイル（リポジトリの根から読む）。
    fn rule_file(name: &str) -> String {
        let p = PathBuf::from(env!("CARGO_MANIFEST_DIR"))
            .join("../../core/contextrule")
            .join(name);
        std::fs::read_to_string(&p).unwrap_or_else(|e| panic!("{}: {e}", p.display()))
    }

    #[derive(Deserialize)]
    struct Limits {
        #[serde(rename = "urlBytes")]
        url_bytes: usize,
        #[serde(rename = "pathBytes")]
        path_bytes: usize,
        #[serde(rename = "titleChars")]
        title_chars: usize,
        #[serde(rename = "nameBytes")]
        name_bytes: usize,
    }

    #[derive(Deserialize)]
    struct Table {
        unicode: String,
        allowed: Vec<String>,
        spaces: Vec<String>,
        limits: Limits,
    }

    fn ranges(v: &[String]) -> Vec<(u32, u32)> {
        v.iter()
            .map(|s| {
                let (lo, hi) = s.split_once('-').unwrap();
                (
                    u32::from_str_radix(lo, 16).unwrap(),
                    u32::from_str_radix(hi, 16).unwrap(),
                )
            })
            .collect()
    }

    #[test]
    fn the_copy_of_the_table_is_the_same_as_allowed_json() {
        let t: Table = serde_json::from_str(&rule_file("allowed.json")).unwrap();
        assert_eq!(t.unicode, UNICODE_VERSION);
        assert_eq!(ranges(&t.allowed), ALLOWED);
        assert_eq!(ranges(&t.spaces), SPACES);
        assert_eq!(t.limits.url_bytes, URL_BYTES);
        assert_eq!(t.limits.path_bytes, PATH_BYTES);
        assert_eq!(t.limits.title_chars, TITLE_CHARS);
        assert_eq!(t.limits.name_bytes, NAME_BYTES);
        // 2 分探索の前提：範囲は昇順で、重ならない
        for w in ALLOWED.windows(2) {
            assert!(w[0].0 <= w[0].1 && w[0].1 < w[1].0, "{w:?}");
        }
        assert!(!allowed(' '));
    }

    #[derive(Deserialize)]
    struct Case {
        kind: String,
        note: String,
        #[serde(rename = "in")]
        input: String,
        ok: bool,
        /// 無い（パスと名前）・null（直せない）・直したあとの値
        #[serde(default, deserialize_with = "some")]
        fixed: Option<Option<String>>,
    }

    fn some<'de, D: serde::Deserializer<'de>>(d: D) -> Result<Option<Option<String>>, D::Error> {
        Option::<String>::deserialize(d).map(Some)
    }

    #[derive(Deserialize)]
    struct Cases {
        cases: Vec<Case>,
    }

    /// kisui と画面も同じ表で確かめる。ここは、正しい形か（`ok`）に加えて、直したあとの値（`fixed`）も確かめる。
    #[test]
    fn the_shared_table_of_cases() {
        let f: Cases = serde_json::from_str(&rule_file("cases.json")).unwrap();
        assert!(!f.cases.is_empty());
        for c in &f.cases {
            let what = format!("{} ({}) {:?}", c.kind, c.note, c.input);
            match c.kind.as_str() {
                "url" => {
                    let fixed = c.fixed.clone().expect("a url case has fixed");
                    assert_eq!(url_shape(&c.input).is_none(), c.ok, "{what}");
                    assert_eq!(fix_url(&c.input).ok(), fixed, "{what}");
                    // 覚えてよいのは、直しても変わらないものだけ
                    assert_eq!(
                        url_problem(&c.input).is_none(),
                        fixed.as_deref() == Some(c.input.as_str()),
                        "{what}"
                    );
                    if let Some(f) = &fixed {
                        assert_eq!(url_problem(f), None, "{what}");
                    }
                }
                "title" => {
                    let fixed = c.fixed.clone().expect("a title case has fixed");
                    assert_eq!(title_problem(&c.input).is_none(), c.ok, "{what}");
                    assert_eq!(fix_title(&c.input).ok(), fixed, "{what}");
                    if c.ok {
                        assert_eq!(fixed.as_deref(), Some(c.input.as_str()), "{what}");
                    }
                    if let Some(f) = &fixed {
                        assert_eq!(title_problem(f), None, "{what}");
                    }
                }
                "path" => assert_eq!(path_problem(&c.input).is_none(), c.ok, "{what}"),
                "name" => assert_eq!(name_problem(&c.input).is_none(), c.ok, "{what}"),
                k => panic!("unknown kind {k}"),
            }
        }
    }

    #[test]
    fn the_reason_is_told_apart() {
        assert_eq!(title_problem("a\u{200b}b"), Some(Problem::Chars));
        assert_eq!(title_problem("a  b"), Some(Problem::Spaces));
        assert_eq!(title_problem(&"a".repeat(251)), Some(Problem::TitleLong));
        assert_eq!(path_problem("work"), Some(Problem::Path));
        assert_eq!(path_problem("/a\u{3000}b"), Some(Problem::Chars));
        assert_eq!(path_problem("/a "), Some(Problem::Spaces));
        assert_eq!(fix_url("https://user@a.example/"), Err(Problem::Userinfo));
        assert_eq!(fix_url("ftp://a.example/"), Err(Problem::Url));
        assert_eq!(url_problem("https://a.example"), Some(Problem::Url));
        assert_eq!(url_problem("https://a.example/a b"), Some(Problem::Chars));
        assert_eq!(
            fix_url(&format!("https://a.example/{}", "a".repeat(5000))),
            Err(Problem::Url)
        );
    }
}
