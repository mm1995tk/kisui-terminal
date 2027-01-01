//! 内蔵ブラウザのタブが送る User-Agent。
//!
//! macOS の WKWebView が既定で送る User-Agent は
//! `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko)` で、Safari 本体が
//! 後ろに足す `Version/… Safari/605.1.15` が無い。User-Agent でブラウザを見分けるサイト（Google の検索のトップページなど）は、
//! これを知らないブラウザとして扱い、古いブラウザ向けの簡易版のページを返す。そこで、macOS のタブには、同じ OS の Safari と
//! 同じ形の User-Agent を渡す。
//!
//! Linux の WebKitGTK は、既定の User-Agent にはじめから `Version/… Safari/605.1.15` を入れているので、変えない。

/// Safari と同じ形の User-Agent。`major`・`minor` は macOS の版（`sw_vers -productVersion` の初めの 2 つ）。
///
/// OS の版は、Safari と同じく `10_15_7` に固定する（Safari は、本当の版を User-Agent に出さない）。Safari の版は、
/// macOS 26 からは OS と同じ数字、それより前は OS の版に 3 を足した数字（macOS 15 は Safari 18、macOS 14 は Safari 17）。
/// 古い macOS に新しい Safari を入れた人では、ここで出す版の方が低くなるが、サイトが Safari と見分けるには足りる。
// macOS の native 側だけが呼ぶ（Linux ではテストだけが使う）
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
pub fn safari_user_agent(major: u32, minor: u32) -> String {
    let safari = if major >= 26 { major } else { major + 3 };
    format!(
        "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) \
         Version/{safari}.{minor} Safari/605.1.15"
    )
}

/// `26.1`・`15.5.1` のような macOS の版から、初めの 2 つの数を取る。形が違えば None。
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
pub fn parse_os_version(v: &str) -> Option<(u32, u32)> {
    let mut parts = v.trim().split('.');
    let major = parts.next()?.parse().ok()?;
    let minor = match parts.next() {
        Some(s) => s.parse().ok()?,
        None => 0,
    };
    Some((major, minor))
}

/// このマシンの macOS の版（sysctl の `kern.osproductversion`）。取れなければ None。
#[cfg(target_os = "macos")]
fn os_version() -> Option<(u32, u32)> {
    let name = c"kern.osproductversion";
    let mut buf = [0u8; 32];
    let mut len: libc::size_t = buf.len();
    // SAFETY: buf と len は、sysctlbyname が書いてよい大きさを正しく伝えている。新しい値は渡さない（null と 0）。
    let rc = unsafe {
        libc::sysctlbyname(
            name.as_ptr(),
            buf.as_mut_ptr().cast(),
            &mut len,
            std::ptr::null_mut(),
            0,
        )
    };
    if rc != 0 {
        return None;
    }
    let bytes = &buf[..len.min(buf.len())];
    let end = bytes.iter().position(|&b| b == 0).unwrap_or(bytes.len());
    parse_os_version(std::str::from_utf8(&bytes[..end]).ok()?)
}

/// macOS のタブに渡す User-Agent。OS の版が取れなければ None（WKWebView の既定のまま）。
#[cfg(target_os = "macos")]
pub fn for_tabs() -> Option<String> {
    static UA: std::sync::OnceLock<Option<String>> = std::sync::OnceLock::new();
    UA.get_or_init(|| os_version().map(|(major, minor)| safari_user_agent(major, minor)))
        .clone()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn safari_version_follows_macos() {
        let ua = safari_user_agent(26, 1);
        assert!(ua.ends_with(" Version/26.1 Safari/605.1.15"), "{ua}");
        assert!(ua.starts_with("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) "));
        assert!(safari_user_agent(15, 5).ends_with(" Version/18.5 Safari/605.1.15"));
        assert!(safari_user_agent(14, 0).ends_with(" Version/17.0 Safari/605.1.15"));
    }

    #[test]
    fn parses_os_version() {
        assert_eq!(parse_os_version("26.1"), Some((26, 1)));
        assert_eq!(parse_os_version("15.5.1\n"), Some((15, 5)));
        assert_eq!(parse_os_version("26"), Some((26, 0)));
        assert_eq!(parse_os_version(""), None);
        assert_eq!(parse_os_version("x.1"), None);
    }
}
