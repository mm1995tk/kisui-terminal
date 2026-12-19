package tui

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
)

func TestTerminalToggleKeys(t *testing.T) {
	ctrlBacktick := input.Key{Code: '`', Mod: input.ModCtrl}
	ctrlJ := input.Key{Code: 'j', Mod: input.ModCtrl}

	a := newTestApp(t, "hello")
	a.core.Focus = core.FocusEditor
	a.core.Mode = core.ModeNormal
	a.Update(ctrlBacktick)
	if !a.showTerm || a.core.Focus != core.FocusTerminal {
		t.Fatalf("ctrl+` from editor: showTerm=%v focus=%v, want terminal", a.showTerm, a.core.Focus)
	}

	// Shift+Enter arrives as ctrl+j from terminals that send LF; it belongs
	// to the shell.
	a.Update(ctrlJ)
	if !a.showTerm || a.core.Focus != core.FocusTerminal {
		t.Fatalf("ctrl+j in terminal: showTerm=%v focus=%v, want terminal kept", a.showTerm, a.core.Focus)
	}

	a.Update(ctrlBacktick)
	if a.showTerm || a.core.Focus == core.FocusTerminal {
		t.Fatalf("ctrl+` in terminal: showTerm=%v focus=%v, want closed", a.showTerm, a.core.Focus)
	}

	a.Update(ctrlJ)
	// Ctrl+J from the editor is not a shortcut any more (Space t toggles it).
	if a.showTerm || a.core.Focus == core.FocusTerminal {
		t.Fatalf("ctrl+j from editor: showTerm=%v focus=%v, want nothing", a.showTerm, a.core.Focus)
	}
}

// The shortcuts that skip Space are only Ctrl+S, Ctrl+Q and Ctrl+`. The others
// that used to open something do nothing now (the same operations are in the
// Space tree).
func TestRemovedShortcutsDoNothing(t *testing.T) {
	ctrl := func(r rune) input.Key { return input.Key{Code: r, Mod: input.ModCtrl} }
	removed := []input.Key{ctrl('p'), ctrl('b'), ctrl('e'), ctrl('j'), ctrl('g'), ctrl('n'), ctrl('w'),
		ctrl('k'), ctrl('1'), ctrl('2'), ctrl('\\'), {Code: KeyTab, Mod: input.ModCtrl}, {Code: KeyF1},
		{Code: 'a', Mod: input.ModAlt}, {Code: 'i', Mod: input.ModAlt}, {Code: 'r', Mod: input.ModAlt}}
	for _, k := range removed {
		a := newTestApp(t, "hello")
		a.core.Focus = core.FocusEditor
		a.core.Mode = core.ModeNormal
		a.Update(k)
		if a.core.Pal.Open || a.showTerm || a.core.Gd.On || a.core.Split || len(a.core.Tabs) != 1 || a.core.Focus != core.FocusEditor || a.resizeMode {
			t.Fatalf("%s did something", k)
		}
	}
}
