package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

// The sizes the core reads follow the window and the layout after each message.
func TestSizesFollowMessages(t *testing.T) {
	a := mustNew(t.TempDir(), "")
	same := func(when string) {
		t.Helper()
		l := a.layout()
		if a.core.Sizes().ScreenW != a.w || a.core.Sizes().ScreenH != a.h || a.core.Sizes().EditRows != l.editH ||
			a.core.Sizes().EditorCols != l.fullW {
			t.Fatalf("%s: core has %+v, layout %+v (screen %dx%d)", when, a.core.Sizes(), l, a.w, a.h)
		}
	}
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if a.core.Sizes().ScreenW != 120 || a.core.Sizes().ScreenH != 40 {
		t.Fatalf("screen %dx%d", a.core.Sizes().ScreenW, a.core.Sizes().ScreenH)
	}
	same("after the window size")

	rows, cols := a.core.Sizes().EditRows, a.core.Sizes().EditorCols
	keys(a, "space", "w", "b") // the sidebar
	same("after the sidebar toggled")
	if a.core.Sizes().EditorCols == cols {
		t.Fatal("the editor area did not change width with the sidebar")
	}
	a.Update(core.Key{
		Code:        '`',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}) // the terminal panel
	same("after the terminal toggled")
	if a.core.Sizes().EditRows >= rows {
		t.Fatalf("the terminal panel left %d rows of %d", a.core.Sizes().EditRows, rows)
	}
}
