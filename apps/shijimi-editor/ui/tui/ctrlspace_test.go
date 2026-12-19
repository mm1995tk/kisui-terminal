package tui

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
)

func TestCtrlSpaceInEditor(t *testing.T) {
	ctrlSpace := input.Key{Code: KeySpace, Mod: input.ModCtrl}

	t.Run("helix insert keeps editor focus", func(t *testing.T) {
		a := newTestApp(t, "hello")
		a.core.Focus = core.FocusEditor
		a.core.Mode = core.ModeInsert
		a.Update(ctrlSpace)
		if a.showTerm || a.core.Focus != core.FocusEditor {
			t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.showTerm, a.core.Focus)
		}
	})

	t.Run("helix normal does not toggle the terminal", func(t *testing.T) {
		a := newTestApp(t, "hello")
		a.core.Focus = core.FocusEditor
		a.core.Mode = core.ModeNormal
		a.Update(ctrlSpace)
		if a.showTerm || a.core.Focus != core.FocusEditor {
			t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.showTerm, a.core.Focus)
		}
	})
}

func TestCtrlSpaceWithoutTextTabDoesNothing(t *testing.T) {
	a := newTestApp(t, "hello")
	a.core.Tabs = nil
	a.core.Focus = core.FocusEditor
	a.Update(input.Key{Code: KeySpace, Mod: input.ModCtrl})
	if a.showTerm || a.core.Focus != core.FocusEditor {
		t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.showTerm, a.core.Focus)
	}
}
