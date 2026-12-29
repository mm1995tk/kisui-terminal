package tui

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

func TestCtrlSpaceInEditor(t *testing.T) {
	ctrlSpace := core.Key{
		Code:        KeySpace,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}

	t.Run("insert mode keeps editor focus", func(t *testing.T) {
		a := newTestApp(t, "hello")
		a.core.Focus = core.FocusEditor
		a.core.EditKeys.Mode = core.ModeInsert
		a.Update(ctrlSpace)
		if a.areas.showTerm || a.core.Focus != core.FocusEditor {
			t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.areas.showTerm, a.core.Focus)
		}
	})

	t.Run("normal mode does not toggle the terminal", func(t *testing.T) {
		a := newTestApp(t, "hello")
		a.core.Focus = core.FocusEditor
		a.core.EditKeys.Mode = core.ModeNormal
		a.Update(ctrlSpace)
		if a.areas.showTerm || a.core.Focus != core.FocusEditor {
			t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.areas.showTerm, a.core.Focus)
		}
	})
}

func TestCtrlSpaceWithoutTextTabDoesNothing(t *testing.T) {
	a := newTestApp(t, "hello")
	a.core.Tabs.CloseAllBut(nil)
	a.core.Focus = core.FocusEditor
	a.Update(core.Key{
		Code:        KeySpace,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if a.areas.showTerm || a.core.Focus != core.FocusEditor {
		t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.areas.showTerm, a.core.Focus)
	}
}
