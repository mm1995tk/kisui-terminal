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

// The note rows count in the scroll: the last line can still reach the
// bottom row.
func TestMaxScrollUnder(t *testing.T) {
	none := Bubble{After: 0, Rows: 0}
	notes := Under{Notes: map[int]string{97: "x", 99: "y"}, Bubble: none}
	if got := notes.MaxScroll(100, 10); got != 92 {
		t.Errorf("max scroll = %d, want 92", got)
	}
	if got := (Under{Notes: nil, Bubble: none}).MaxScroll(100, 10); got != 90 {
		t.Errorf("max scroll without notes = %d", got)
	}
	if got := (Under{Notes: map[int]string{0: "x"}, Bubble: none}).MaxScroll(1, 1); got != 0 {
		t.Errorf("max scroll of one line = %d", got)
	}
}
