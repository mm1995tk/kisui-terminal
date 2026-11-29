package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/shijimi-editor/core"
)

func TestSpaceMenuPopup(t *testing.T) {
	a := newTestApp(t, "hello\n")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if strings.Contains(a.render(), "ファイルを開く") {
		t.Fatal("menu shown before Space")
	}
	keys(a, "space")
	if !strings.Contains(a.render(), "ファイルを開く") {
		t.Fatal("menu not shown after Space")
	}
	keys(a, "esc")
	if strings.Contains(a.render(), "ファイルを開く") {
		t.Fatal("menu still shown after Esc")
	}
	keys(a, "space", "z")
	if strings.Contains(a.render(), "ファイルを開く") {
		t.Fatal("menu still shown after unassigned key")
	}
}

func TestSpaceMenuFiltersItems(t *testing.T) {
	a := newTestApp(t, "hello\n")

	a.Focus = core.FocusExplorer
	keys(a, "space")
	v := a.render()
	if !strings.Contains(v, "ファイルを開く") || !strings.Contains(v, "LSP") {
		t.Fatal("explorer: want file and buffer commands")
	}
	keys(a, "l")
	if !strings.Contains(a.render(), "名前の変更") {
		t.Fatal("explorer: Space l lacks rename")
	}
	keys(a, "esc")
	a.Focus = core.FocusEditor

	a.CurText().Preview = core.PreviewFull
	keys(a, "space")
	v = a.render()
	if !strings.Contains(v, "ファイルを開く") || strings.Contains(v, "貼り付け") {
		t.Fatal("full preview: want only commands usable there")
	}
	keys(a, "l")
	if v = a.render(); !strings.Contains(v, "診断の一覧") || strings.Contains(v, "名前の変更") {
		t.Fatal("full preview: Space l should keep diagnostics and hide rename")
	}
	keys(a, "esc")
	a.CurText().Preview = core.PreviewOff

	a.CloseTab(true)
	keys(a, "space")
	v = a.render()
	if !strings.Contains(v, "ファイルを開く") || strings.Contains(v, "コピー") || strings.Contains(v, "貼り付け") {
		t.Fatal("no text tab: want text-only commands hidden")
	}
	keys(a, "l")
	if v = a.render(); !strings.Contains(v, "診断の一覧") || strings.Contains(v, "名前の変更") {
		t.Fatal("no text tab: Space l should hide rename")
	}
}
