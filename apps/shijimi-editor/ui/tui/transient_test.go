package tui

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/mouse"
)

func TestExplorerClickTransientDoubleKeeps(t *testing.T) {
	a := newTestApp(t, "one\n")
	ps := writeFiles(t, a.core.Root, "b.txt")
	a.core.Explorer.Refresh()
	a.core.Explorer.Reveal(ps[0])
	l := a.layout()
	y := l.top + 1 + a.core.Explorer.Sel - a.core.Explorer.Scroll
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
	if len(a.core.Tabs.All()) != 2 || !a.core.Tabs.All()[1].Transient || a.core.Focus != core.FocusExplorer {
		t.Fatalf("click: tabs = %d focus = %v", len(a.core.Tabs.All()), a.core.Focus)
	}
	click()
	if len(a.core.Tabs.All()) != 2 || a.core.Tabs.All()[1].Transient || a.core.Focus != core.FocusEditor {
		t.Fatalf("double click: tabs = %d focus = %v", len(a.core.Tabs.All()), a.core.Focus)
	}
}
