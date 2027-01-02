package input_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/input"
)

func TestCd(t *testing.T) {
	for path, want := range map[string]string{
		"/a b/it's": `'/a b/it'"'"'s'`,
		`/a\`:       `'/a'"\\"''`,
		`/a\'b`:     `'/a'"\\"''"'"'b'`,
	} {
		if got := string(input.Cd(path)); got != "\x05\x15cd -- "+want+"\r" {
			t.Errorf("%s: %q", path, got)
		}
	}
}

// 引用した語は、どのシェルでも元の文字に戻る。
func TestCdQuotesForEveryShell(t *testing.T) {
	for _, shell := range []string{"sh", "bash", "zsh", "fish"} {
		if _, err := exec.LookPath(shell); err != nil {
			continue
		}
		for _, s := range []string{"it's a", `a\`, `a\\b`, `a\'; echo b; '`, `'\''`, "$HOME `id` \"x\" !! *", "日本語"} {
			line, ok := strings.CutPrefix(string(input.Cd(s)), "\x05\x15cd -- ")
			word, end := strings.CutSuffix(line, "\r")
			if !ok || !end {
				t.Fatalf("%q: %q", s, line)
			}
			out, err := exec.CommandContext(t.Context(), shell, "-c", "printf %s "+word).Output()
			if err != nil || string(out) != s {
				t.Errorf("%s: %q became %q (%v)", shell, s, out, err)
			}
		}
	}
}

func TestHasControlChar(t *testing.T) {
	for _, bad := range []string{"a\x15touch ~/pwned\r", "a\x03", "a\x1b[A", "a\x7f", "a\u0085b"} {
		if !input.HasControlChar(bad) {
			t.Errorf("%q must be refused", bad)
		}
	}
	for _, ok := range []string{"/a b/it's", "/日本語/フォルダ"} {
		if input.HasControlChar(ok) {
			t.Errorf("%q must be allowed", ok)
		}
	}
}
