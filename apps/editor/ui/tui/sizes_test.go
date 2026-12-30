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
		if inside(a).Regions.Sizes().ScreenW != a.w || inside(a).Regions.Sizes().ScreenH != a.h || inside(a).Regions.Sizes().EditRows != l.editH ||
			inside(a).Regions.Sizes().EditorCols != l.fullW {
			t.Fatalf("%s: core has %+v, layout %+v (screen %dx%d)", when, inside(a).Regions.Sizes(), l, a.w, a.h)
		}
	}
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if inside(a).Regions.Sizes().ScreenW != 120 || inside(a).Regions.Sizes().ScreenH != 40 {
		t.Fatalf("screen %dx%d", inside(a).Regions.Sizes().ScreenW, inside(a).Regions.Sizes().ScreenH)
	}
	same("after the window size")

	rows, cols := inside(a).Regions.Sizes().EditRows, inside(a).Regions.Sizes().EditorCols
	keys(a, "space", "w", "b") // the sidebar
	same("after the sidebar toggled")
	if inside(a).Regions.Sizes().EditorCols == cols {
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
	if inside(a).Regions.Sizes().EditRows >= rows {
		t.Fatalf("the terminal panel left %d rows of %d", inside(a).Regions.Sizes().EditRows, rows)
	}
}
