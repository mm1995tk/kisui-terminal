package palette_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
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
	if top, rows, total := s.InView(); top != 0 || len(rows) != palette.MaxItems || total != 30 {
		t.Errorf("at the start: %d rows from %d of %d", len(rows), top, total)
	}
	for range 20 {
		s.Take(key(keys.KeyDown, 0), nil)
	}
	top, rows, _ := s.InView()
	if top != 21-palette.MaxItems || len(rows) != palette.MaxItems || rows[palette.MaxItems-1].Label.String() != labels[20] {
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
	for typed, want := range map[string][]int{"存a": {1, 2}, "存as": {1, 2, 3}, "保": {0}, "": nil} {
		s := newState()
		s.Pick(msg.S("t"), rowsOf("保存as"))
		s.Take(keys.Paste{Content: typed}, nil)
		_, rows, _ := s.InView()
		if len(rows) != 1 {
			t.Fatalf("%q: %d rows", typed, len(rows))
		}
		if got := rows[0].Matched("保存as"); !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", typed, got, want)
		}
	}
}
