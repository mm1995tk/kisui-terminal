package palette

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
)

// The rows in view are the last ones up to the selected one, once it is further
// down than the list is long.
func TestInViewKeepsTheSelection(t *testing.T) {
	s := newState()
	labels := make([]string, 30)
	for i := range labels {
		labels[i] = string(rune('a' + i%26))
	}
	s.Pick(msg.S("t"), rowsOf(labels...))
	s.Fit(nil, 40)
	if top, rows, total := s.InView(); top != 0 || len(rows) != MaxItems || total != 30 {
		t.Errorf("at the start: %d rows from %d of %d", len(rows), top, total)
	}
	s.Sel = 20
	top, rows, _ := s.InView()
	if top != 21-MaxItems || len(rows) != MaxItems || rows[MaxItems-1].Label.String() != labels[20] {
		t.Errorf("further down: %d rows from %d", len(rows), top)
	}
	s.Pick(msg.S("t"), nil)
	s.Fit(nil, 40)
	if _, rows, total := s.InView(); len(rows) != 0 || total != 0 {
		t.Errorf("nothing to pick: %d rows of %d", len(rows), total)
	}
}

// A question ends with ":", what is searched or picked with ">".
func TestLabel(t *testing.T) {
	s := newState()
	s.Show(t.TempDir(), ">")
	if got := s.Label(); got != " > " {
		t.Errorf("commands: %q", got)
	}
	s.Pick(msg.S("t"), rowsOf("a"))
	if got := s.Label(); got != " t > " {
		t.Errorf("a list: %q", got)
	}
	s.Ask(msg.S("name\x07"), "x")
	if got := s.Label(); got != " name␇: " {
		t.Errorf("a question: %q", got)
	}
}

func TestMatchedCountsRunes(t *testing.T) {
	it := Item{Label: msg.S("保存as"), Detail: msg.S(""), About: nil, matched: []int{3, 6}, index: 0, at: place{line: 0, col: 0}}
	if got := it.Matched("保存as"); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("got %v, want [1 2]", got)
	}
}

func TestRuneIndexes(t *testing.T) {
	got := runeIndexes("保存as", []int{3, 6, 7})
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Errorf("got %v, want [1 2 3]", got)
	}
	if runeIndexes("abc", nil) != nil {
		t.Error("no offsets must give nil")
	}
}
