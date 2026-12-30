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
		inside(a).Regions.SetFocus(core.FocusEditor)
		inside(a).EditKeys.StartInsert()
		a.Update(ctrlSpace)
		if a.areas.showTerm || inside(a).Regions.Focus() != core.FocusEditor {
			t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.areas.showTerm, inside(a).Regions.Focus())
		}
	})

	t.Run("normal mode does not toggle the terminal", func(t *testing.T) {
		a := newTestApp(t, "hello")
		inside(a).Regions.SetFocus(core.FocusEditor)
		inside(a).EditKeys.BackToNormal()
		a.Update(ctrlSpace)
		if a.areas.showTerm || inside(a).Regions.Focus() != core.FocusEditor {
			t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.areas.showTerm, inside(a).Regions.Focus())
		}
	})
}

func TestCtrlSpaceWithoutTextTabDoesNothing(t *testing.T) {
	a := newTestApp(t, "hello")
	inside(a).Desk.CloseAllBut(nil)
	inside(a).Regions.SetFocus(core.FocusEditor)
	a.Update(core.Key{
		Code:        KeySpace,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if a.areas.showTerm || inside(a).Regions.Focus() != core.FocusEditor {
		t.Fatalf("showTerm=%v focus=%v, want editor focus without terminal", a.areas.showTerm, inside(a).Regions.Focus())
	}
}
