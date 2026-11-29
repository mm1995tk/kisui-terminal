package tui

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
)

func TestCtrlSpaceInEditor(t *testing.T) {
	ctrlSpace := core.Key{Code: KeySpace, Mod: core.ModCtrl}

	t.Run("helix insert keeps editor focus", func(t *testing.T) {
		a := newTestApp(t, "hello")
		a.Focus = core.FocusEditor
		a.Mode = core.ModeInsert
		a.Update(ctrlSpace)
		if a.showTerm || a.Focus != core.FocusEditor {
			t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.showTerm, a.Focus)
		}
	})

	t.Run("helix normal does not toggle the terminal", func(t *testing.T) {
		a := newTestApp(t, "hello")
		a.Focus = core.FocusEditor
		a.Mode = core.ModeNormal
		a.Update(ctrlSpace)
		if a.showTerm || a.Focus != core.FocusEditor {
			t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.showTerm, a.Focus)
		}
	})
}

func TestCtrlSpaceWithoutTextTabDoesNothing(t *testing.T) {
	a := newTestApp(t, "hello")
	a.Tabs = nil
	a.Focus = core.FocusEditor
	a.Update(core.Key{Code: KeySpace, Mod: core.ModCtrl})
	if a.showTerm || a.Focus != core.FocusEditor {
		t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.showTerm, a.Focus)
	}
}
