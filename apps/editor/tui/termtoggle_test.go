package tui

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

func TestTerminalToggleKeys(t *testing.T) {
	ctrlBacktick := core.Key{
		Code:        '`',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	ctrlJ := core.Key{
		Code:        'j',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}

	a := newTestApp(t, "hello")
	inside(a).Regions.SetFocus(core.FocusEditor)
	inside(a).EditKeys.BackToNormal()
	a.Update(ctrlBacktick)
	if !a.areas.showTerm || inside(a).Regions.Focus() != core.FocusTerminal {
		t.Fatalf("ctrl+` from editor: showTerm=%v focus=%v, want terminal", a.areas.showTerm, inside(a).Regions.Focus())
	}

	// Shift+Enter arrives as ctrl+j from terminals that send LF; it belongs
	// to the shell.
	a.Update(ctrlJ)
	if !a.areas.showTerm || inside(a).Regions.Focus() != core.FocusTerminal {
		t.Fatalf("ctrl+j in terminal: showTerm=%v focus=%v, want terminal kept", a.areas.showTerm, inside(a).Regions.Focus())
	}

	a.Update(ctrlBacktick)
	if a.areas.showTerm || inside(a).Regions.Focus() == core.FocusTerminal {
		t.Fatalf("ctrl+` in terminal: showTerm=%v focus=%v, want closed", a.areas.showTerm, inside(a).Regions.Focus())
	}

	a.Update(ctrlJ)
	// Ctrl+J from the editor is not a shortcut any more (Space t toggles it).
	if a.areas.showTerm || inside(a).Regions.Focus() == core.FocusTerminal {
		t.Fatalf("ctrl+j from editor: showTerm=%v focus=%v, want nothing", a.areas.showTerm, inside(a).Regions.Focus())
	}
}

// The shortcuts that skip Space are only Ctrl+S, Ctrl+Q and Ctrl+`. The others
// that used to open something do nothing now (the same operations are in the
// Space tree).
func TestRemovedShortcutsDoNothing(t *testing.T) {
	ctrl := func(r rune) core.Key {
		return core.Key{
			Code:        r,
			Mod:         core.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}
	}
	removed := []core.Key{ctrl('p'), ctrl('b'), ctrl('e'), ctrl('j'), ctrl('g'), ctrl('n'), ctrl('w'),
		ctrl('k'), ctrl('1'), ctrl('2'), ctrl('\\'), {
			Code:        KeyTab,
			Mod:         core.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}, {
			Code:        KeyF1,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		},
		{
			Code:        'a',
			Mod:         core.ModAlt,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}, {
			Code:        'i',
			Mod:         core.ModAlt,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}, {
			Code:        'r',
			Mod:         core.ModAlt,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}}
	for _, k := range removed {
		a := newTestApp(t, "hello")
		inside(a).Regions.SetFocus(core.FocusEditor)
		inside(a).EditKeys.BackToNormal()
		a.Update(k)
		if inside(a).Pal.Open() || a.areas.showTerm || inside(a).Desk.Diff().On() || inside(a).Desk.IsSplit() || len(inside(a).Desk.All()) != 1 || inside(a).Regions.Focus() != core.FocusEditor || a.areas.resizeMode {
			t.Fatalf("%s did something", k)
		}
	}
}
