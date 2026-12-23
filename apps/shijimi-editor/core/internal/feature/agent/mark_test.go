package agent

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// A file that got shorter between the check of the line and the read the
// mark is made from refuses the mark.
func TestNewMarkOnAFileThatGotShorter(t *testing.T) {
	if _, m := NewMark(Pointer{
		Path:   "/f",
		Start:  5,
		End:    0,
		Text:   "",
		Title:  msg.Msg{Key: "", Args: nil},
		Hint:   msg.Msg{Key: "", Args: nil},
		Lit:    false,
		Bubble: false,
		Bare:   false,
	}, "f", [][]rune{[]rune("a"), []rune("b")}, "x"); m.Key != "ctl.point.outside" {
		t.Errorf("answer = %v", m)
	}
}

func TestPlaceMarkFollowsTheText(t *testing.T) {
	lines := func(s ...string) [][]rune {
		var out [][]rune
		for _, l := range s {
			out = append(out, []rune(l))
		}
		return out
	}
	m := LineMark{
		Line: 2,
		Text: "c",
		ID:   "",
		Path: "",
		Note: "",
	}
	for _, c := range []struct {
		lines [][]rune
		want  int
	}{
		{lines: lines("a", "b", "c", "d"), want: 2},           // still there
		{lines: lines("x", "a", "b", "c", "d"), want: 3},      // moved down
		{lines: lines("b", "c", "d"), want: 1},                // moved up
		{lines: lines("c", "a", "b", "z", "y", "c"), want: 0}, // the nearer of two
		{lines: lines("a", "b", "z", "d"), want: 2},           // gone: its own line
		{lines: lines("a"), want: 0},                          // gone and past the end
	} {
		if got := PlaceMark(m, c.lines); got != c.want {
			t.Errorf("%q: %d, want %d", c.lines, got, c.want)
		}
	}
}
