package regions

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
)

// The `?` list closes when the keys leave the place it belongs to.
func TestHelpClosesWithTheFocus(t *testing.T) {
	s := Start(FocusExplorer)
	s.OpenHelp(AreaTree)
	if s.SetFocus(FocusExplorer); s.Help() != AreaTree {
		t.Error("closed though the keys stayed")
	}
	if s.SetFocus(FocusEditor); s.Help() != AreaNone || s.Focus() != FocusEditor {
		t.Errorf("list %v, focus %v", s.Help(), s.Focus())
	}
}

func TestResize(t *testing.T) {
	size := func(screenH, textCols int) frame.Sizes {
		return frame.Sizes{ScreenW: 80, ScreenH: screenH, EditRows: 20, EditorCols: 50, TextCols: textCols, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0}
	}
	var s State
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
		var s State
		s.StartResize()
		if s.ResizeKey(key) != ends || s.Layout().ResizeMode == ends {
			t.Errorf("%s: resize mode %v", key, s.Layout().ResizeMode)
		}
	}
}
