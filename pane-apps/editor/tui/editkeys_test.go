package tui_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

func TestSpaceMenuPopup(t *testing.T) {
	a := newTestApp(t, "hello\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if strings.Contains(a.render(), "Open file") {
		t.Fatal("menu shown before Space")
	}
	keys(a, "space")
	if !strings.Contains(a.render(), "Open file") {
		t.Fatal("menu not shown after Space")
	}
	keys(a, "esc")
	if strings.Contains(a.render(), "Open file") {
		t.Fatal("menu still shown after Esc")
	}
	keys(a, "space", "z")
	if strings.Contains(a.render(), "Open file") {
		t.Fatal("menu still shown after unassigned key")
	}
}

func TestSpaceMenuFiltersItems(t *testing.T) {
	a := newTestApp(t, "hello\n")

	inside(a).Regions.SetFocus(core.FocusExplorer)
	keys(a, "space")
	v := a.render()
	if !strings.Contains(v, "Open file") || !strings.Contains(v, "LSP") {
		t.Fatal("explorer: want file and buffer commands")
	}
	keys(a, "l")
	if !strings.Contains(a.render(), "Rename") {
		t.Fatal("explorer: Space l lacks rename")
	}
	keys(a, "esc")
	inside(a).Regions.SetFocus(core.FocusEditor)

	a.core.Facts().Cur.Text().Preview().Restore(core.PreviewFull)
	keys(a, "space")
	v = a.render()
	if !strings.Contains(v, "Open file") || strings.Contains(v, "Paste") {
		t.Fatal("full preview: want only commands usable there")
	}
	keys(a, "l")
	if v = a.render(); !strings.Contains(v, "Diagnostics") || strings.Contains(v, "Rename") {
		t.Fatal("full preview: Space l should keep diagnostics and hide rename")
	}
	keys(a, "esc")
	a.core.Facts().Cur.Text().Preview().Restore(core.PreviewOff)

	a.core.Closing().Close(true)
	keys(a, "space")
	v = a.render()
	if !strings.Contains(v, "Open file") || strings.Contains(v, "Copy") || strings.Contains(v, "Paste") {
		t.Fatal("no text tab: want text-only commands hidden")
	}
	keys(a, "l")
	if v = a.render(); !strings.Contains(v, "Diagnostics") || strings.Contains(v, "Rename") {
		t.Fatal("no text tab: Space l should hide rename")
	}
}
