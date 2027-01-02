//! macOS：ページにキーがある間の Ctrl+Option の Shortcut を、日本語入力より先に受ける。
//!
//! 日本語入力がオンの間、Ctrl+Option のキーは変換中のキーとしてページに届き、ページのスクリプト（browser_keys.js）では
//! Shortcut と見分けられない。そこで、webview がページに渡す前に、AppKit のキーから見分ける
//! （kisui-native の ctrl_option_keys.rs。変換の途中のキーは、そちらで捨てる）。

use objc2_app_kit::{NSEvent, NSEventModifierFlags};

use crate::browser::KeyEvent;

/// タブ `tab` のページで押されたキー `event`。Shortcut にならないキー（矢印・F キーなど）は None。
pub fn read(event: &NSEvent, tab: &str) -> Option<KeyEvent> {
    let (code, plain) = code_of(event.keyCode())?;
    let flags = event.modifierFlags();
    // かな入力などで英字にならないときは、US 配列の字にする
    let key = event
        .charactersIgnoringModifiers()
        .map(|s| s.to_string())
        .filter(|s| s.len() == 1 && s.bytes().all(|b| b.is_ascii_graphic()))
        .unwrap_or_else(|| plain.to_string());
    Some(KeyEvent {
        tab: tab.to_string(),
        key,
        code,
        ctrl_key: flags.contains(NSEventModifierFlags::Control),
        shift_key: flags.contains(NSEventModifierFlags::Shift),
        alt_key: flags.contains(NSEventModifierFlags::Option),
        meta_key: flags.contains(NSEventModifierFlags::Command),
        repeat: event.isARepeat(),
    })
}

/// macOS のキーの番号から、DOM の `code` と、US 配列でそのキーが打つ字。
fn code_of(key_code: u16) -> Option<(String, char)> {
    let sign = |code: &str, c| Some((code.to_string(), c));
    match key_code {
        24 => return sign("Equal", '='),
        27 => return sign("Minus", '-'),
        30 => return sign("BracketRight", ']'),
        33 => return sign("BracketLeft", '['),
        39 => return sign("Quote", '\''),
        41 => return sign("Semicolon", ';'),
        42 => return sign("Backslash", '\\'),
        43 => return sign("Comma", ','),
        44 => return sign("Slash", '/'),
        47 => return sign("Period", '.'),
        49 => return sign("Space", ' '),
        50 => return sign("Backquote", '`'),
        _ => {}
    }
    // 番号の順の字。`_` は、字と数字のほかのキー
    const CHARS: &[u8] = b"asdfhgzxcv_bqweryt123465_97_80_ou_ip_lj_k____nm";
    let c = char::from(*CHARS.get(usize::from(key_code))?);
    match c {
        '_' => None,
        '0'..='9' => Some((format!("Digit{c}"), c)),
        _ => Some((format!("Key{}", c.to_ascii_uppercase()), c)),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    // 番号は、Carbon の HIToolbox/Events.h の kVK_ANSI_*
    #[test]
    fn names_keys_like_the_page() {
        for (n, code, c) in [
            (0, "KeyA", 'a'),
            (11, "KeyB", 'b'),
            (14, "KeyE", 'e'),
            (16, "KeyY", 'y'),
            (17, "KeyT", 't'),
            (18, "Digit1", '1'),
            (22, "Digit6", '6'),
            (23, "Digit5", '5'),
            (25, "Digit9", '9'),
            (29, "Digit0", '0'),
            (31, "KeyO", 'o'),
            (35, "KeyP", 'p'),
            (37, "KeyL", 'l'),
            (38, "KeyJ", 'j'),
            (40, "KeyK", 'k'),
            (45, "KeyN", 'n'),
            (46, "KeyM", 'm'),
            (24, "Equal", '='),
            (49, "Space", ' '),
        ] {
            assert_eq!(code_of(n), Some((code.to_string(), c)), "{n}");
        }
        // JIS の ¥ などの間・Return・Tab・矢印
        for n in [10, 36, 48, 123, 999] {
            assert_eq!(code_of(n), None, "{n}");
        }
    }
}
