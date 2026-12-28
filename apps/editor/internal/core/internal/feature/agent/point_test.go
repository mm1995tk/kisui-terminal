package agent

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
)

func TestParseLineRange(t *testing.T) {
	for in, want := range map[string][3]int{
		"35": {34, 34, 1}, "35-37": {34, 36, 1}, " 1-1 ": {0, 0, 1},
		"0": {0, 0, 0}, "3-2": {0, 0, 0}, "a": {0, 0, 0}, "3-": {0, 0, 0}, "": {0, 0, 0},
	} {
		s, e, ok := ParseLineRange(in)
		if ok != (want[2] == 1) || ok && (s != want[0] || e != want[1]) {
			t.Errorf("%q = %d %d %v, want %v", in, s, e, ok, want)
		}
	}
}

func TestPointLinesWrap(t *testing.T) {
	join := func(ls [][]rune) string {
		var out []string
		for _, l := range ls {
			out = append(out, string(l))
		}
		return strings.Join(out, "|")
	}
	for _, c := range []struct {
		text string
		w    int
		want string
	}{
		{text: "one two three", w: 9, want: "one two|three"},
		{text: "one two\nthree", w: 20, want: "one two|three"},
		{text: "aaaa bbbb", w: 4, want: "aaaa|bbbb"},
		// Japanese breaks where the line is full, not at an early space.
		{text: "を付けて Store に渡します。一覧の取得", w: 24, want: "を付けて Store に渡しま|す。一覧の取得"},
		// A line does not start with "、".
		{text: "あいうえ、お", w: 8, want: "あいう|え、お"},
	} {
		if got := join(pointLines(c.text, c.w)); got != c.want {
			t.Errorf("%q in %d = %q, want %q", c.text, c.w, got, c.want)
		}
	}
	p := Pointer{
		Text:   "a b c d e f g h",
		End:    2,
		Path:   "",
		Start:  0,
		Title:  msg.Msg{Key: "", Args: nil},
		Hint:   msg.Msg{Key: "", Args: nil},
		Lit:    false,
		Bubble: false,
		Bare:   false,
	}
	if got := p.Shown(3, 2); strings.Join(got, "|") != "a b|c …" {
		t.Errorf("cut to 2 rows = %q", got)
	}
	if got := p.Shown(3, 9); len(got) != 4 || got[3] != "g h" {
		t.Errorf("not cut = %q", got)
	}
}

func TestPointLinesShowControlCharacters(t *testing.T) {
	text := "hello \x1bP$qm\x1b\\ world\nnext\x07"
	for _, l := range pointLines(text, 80) {
		if strings.ContainsFunc(string(l), func(r rune) bool { return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) }) {
			t.Errorf("a control character is left in %q", string(l))
		}
	}
	if got := pointLines(text, 80); len(got) != 2 || string(got[0]) != "hello ␛P$qm␛\\ world" {
		t.Errorf("lines = %q", got)
	}
}
