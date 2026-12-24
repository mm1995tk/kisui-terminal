package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/draw"
)

// Full-width characters take two cells and a tab goes to the next tab stop.
// A combining character takes a cell of its own (the width core.RuneWidth gives, which both
// the draw and the mouse use, so the two agree). The pane keeps whole runes; the
// drawing side lays them out.
func TestPaneWideAndCombining(t *testing.T) {
	line := []rune("世é\tx")
	for _, c := range []struct{ col, vis int }{{col: 0, vis: 0}, {col: 1, vis: 2}, {col: 2, vis: 3}, {col: 3, vis: 4}, {col: 4, vis: 8}, {col: 5, vis: 9}} {
		if got := core.VisualCol(line, c.col); got != c.vis {
			t.Errorf("VisualCol(%d) = %d, want %d", c.col, got, c.vis)
		}
	}
	tb := paneTab(string(line))
	rows := draw.RenderEditor(tb, 30, 1, core.EditorOpts{
		IndentGuides: false,
		Focused:      false,
		Query:        "",
		CursorColor:  "",
		Relative:     false,
		GutterMark:   nil,
	})
	if got := strings.TrimRight(string([]rune(ansi.Strip(rows[0]))[core.GutterWidth(tb.Buf):]), " "); got != "世é    x" {
		t.Errorf("drawn = %q", got)
	}
}

func TestMouseClickOnWideLine(t *testing.T) {
	a := newTestApp(t, "a世éb\n")
	l := a.layout()
	gw := core.GutterWidth(a.core.CurText().Buf)
	// 世 occupies the text cells 1 and 2; a click on the cell after it puts the cursor after it
	a.mouseToCursor(l, l.editY-l.top, gw+3, false)
	if got := a.core.CurText().Buf.Cur; got != (core.Pos{Row: 0, Col: 2}) {
		t.Errorf("cursor = %+v, want col 2", got)
	}
	a.mouseToCursor(l, l.editY-l.top, gw+1, false)
	if got := a.core.CurText().Buf.Cur; got != (core.Pos{Row: 0, Col: 1}) {
		t.Errorf("cursor = %+v, want col 1", got)
	}
}

func TestMouseDragIncludesCharUnderPointer(t *testing.T) {
	a := newTestApp(t, "abcdef\nxy世zw\n")
	l := a.layout()
	b := a.core.CurText().Buf
	gw := core.GutterWidth(b)
	row := l.editY - l.top
	click := func(r, c int) { a.mouseToCursor(l, row+r, gw+c, false) }
	drag := func(r, c int) { a.mouseToCursor(l, row+r, gw+c, true) }
	sel := func() string { return b.SelectedText() }

	// rightward: the character under the pointer is selected
	click(0, 1)
	drag(0, 3)
	if got := sel(); got != "bcd" {
		t.Errorf("right drag = %q, want bcd", got)
	}
	// leftward: the character the drag started on is selected too
	click(0, 3)
	drag(0, 1)
	if got := sel(); got != "bcd" {
		t.Errorf("left drag = %q, want bcd", got)
	}
	// downward onto a wide character, on either of its two cells
	for _, c := range []int{2, 3} {
		click(0, 1)
		drag(1, c)
		if got := sel(); got != "bcdef\nxy世" {
			t.Errorf("drag onto wide char at cell %d = %q", c, got)
		}
	}
	// past the end of the line stays at the end
	click(0, 4)
	drag(0, 20)
	if got := sel(); got != "ef" {
		t.Errorf("drag past end = %q, want ef", got)
	}
}
