package input_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/input"
)

func press(t *testing.T, name string, app bool) (string, error) {
	t.Helper()
	k, err := input.NewKeys([]string{name})
	if err != nil {
		return "", err
	}
	return string(slices.Concat(k.Chunks(app)...)), nil
}

func TestKeys(t *testing.T) {
	for _, c := range []struct {
		name string
		app  bool
		want string
	}{
		{"esc", false, "\x1b"},
		{"Escape", false, "\x1b"},
		{"ctrl+c", false, "\x03"},
		{"CTRL+A", false, "\x01"},
		{"enter", false, "\r"},
		{"up", false, "\x1b[A"},
		{"up", true, "\x1bOA"},
		{"home", true, "\x1bOH"},
		{"shift+tab", false, "\x1b[Z"},
		{"esc", true, "\x1b"},
		{"f5", false, "\x1b[15~"},
		{"ctrl+z", false, "\x1a"},
	} {
		if got, err := press(t, c.name, c.app); err != nil || got != c.want {
			t.Errorf("%q (%v) = %q %v, want %q", c.name, c.app, got, err, c.want)
		}
	}
	for _, bad := range []string{"", "ctrl+", "ctrl+1", "ctrl+ab", "alt+x", "f13"} {
		if _, err := press(t, bad, false); !errors.Is(err, input.ErrUnknownKey) {
			t.Errorf("%q must be unknown: %v", bad, err)
		}
	}
}

// 押し終えるまでの時間が kisui の待ち時間に収まるよう、キーの数に上限を置く。
func TestMaxKeysFitsTimeout(t *testing.T) {
	if d := time.Duration(input.MaxKeys) * input.Gap; d > panecmd.Timeout/2 {
		t.Fatalf("%d keys take %v, too close to the timeout of kisui (%v)", input.MaxKeys, d, panecmd.Timeout)
	}
}

// 一覧にあるキーは、どれも押せる。kisui pane keys の使い方（en・ja）と SKILL.md にも同じ一覧を書いている。
func TestKnownKeys(t *testing.T) {
	known := input.KnownKeys()
	for k := range strings.SplitSeq(known, ", ") {
		names := []string{k}
		if first, last, ok := strings.Cut(k, "-"); ok {
			names = []string{first, last}
		}
		for _, n := range names {
			if _, err := press(t, n, false); err != nil {
				t.Errorf("the list has %q: %v", n, err)
			}
		}
	}
	for _, lang := range []dict.Lang{dict.En, dict.Ja} {
		dict.SetLang(lang)
		if u := dict.Current().PaneKeysUsage(); !strings.Contains(u, known) {
			t.Errorf("the usage (%s) does not list the known keys: %s", lang, u)
		}
	}
	dict.SetLang(dict.Default)
}

// 文字は、改行を Enter にして打ち、最後に Enter を押す。貼り付けなら囲む。
func TestText(t *testing.T) {
	for _, c := range []struct {
		text  string
		paste bool
		want  []string
	}{
		{"", false, []string{"\r"}},
		{"", true, []string{"\r"}},
		{"a\r\nb\n\tc", false, []string{"a\rb\r\tc", "\r"}},
		{"a\nb", true, []string{"\x1b[200~a\rb\x1b[201~", "\r"}},
	} {
		typed, err := input.NewText(c.text)
		if err != nil {
			t.Errorf("%q: %v", c.text, err)
			continue
		}
		var got []string
		for _, b := range typed.Chunks(c.paste) {
			got = append(got, string(b))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q (paste %v) = %q, want %q", c.text, c.paste, got, c.want)
		}
	}
}
