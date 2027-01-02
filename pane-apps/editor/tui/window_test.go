package tui_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui"
)

func TestSplitShowsTwoFiles(t *testing.T) {
	a, ps := splitApp(t)
	if !inside(a).Desk.IsSplit() || inside(a).Desk.PaneSide() != 1 {
		t.Fatalf("split=%v pane=%d", inside(a).Desk.IsSplit(), inside(a).Desk.PaneSide())
	}
	if inside(a).Desk.OtherTab() == nil || inside(a).Desk.OtherTab().Path() != inside(a).Desk.All()[0].Path() || a.core.Facts().Cur.Tab.Path() != ps[0] {
		t.Fatalf("other=%v cur=%v", inside(a).Desk.OtherTab(), a.core.Facts().Cur.Tab)
	}
	out := ansi.Strip(a.render())
	for _, want := range []string{"a.txt", "b.txt"} {
		if !strings.Contains(out, want) {
			t.Fatalf("title %q missing:\n%s", want, out)
		}
	}
	l := a.layout()
	for _, row := range cut(a.render(), l.fullX, l.top, l.fullW, l.editY+l.editH-l.top) {
		if got := ansi.Strip(ansi.Cut(row, l.otherW, l.otherW+1)); got != "│" {
			t.Fatalf("between the panes is %q in %q", got, ansi.Strip(row))
		}
	}
	if d := l.otherW - l.rightW; d < -1 || d > 1 || l.otherX >= l.rightX {
		t.Fatalf("the panes are not halves: %+v", l)
	}
	for row := range strings.SplitSeq(a.render(), "\n") {
		if w := ansi.StringWidth(row); w > a.sizes().ScreenW {
			t.Fatalf("row too wide (%d): %q", w, ansi.Strip(row))
		}
	}
}

func TestSplitMouseFocusesPane(t *testing.T) {
	a, ps := splitApp(t)
	l := a.layout()
	a.press(l.otherX+3, l.editY+1)
	if inside(a).Desk.PaneSide() != 0 || inside(a).Desk.OtherTab().Path() != ps[0] {
		t.Fatalf("pane=%d", inside(a).Desk.PaneSide())
	}
}

func TestSplitOffInDiffAndSingle(t *testing.T) {
	a, _ := splitApp(t)
	*coretest.DiffParts(inside(a).Desk.Diff()).On = true
	if twoTitles(a) {
		t.Fatal("split in diff mode")
	}
	inside(a).Desk.Diff().Close()
	if !twoTitles(a) {
		t.Fatal("split did not come back")
	}
}

// twoTitles reports whether the title row over the editor area names both files of splitApp.
func twoTitles(a *testApp) bool {
	l := a.layout()
	row := ansi.Strip(cut(a.render(), l.fullX, l.top, l.fullW, 1)[0])
	return strings.Contains(row, "a.txt") && strings.Contains(row, "b.txt")
}

func TestSplitFocusMovesCommands(t *testing.T) {
	a, ps := splitApp(t)
	keys(a, "space", "w", "h")
	a.Update(core.Key{
		Code:        tui.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).Desk.PaneSide() != 0 || a.core.Facts().Cur.Tab.Path() != inside(a).Desk.All()[0].Path() || inside(a).Desk.OtherTab().Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s", inside(a).Desk.PaneSide(), a.core.Facts().Cur.Tab.Path())
	}
	// Space w l goes back right
	keys(a, "space", "w", "l")
	if inside(a).Desk.PaneSide() != 1 || a.core.Facts().Cur.Tab.Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s", inside(a).Desk.PaneSide(), a.core.Facts().Cur.Tab.Path())
	}
	// Space b puts the chosen file in the focused pane; the other pane keeps its file
	a.core.BufferPicker().Pick()
	inside(a).Pal.Picked(0)
	inside(a).Pal.Close()
	a.Update(core.Key{
		Code:        tui.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Facts().Cur.Tab.Path() != inside(a).Desk.All()[0].Path() || inside(a).Desk.OtherTab().Path() != ps[0] {
		t.Fatalf("cur=%s other=%s", a.core.Facts().Cur.Tab.Path(), inside(a).Desk.OtherTab().Path())
	}
}

func TestSplitOpeningOtherPaneFileMovesFocus(t *testing.T) {
	a, ps := splitApp(t)
	left := inside(a).Desk.All()[0].Path()
	inside(a).Files.Open(left)
	a.Update(core.Key{
		Code:        tui.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).Desk.PaneSide() != 0 || a.core.Facts().Cur.Tab.Path() != left || inside(a).Desk.OtherTab().Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s other=%s", inside(a).Desk.PaneSide(), a.core.Facts().Cur.Tab.Path(), inside(a).Desk.OtherTab().Path())
	}
}

func TestSplitSwitchLastActsOnFocusedPane(t *testing.T) {
	a, ps := splitApp(t)
	inside(a).Files.Open(ps[1]) // right pane: b -> c
	a.Update(core.Key{
		Code:        tui.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	inside(a).Desk.ShowLast(a.core.Facts().Cur.Tab)
	a.Update(core.Key{
		Code:        tui.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Facts().Cur.Tab.Path() != ps[0] || inside(a).Desk.PaneSide() != 1 || inside(a).Desk.OtherTab().Path() != inside(a).Desk.All()[0].Path() {
		t.Fatalf("cur=%s pane=%d other=%s", a.core.Facts().Cur.Tab.Path(), inside(a).Desk.PaneSide(), inside(a).Desk.OtherTab().Path())
	}
}

func TestSplitClose(t *testing.T) {
	a, ps := splitApp(t)
	keys(a, "space", "w", "o")
	if inside(a).Desk.IsSplit() || a.core.Facts().Cur.Tab.Path() != ps[0] || inside(a).Desk.OtherTab() != nil {
		t.Fatalf("split=%v cur=%s", inside(a).Desk.IsSplit(), a.core.Facts().Cur.Tab.Path())
	}
	// Space w q keeps the other pane's file
	was := inside(a).Desk.CurTab()
	inside(a).Desk.Show(inside(a).Desk.All()[0])
	inside(a).Desk.Settle()
	inside(a).Desk.Show(was)
	inside(a).Desk.Settle()
	keys(a, "space", "w", "v")
	keys(a, "space", "w", "q")
	if inside(a).Desk.IsSplit() || a.core.Facts().Cur.Tab.Path() != ps[0] || len(inside(a).Desk.All()) != 2 {
		t.Fatalf("split=%v cur=%s tabs=%d", inside(a).Desk.IsSplit(), a.core.Facts().Cur.Tab.Path(), len(inside(a).Desk.All()))
	}
}
