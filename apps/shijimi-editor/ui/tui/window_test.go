package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/mouse"
)

func TestSplitShowsTwoFiles(t *testing.T) {
	a, ps := splitApp(t)
	if !a.core.Tabs.IsSplit() || a.core.Tabs.Side() != 1 {
		t.Fatalf("split=%v pane=%d", a.core.Tabs.IsSplit(), a.core.Tabs.Side())
	}
	if a.core.Tabs.Other() == nil || a.core.Tabs.Other().Path() != a.core.Tabs.All()[0].Path() || a.core.Cur().Path() != ps[0] {
		t.Fatalf("other=%v cur=%v", a.core.Tabs.Other(), a.core.Cur())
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
	if a.core.Tabs.Side() != 0 || a.core.Tabs.Other().Path() != ps[0] {
		t.Fatalf("pane=%d", a.core.Tabs.Side())
	}
}

func TestSplitOffInDiffAndSingle(t *testing.T) {
	a, _ := splitApp(t)
	a.core.Gd.On = true
	if l := a.layout(); l.split {
		t.Fatal("split in diff mode")
	}
	a.core.Gd.On = false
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
	if a.core.Tabs.Side() != 0 || a.core.Cur().Path() != a.core.Tabs.All()[0].Path() || a.core.Tabs.Other().Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s", a.core.Tabs.Side(), a.core.Cur().Path())
	}
	// Space w l goes back right
	keys(a, "space", "w", "l")
	if a.core.Tabs.Side() != 1 || a.core.Cur().Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s", a.core.Tabs.Side(), a.core.Cur().Path())
	}
	// Space b puts the chosen file in the focused pane; the other pane keeps its file
	a.core.BufferPicker()
	a.core.Pal.OnPick(0)
	a.core.Pal.Close()
	a.Update(core.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Cur().Path() != a.core.Tabs.All()[0].Path() || a.core.Tabs.Other().Path() != ps[0] {
		t.Fatalf("cur=%s other=%s", a.core.Cur().Path(), a.core.Tabs.Other().Path())
	}
}

func TestSplitOpeningOtherPaneFileMovesFocus(t *testing.T) {
	a, ps := splitApp(t)
	left := a.core.Tabs.All()[0].Path()
	a.core.OpenFile(left)
	a.Update(core.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Tabs.Side() != 0 || a.core.Cur().Path() != left || a.core.Tabs.Other().Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s other=%s", a.core.Tabs.Side(), a.core.Cur().Path(), a.core.Tabs.Other().Path())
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
	if a.core.Cur().Path() != ps[0] || a.core.Tabs.Side() != 1 || a.core.Tabs.Other().Path() != a.core.Tabs.All()[0].Path() {
		t.Fatalf("cur=%s pane=%d other=%s", a.core.Cur().Path(), a.core.Tabs.Side(), a.core.Tabs.Other().Path())
	}
}

func TestSplitClose(t *testing.T) {
	a, ps := splitApp(t)
	keys(a, "space", "w", "o")
	if a.core.Tabs.IsSplit() || a.core.Cur().Path() != ps[0] || a.core.Tabs.Other() != nil {
		t.Fatalf("split=%v cur=%s", a.core.Tabs.IsSplit(), a.core.Cur().Path())
	}
	// Space w q keeps the other pane's file
	was := a.core.Tabs.Cur()
	a.core.Tabs.Show(a.core.Tabs.All()[0])
	a.core.Tabs.Settle()
	a.core.Tabs.Show(was)
	a.core.Tabs.Settle()
	keys(a, "space", "w", "v")
	keys(a, "space", "w", "q")
	if a.core.Tabs.IsSplit() || a.core.Cur().Path() != ps[0] || len(a.core.Tabs.All()) != 2 {
		t.Fatalf("split=%v cur=%s tabs=%d", a.core.Tabs.IsSplit(), a.core.Cur().Path(), len(a.core.Tabs.All()))
	}
}
