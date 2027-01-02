package tui_test

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The sizes that the core reads follow the window and the layout after each message: they
// are those of what is drawn.
func TestSizesFollowMessages(t *testing.T) {
	a := mustNew(t.TempDir(), "")
	same := func(when string) {
		t.Helper()
		rows, s := frameRows(a), a.sizes()
		cols := ansi.StringWidth(rows[1])
		if s.ScreenW != cols || s.ScreenH != len(rows) {
			t.Fatalf("%s: the core has a screen of %dx%d, drawn is %dx%d", when, s.ScreenW, s.ScreenH, cols, len(rows))
		}
		if side, _, ok := strings.Cut(rows[1], "│"); ok { // the line beside the side bar
			cols -= ansi.StringWidth(side) + 1
		}
		below := len(rows) - 1 // the status line
		if i := slices.IndexFunc(rows, func(r string) bool { return strings.Contains(r, " TERMINAL ") }); i >= 0 {
			below = i - 1 // the border of the terminal panel, over its title
		}
		if s.EditorCols != cols || s.EditRows != below-1 { // less the title row
			t.Fatalf("%s: the core has an editor of %dx%d, drawn is %dx%d:\n%s", when, s.EditorCols, s.EditRows, cols, below-1, strings.Join(rows, "\n"))
		}
	}
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if s := a.sizes(); s.ScreenW != 120 || s.ScreenH != 40 {
		t.Fatalf("screen %dx%d", s.ScreenW, s.ScreenH)
	}
	same("after the window size")
	before := a.sizes()
	keys(a, "space", "w", "b") // the sidebar
	same("after the sidebar toggled")
	if a.sizes().EditorCols == before.EditorCols {
		t.Fatal("the editor area did not change width with the sidebar")
	}
	keys(a, "space", "w", "b")
	a.Update(ctrlKey('`')) // the terminal panel
	t.Cleanup(a.TermClose)
	same("after the terminal toggled")
	if a.sizes().EditRows >= before.EditRows {
		t.Fatalf("the terminal panel left %d rows of %d", a.sizes().EditRows, before.EditRows)
	}
}
