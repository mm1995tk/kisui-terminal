package tui

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

func TestExplorerClickTransientDoubleKeeps(t *testing.T) {
	a := newTestApp(t, "one\n")
	ps := writeFiles(t, *inside(a).Root, "b.txt")
	inside(a).Explorer.Refresh()
	inside(a).Explorer.Reveal(ps[0])
	l := a.layout()
	y := l.top + 1 + inside(a).Explorer.Sel() - inside(a).Explorer.Scroll()
	click := func() {
		// the adapter counts the presses (App.clicks), not the core
		a.HandleMouse(a.locate(2, y, mouse.Event{
			Action: mouse.Press,
			Button: mouse.Left,
			Clicks: a.clicks(2, y),
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
		}))
		a.HandleMouse(a.locate(2, y, mouse.Event{
			Action: mouse.Release,
			Button: mouse.Left,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}))
	}
	click()
	if len(inside(a).Desk.All()) != 2 || !inside(a).Desk.All()[1].Transient() || inside(a).Regions.Focus() != core.FocusExplorer {
		t.Fatalf("click: tabs = %d focus = %v", len(inside(a).Desk.All()), inside(a).Regions.Focus())
	}
	click()
	if len(inside(a).Desk.All()) != 2 || inside(a).Desk.All()[1].Transient() || inside(a).Regions.Focus() != core.FocusEditor {
		t.Fatalf("double click: tabs = %d focus = %v", len(inside(a).Desk.All()), inside(a).Regions.Focus())
	}
}
