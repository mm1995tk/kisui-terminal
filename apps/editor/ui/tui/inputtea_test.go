package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

func TestKeyRoundTripsThroughTea(t *testing.T) {
	for _, m := range []tea.KeyPressMsg{
		{Code: 'a', Text: "a"},
		{Code: 's', Mod: tea.ModCtrl},
		{Code: tea.KeyEnter},
		{Code: tea.KeyTab, Mod: tea.ModShift},
		{Code: 'd', Mod: tea.ModCtrl | tea.ModAlt, IsRepeat: true},
		{Code: tea.KeyF5},
		{Code: 'a', ShiftedCode: 'A', Text: "A", Mod: tea.ModShift},
	} {
		k := keyFromTea(m)
		if got := keyToTea(k); got != m {
			t.Errorf("round trip of %v gave %v", m, got)
		}
		if k.String() != m.String() {
			t.Errorf("Key.String() = %q, want %q", k.String(), m.String())
		}
	}
}

func TestMouseFromTea(t *testing.T) {
	a := newTestApp(t, "hello\n")
	l := a.layout()
	m := a.mouseFromTea(tea.MouseClickMsg{X: l.rightX + 4, Y: l.editY + 2, Button: tea.MouseLeft, Mod: tea.ModShift})
	if m.Region != mouse.RegionEditor || m.Col != 4 || m.Row != l.editY+2-l.top || m.Button != mouse.Left || m.Action != mouse.Press || !m.Shift {
		t.Errorf("click in the editor: %+v", m)
	}
	m = a.mouseFromTea(tea.MouseWheelMsg{X: 1, Y: l.top + 1, Button: tea.MouseWheelDown})
	if m.Region != mouse.RegionExplorer || m.Button != mouse.WheelDown {
		t.Errorf("wheel over the tree: %+v", m)
	}
	if m = a.mouseFromTea(tea.MouseReleaseMsg{X: 1, Y: l.top + 1}); m.Action != mouse.Release {
		t.Errorf("release: %+v", m)
	}
}

func TestHitTestRegions(t *testing.T) {
	a := newTestApp(t, "hello\n")
	a.areas.showTerm = true
	a.pushLayout()
	l := a.layout()
	for _, c := range []struct {
		name     string
		x, y     int
		region   mouse.Region
		row, col int
	}{
		{name: "tree", x: 2, y: l.top + 3, region: mouse.RegionExplorer, row: 3, col: 2},
		{name: "editor title", x: l.rightX + 1, y: l.top, region: mouse.RegionEditor, row: 0, col: 1},
		{name: "editor text", x: l.rightX + 5, y: l.editY + 1, region: mouse.RegionEditor, row: l.editY - l.top + 1, col: 5},
		{name: "terminal body", x: l.fullX + 3, y: l.panelY + 2, region: mouse.RegionTerminal, row: 0, col: 3},
		{name: "separator", x: l.sideW, y: l.top + 1, region: mouse.RegionNone, row: 0, col: 0},
		{name: "status line", x: 3, y: l.statusY, region: mouse.RegionNone, row: 0, col: 0},
	} {
		r, row, col := a.hitTest(l, c.x, c.y)
		if r != c.region || (r != mouse.RegionNone && (row != c.row || col != c.col)) {
			t.Errorf("%s: got %v (%d, %d), want %v (%d, %d)", c.name, r, row, col, c.region, c.row, c.col)
		}
	}
}

// A drag keeps the region the press was in, with Row and Col counted from its
// corner, however far the pointer goes.
func TestMouseCaptureKeepsRegion(t *testing.T) {
	a := newTestApp(t, "hello\n")
	l := a.layout()
	press := a.locate(l.rightX+2, l.editY, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	})
	if press.Region != mouse.RegionEditor {
		t.Fatalf("press: %+v", press)
	}
	drag := a.locate(1, l.top+5, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	})
	if drag.Region != mouse.RegionEditor || drag.Col != 1-l.rightX {
		t.Errorf("drag over the tree: %+v", drag)
	}
	rel := a.locate(1, l.top+5, mouse.Event{
		Action: mouse.Release,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	})
	if rel.Region != mouse.RegionEditor || a.ptr.capture != mouse.RegionNone {
		t.Errorf("release: %+v, capture %v", rel, a.ptr.capture)
	}
	if m := a.locate(1, l.top+5, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.None,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}); m.Region != mouse.RegionExplorer {
		t.Errorf("motion with no button after the release: %+v", m)
	}
}

