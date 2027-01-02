package tui_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

func TestExplorerClickTransientDoubleKeeps(t *testing.T) {
	a := newTestApp(t, "one\n")
	ps := writeFiles(t, *inside(a).Root, "b.txt")
	inside(a).Explorer.Refresh()
	inside(a).Explorer.Reveal(ps[0])
	l := a.layout()
	y := l.top + 1 + inside(a).Explorer.Sel() - inside(a).Explorer.Scroll()
	a.click(2, y)
	if len(inside(a).Desk.All()) != 2 || !inside(a).Desk.All()[1].Transient() || inside(a).Regions.Focus() != core.FocusExplorer {
		t.Fatalf("click: tabs = %d focus = %v", len(inside(a).Desk.All()), inside(a).Regions.Focus())
	}
	a.click(2, y)
	if len(inside(a).Desk.All()) != 2 || inside(a).Desk.All()[1].Transient() || inside(a).Regions.Focus() != core.FocusEditor {
		t.Fatalf("double click: tabs = %d focus = %v", len(inside(a).Desk.All()), inside(a).Regions.Focus())
	}
}
