package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

func TestSplitShowsTwoFiles(t *testing.T) {
	a, ps := splitApp(t)
	if !inside(a).Tabs.IsSplit() || inside(a).Tabs.Side() != 1 {
		t.Fatalf("split=%v pane=%d", inside(a).Tabs.IsSplit(), inside(a).Tabs.Side())
	}
	if inside(a).Tabs.Other() == nil || inside(a).Tabs.Other().Path() != inside(a).Tabs.All()[0].Path() || a.core.Cur().Path() != ps[0] {
		t.Fatalf("other=%v cur=%v", inside(a).Tabs.Other(), a.core.Cur())
	}
	out := ansi.Strip(a.render())
	for _, want := range []string{"a.txt", "b.txt"} {
		if !strings.Contains(out, want) {
			t.Fatalf("title %q missing:\n%s", want, out)
		}
	}
	l := a.layout()
	if l.otherW+l.rightW+1 != l.fullW || l.otherX >= l.rightX {
		t.Fatalf("layout %+v", l)
	}
	for row := range strings.SplitSeq(a.render(), "\n") {
		if w := ansi.StringWidth(row); w > a.w {
			t.Fatalf("row too wide (%d): %q", w, ansi.Strip(row))
		}
	}
}

func TestSplitMouseFocusesPane(t *testing.T) {
	a, ps := splitApp(t)
	l := a.layout()
	a.HandleMouse(a.locate(l.otherX+3, l.editY+1, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if inside(a).Tabs.Side() != 0 || inside(a).Tabs.Other().Path() != ps[0] {
		t.Fatalf("pane=%d", inside(a).Tabs.Side())
	}
}

func TestSplitOffInDiffAndSingle(t *testing.T) {
	a, _ := splitApp(t)
	inside(a).Gd.On = true
	if l := a.layout(); l.split {
		t.Fatal("split in diff mode")
	}
	inside(a).Gd.On = false
	if l := a.layout(); !l.split {
		t.Fatal("split did not come back")
	}
}

func TestSplitFocusMovesCommands(t *testing.T) {
	a, ps := splitApp(t)
	keys(a, "space", "w", "h")
	a.Update(core.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).Tabs.Side() != 0 || a.core.Cur().Path() != inside(a).Tabs.All()[0].Path() || inside(a).Tabs.Other().Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s", inside(a).Tabs.Side(), a.core.Cur().Path())
	}
	// Space w l goes back right
	keys(a, "space", "w", "l")
	if inside(a).Tabs.Side() != 1 || a.core.Cur().Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s", inside(a).Tabs.Side(), a.core.Cur().Path())
	}
	// Space b puts the chosen file in the focused pane; the other pane keeps its file
	a.core.BufferPicker()
	inside(a).Pal.OnPick(0)
	inside(a).Pal.Close()
	a.Update(core.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Cur().Path() != inside(a).Tabs.All()[0].Path() || inside(a).Tabs.Other().Path() != ps[0] {
		t.Fatalf("cur=%s other=%s", a.core.Cur().Path(), inside(a).Tabs.Other().Path())
	}
}

func TestSplitOpeningOtherPaneFileMovesFocus(t *testing.T) {
	a, ps := splitApp(t)
	left := inside(a).Tabs.All()[0].Path()
	a.core.OpenFile(left)
	a.Update(core.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).Tabs.Side() != 0 || a.core.Cur().Path() != left || inside(a).Tabs.Other().Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s other=%s", inside(a).Tabs.Side(), a.core.Cur().Path(), inside(a).Tabs.Other().Path())
	}
}

func TestSplitSwitchLastActsOnFocusedPane(t *testing.T) {
	a, ps := splitApp(t)
	a.core.OpenFile(ps[1]) // right pane: b -> c
	a.Update(core.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	a.core.SwitchLast(a.core.Cur())
	a.Update(core.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Cur().Path() != ps[0] || inside(a).Tabs.Side() != 1 || inside(a).Tabs.Other().Path() != inside(a).Tabs.All()[0].Path() {
		t.Fatalf("cur=%s pane=%d other=%s", a.core.Cur().Path(), inside(a).Tabs.Side(), inside(a).Tabs.Other().Path())
	}
}

func TestSplitClose(t *testing.T) {
	a, ps := splitApp(t)
	keys(a, "space", "w", "o")
	if inside(a).Tabs.IsSplit() || a.core.Cur().Path() != ps[0] || inside(a).Tabs.Other() != nil {
		t.Fatalf("split=%v cur=%s", inside(a).Tabs.IsSplit(), a.core.Cur().Path())
	}
	// Space w q keeps the other pane's file
	was := inside(a).Tabs.Cur()
	inside(a).Tabs.Show(inside(a).Tabs.All()[0])
	inside(a).Tabs.Settle()
	inside(a).Tabs.Show(was)
	inside(a).Tabs.Settle()
	keys(a, "space", "w", "v")
	keys(a, "space", "w", "q")
	if inside(a).Tabs.IsSplit() || a.core.Cur().Path() != ps[0] || len(inside(a).Tabs.All()) != 2 {
		t.Fatalf("split=%v cur=%s tabs=%d", inside(a).Tabs.IsSplit(), a.core.Cur().Path(), len(inside(a).Tabs.All()))
	}
}
