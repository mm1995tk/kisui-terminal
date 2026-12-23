package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/mouse"
)

func TestSplitShowsTwoFiles(t *testing.T) {
	a, ps := splitApp(t)
	if !a.core.Panes.Split || a.core.Panes.Pane != 1 {
		t.Fatalf("split=%v pane=%d", a.core.Panes.Split, a.core.Panes.Pane)
	}
	if a.core.Panes.Other == nil || a.core.Panes.Other.Path() != a.core.Tabs[0].Path() || a.core.Cur().Path() != ps[0] {
		t.Fatalf("other=%v cur=%v", a.core.Panes.Other, a.core.Cur())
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
	if a.core.Panes.Pane != 0 || a.core.Panes.Other.Path() != ps[0] {
		t.Fatalf("pane=%d", a.core.Panes.Pane)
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
	if a.core.Panes.Pane != 0 || a.core.Cur().Path() != a.core.Tabs[0].Path() || a.core.Panes.Other.Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s", a.core.Panes.Pane, a.core.Cur().Path())
	}
	// Space w l goes back right
	keys(a, "space", "w", "l")
	if a.core.Panes.Pane != 1 || a.core.Cur().Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s", a.core.Panes.Pane, a.core.Cur().Path())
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
	if a.core.Cur().Path() != a.core.Tabs[0].Path() || a.core.Panes.Other.Path() != ps[0] {
		t.Fatalf("cur=%s other=%s", a.core.Cur().Path(), a.core.Panes.Other.Path())
	}
}

func TestSplitOpeningOtherPaneFileMovesFocus(t *testing.T) {
	a, ps := splitApp(t)
	left := a.core.Tabs[0].Path()
	a.core.OpenFile(left)
	a.Update(core.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Panes.Pane != 0 || a.core.Cur().Path() != left || a.core.Panes.Other.Path() != ps[0] {
		t.Fatalf("pane=%d cur=%s other=%s", a.core.Panes.Pane, a.core.Cur().Path(), a.core.Panes.Other.Path())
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
	a.core.SwitchLast()
	a.Update(core.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Cur().Path() != ps[0] || a.core.Panes.Pane != 1 || a.core.Panes.Other.Path() != a.core.Tabs[0].Path() {
		t.Fatalf("cur=%s pane=%d other=%s", a.core.Cur().Path(), a.core.Panes.Pane, a.core.Panes.Other.Path())
	}
}

func TestSplitClose(t *testing.T) {
	a, ps := splitApp(t)
	keys(a, "space", "w", "o")
	if a.core.Panes.Split || a.core.Cur().Path() != ps[0] || a.core.Panes.Other != nil {
		t.Fatalf("split=%v cur=%s", a.core.Panes.Split, a.core.Cur().Path())
	}
	// Space w q keeps the other pane's file
	a.core.Panes.Prev = a.core.Tabs[0]
	keys(a, "space", "w", "v")
	keys(a, "space", "w", "q")
	if a.core.Panes.Split || a.core.Cur().Path() != ps[0] || len(a.core.Tabs) != 2 {
		t.Fatalf("split=%v cur=%s tabs=%d", a.core.Panes.Split, a.core.Cur().Path(), len(a.core.Tabs))
	}
}
