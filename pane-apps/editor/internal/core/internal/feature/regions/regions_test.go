package regions_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
)

// The `?` list closes when the keys leave the place it belongs to.
func TestHelpClosesWithTheFocus(t *testing.T) {
	s := regions.Start(regions.FocusExplorer)
	s.OpenHelp(regions.AreaTree)
	if s.SetFocus(regions.FocusExplorer); s.Help() != regions.AreaTree {
		t.Error("closed though the keys stayed")
	}
	if s.SetFocus(regions.FocusEditor); s.Help() != regions.AreaNone || s.Focus() != regions.FocusEditor {
		t.Errorf("list %v, focus %v", s.Help(), s.Focus())
	}
}

func TestResize(t *testing.T) {
	size := func(screenH, textCols int) frame.Sizes {
		return frame.Sizes{ScreenW: 80, ScreenH: screenH, EditRows: 20, EditorCols: 50, TextCols: textCols, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0}
	}
	var s regions.State
	for _, c := range []struct {
		name   string
		to     frame.Sizes
		screen bool
	}{
		{name: "the first size", to: size(24, 50), screen: true},
		{name: "only a pane changed", to: size(24, 25), screen: false},
		{name: "the screen changed", to: size(30, 25), screen: true},
	} {
		if got := s.Resize(c.to); got != c.screen || s.Sizes() != c.to {
			t.Errorf("%s: %v, sizes %+v", c.name, got, s.Sizes())
		}
	}
}

func TestResizeKeys(t *testing.T) {
	for key, ends := range map[string]bool{"h": false, "left": false, "=": false, "esc": true, "enter": true, "q": true, "alt+r": true} {
		var s regions.State
		s.StartResize()
		if s.ResizeKey(key) != ends || s.Layout().ResizeMode == ends {
			t.Errorf("%s: resize mode %v", key, s.Layout().ResizeMode)
		}
	}
}

// The file tree has the whole side bar but in diff mode, where the list of changes is below
// it and neither gets smaller than a header and two rows.
func TestSideHeights(t *testing.T) {
	for _, c := range []struct {
		what       string
		screen     int
		share      int
		diff       bool
		band       int
		body, tree int
	}{
		{what: "no diff", screen: 31, share: 40, diff: false, band: 0, body: 30, tree: 30},
		{what: "the share it starts with", screen: 33, share: 0, diff: true, band: 0, body: 30, tree: 21},
		{what: "a notice above", screen: 33, share: 0, diff: true, band: 1, body: 29, tree: 20},
		{what: "a share of the person", screen: 33, share: 40, diff: true, band: 0, body: 30, tree: 12},
		{what: "the border at the top", screen: 33, share: 1, diff: true, band: 0, body: 30, tree: regions.MinSideSectionH},
		{what: "the border at the bottom", screen: 33, share: 100, diff: true, band: 0, body: 30, tree: 30 - regions.MinSideSectionH},
		{what: "a screen of no rows", screen: 0, share: 0, diff: true, band: 1, body: 0, tree: 0},
	} {
		s := regions.Start(regions.FocusEditor)
		sizes, layout := s.Sizes(), s.Layout()
		sizes.ScreenH, layout.ExplorerShare = c.screen, c.share
		s.Resize(sizes)
		s.LaidOut(layout)
		if body, tree := s.SideHeights(c.diff, c.band); body != c.body || tree != c.tree {
			t.Errorf("%s: %d rows and %d of the tree, want %d and %d", c.what, body, tree, c.body, c.tree)
		}
	}
}