func TestHitTestOtherPane(t *testing.T) {
	a, _ := splitApp(t)
	l := a.layout()
	r, row, col := a.hitTest(l, l.otherX+3, l.editY+1)
	if r != mouse.RegionOther || col != 3 || row != l.editY-l.top+1 {
		t.Errorf("other pane: %v (%d, %d)", r, row, col)
	}
	// A press there focuses the pane; the position inside it is kept.
	a.Update(a.locate(l.otherX+3, l.editY+1, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if inside(a).Desk.PaneSide() == 1 || a.ptr.capture != mouse.RegionEditor {
		t.Errorf("pane %d, capture %v", inside(a).Desk.PaneSide(), a.ptr.capture)
	}
}

func TestClicksCountedByTheAdapter(t *testing.T) {
	a := newTestApp(t, "x\n")
	if n := a.clicks(3, 4); n != 1 {
		t.Fatalf("first press = %d", n)
	}
	if n := a.clicks(3, 4); n != 2 {
		t.Fatalf("second press = %d", n)
	}
	if n := a.clicks(3, 4); n != 1 {
		t.Fatalf("third press starts over, got %d", n)
	}
	if n := a.clicks(5, 4); n != 1 {
		t.Fatalf("another cell = %d", n)
	}
}

// screenCell undoes locate for every cell, in every region, so the core can
// work without the screen cell in a Mouse.
func TestScreenCellInvertsLocate(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	for y := range a.h {
		for x := range a.w {
			m := a.locate(x, y, mouse.Event{
				Action: mouse.Motion,
				Region: 0,
				Row:    0,
				Col:    0,
				Button: 0,
				Shift:  false,
				Alt:    false,
				Ctrl:   false,
				Clicks: 0,
			})
			if gx, gy := a.screenCell(l, m); gx != x || gy != y {
				t.Fatalf("(%d,%d) -> %+v -> (%d,%d)", x, y, m, gx, gy)
			}
		}
	}
}

// A double click in the editor selects the word under the pointer, the range
// of `miw`; a single click selects nothing.
func TestDoubleClickSelectsWord(t *testing.T) {
	a := newTestApp(t, "foo.bar baz\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+5, l.editY // on "bar"
	click := func() {
		a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		a.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	}
	click()
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "" {
		t.Fatalf("a single click selected %q", got)
	}
	click()
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "bar" {
		t.Errorf("a double click selected %q, want %q", got, "bar")
	}
}

// In the gutter, and below the last line, a double click selects nothing.
func TestDoubleClickOutsideTextSelectsNothing(t *testing.T) {
	a := newTestApp(t, "foo bar\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	for _, c := range []struct{ x, y int }{
		{x: l.rightX, y: l.editY}, // the gutter
		{x: l.rightX + core.GutterWidth(a.core.Facts().Cur.Text().Buf) + 1, y: l.editY + 5}, // below the last line
	} {
		for range 2 {
			a.Update(tea.MouseClickMsg{X: c.x, Y: c.y, Button: tea.MouseLeft})
			a.Update(tea.MouseReleaseMsg{X: c.x, Y: c.y, Button: tea.MouseLeft})
		}
		if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "" {
			t.Errorf("(%d,%d) selected %q", c.x, c.y, got)
		}
	}
}

// Below the end of a file whose last line has words (no newline at its end),
// a double click selects nothing either.
func TestDoubleClickBelowTheLastWordsSelectsNothing(t *testing.T) {
	a := newTestApp(t, "foo bar")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+1, l.editY+5
	for range 2 {
		a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		a.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	}
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "" {
		t.Errorf("selected %q", got)
	}
}

// A terminal that says which button a drag holds (as kisui-terminal does)
// reports motion with no button once the button is up. If the release of a
// double click went missing, that motion ends the drag: the pointer does not
// go on selecting with no button held.
func TestMotionWithNoButtonEndsALostDrag(t *testing.T) {
	a := newTestApp(t, "foo.bar baz\nsecond line here\nthird\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+5, l.editY // on "bar"
	a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	a.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	a.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft}) // held, not moved
	want := a.core.Facts().Cur.Text().Buf.SelectedText()
	// the release is lost
	a.Update(tea.MouseMotionMsg{X: x + 3, Y: y + 1})
	if a.ptr.dragging {
		t.Fatal("motion with no button did not end the drag")
	}
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != want {
		t.Errorf("selected %q after the button was up, want %q", got, want)
	}
}

// A terminal that never says which button a drag holds reports a drag as
// motion with no button; there, that motion still drags.
func TestMotionWithNoButtonDragsWhereTheTerminalNeverSaysTheButton(t *testing.T) {
	a := newTestApp(t, "foo.bar baz\nsecond line here\nthird\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf), l.editY
	a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	a.Update(tea.MouseMotionMsg{X: x + 2, Y: y})
	a.Update(tea.MouseReleaseMsg{X: x + 2, Y: y, Button: tea.MouseLeft})
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "foo" {
		t.Errorf("selected %q, want %q", got, "foo")
	}
}

// The line that a drag started on can be deleted while the button is held; the
// drag then goes on inside the text that is left.
func TestDragGoesOnInATextGotShorter(t *testing.T) {
	a := newTestApp(t, "a long first line\nb\nc\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	l := a.layout()
	x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+12, l.editY
	a.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	keys(a, "x", "d")
	if got := a.core.Facts().Cur.Text().Buf.Text(); got != "b\nc\n" {
		t.Fatalf("setup: the text is %q", got)
	}
	a.Update(tea.MouseMotionMsg{X: x, Y: y + 1, Button: tea.MouseLeft})
	a.render()
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != "\nc" {
		t.Errorf("selected %q", got)
	}
}
