package tui

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/termpanel"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/vt"
)

// addTermTab sets a terminal shell with no PTY behind it and returns its
// emulator and the id its events carry.
func addTermTab(a *App) (*vt.Term, int) {
	v := vt.New(vt.Options{
		Cols:       20,
		Rows:       5,
		Scrollback: 0,
		Reply:      nil,
	})
	return v, a.term.Attach(v)
}

func TestTerminalOSC52Copies(t *testing.T) {
	a := newTestApp(t, "x\n")
	tab, id := addTermTab(a)
	tab.Write([]byte("\x1b]52;c;5pel5pys6Kqe\x07"))
	a.Update(termpanel.OutputMsg{ID: id})
	if inside(a).EditKeys.Register() != "日本語" {
		t.Fatalf("clipboard = %q, want 日本語", inside(a).EditKeys.Register())
	}
	if a.toast.on {
		t.Fatal("a copy by a program (OSC 52) is not a selection: no Copied notice")
	}
	if inside(a).Status.Bad() || !strings.Contains(inside(a).Status.Msg().String(), "3 文字") {
		t.Fatalf("msg = %q (err=%v), want a notice with 3 文字", inside(a).Status.Msg(), inside(a).Status.Bad())
	}
}

func TestTerminalOSC52TooLarge(t *testing.T) {
	a := newTestApp(t, "x\n")
	inside(a).EditKeys.Keep("keep")
	tab, id := addTermTab(a)
	tab.Write([]byte("\x1b]52;c;" + strings.Repeat("A", 3<<20) + "\x07"))
	a.Update(termpanel.OutputMsg{ID: id})
	if inside(a).EditKeys.Register() != "keep" || !inside(a).Status.Bad() {
		t.Fatalf("clipboard = %q msg = %q (err=%v); want unchanged and an error", inside(a).EditKeys.Register(), inside(a).Status.Msg(), inside(a).Status.Bad())
	}
}

func TestTerminalDragSelectCopies(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.areas.showTerm = true
	tab, _ := addTermTab(a)
	a.View() // sizes the tab to the panel
	tab.Write([]byte("hello world\r\n日本語です"))
	a.View()
	l := a.layout()
	x0, y0 := l.rightX, l.panelY+2
	a.HandleMouse(a.locate(x0+6, y0, mouse.Event{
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
	a.HandleMouse(a.locate(x0+3, y0+1, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(x0+3, y0+1, mouse.Event{
		Action: mouse.Release,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if want := "world\n日本"; inside(a).EditKeys.Register() != want {
		t.Fatalf("clipboard = %q, want %q", inside(a).EditKeys.Register(), want)
	}
	if !a.toast.on {
		t.Fatal("no Copied notice")
	}
	if inside(a).Regions.Focus() != core.FocusTerminal || !strings.Contains(inside(a).Status.Msg().String(), "8 文字") {
		t.Fatalf("focus = %v msg = %q", inside(a).Regions.Focus(), inside(a).Status.Msg())
	}
	if !a.term.Selected() {
		t.Fatal("selection should stay drawn after the release")
	}
	a.Update(core.Key{
		Code:        'a',
		Text:        "a",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	if a.term.Selected() {
		t.Fatal("a key press should clear the selection")
	}
}

func TestTerminalClickDoesNotCopy(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.areas.showTerm = true
	tab, _ := addTermTab(a)
	a.View()
	tab.Write([]byte("hello"))
	inside(a).EditKeys.Keep("keep")
	l := a.layout()
	a.HandleMouse(a.locate(l.rightX+1, l.panelY+2, mouse.Event{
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
	a.HandleMouse(a.locate(l.rightX+1, l.panelY+2, mouse.Event{
		Action: mouse.Release,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if inside(a).EditKeys.Register() != "keep" || a.term.Selected() {
		t.Fatalf("clipboard = %q selected = %v; a click should not copy", inside(a).EditKeys.Register(), a.term.Selected())
	}
}

func TestTerminalShiftDragSelectsInMouseProgram(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.areas.showTerm = true
	tab, _ := addTermTab(a)
	a.View()
	tab.Write([]byte("\x1b[?1002h\x1b[?1006habc"))
	a.View()
	l := a.layout()
	y := l.panelY + 2
	a.HandleMouse(a.locate(l.rightX, y, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Shift:  true,
		Region: 0,
		Row:    0,
		Col:    0,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(l.rightX+2, y, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.Left,
		Shift:  true,
		Region: 0,
		Row:    0,
		Col:    0,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(l.rightX+2, y, mouse.Event{
		Action: mouse.Release,
		Button: mouse.Left,
		Shift:  true,
		Region: 0,
		Row:    0,
		Col:    0,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if inside(a).EditKeys.Register() != "abc" || a.term.Grabbed() {
		t.Fatalf("clipboard = %q grab = %v, want abc copied without the program", inside(a).EditKeys.Register(), a.term.Grabbed())
	}
}
