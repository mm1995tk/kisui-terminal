package input

import "strings"

// HasControlChar は、s に制御文字（C0・DEL・C1）が入っているか。
func HasControlChar(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			return true
		}
	}
	return false
}

// Cd は term.cd がシェルに打つ文字。打ちかけの行に続けて実行されないよう、行末へ行って行頭まで消してから打つ（Ctrl+E・Ctrl+U）。
func Cd(path string) []byte {
	return []byte("\x05\x15cd -- " + quoteWord(path) + "\r")
}

// quoteWord は s を、bash・zsh・fish のどれでも元の s の 1 語になる形に引用する。単引用符で囲み、' と \ は、二重引用符で書いて
// 外に出す（fish は、単引用符の中の \' と \\ をエスケープとして読む）。
func quoteWord(s string) string {
	return "'" + strings.NewReplacer("'", `'"'"'`, `\`, `'"\\"'`).Replace(s) + "'"
}
