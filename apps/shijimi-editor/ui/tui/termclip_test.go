package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/ui/tui/vt"
)

// addTermTab sets a terminal shell with no PTY behind it.
func addTermTab(a *App) *termTab {
	a.term.nextID++
	termTab2 := termTab{
		id: a.term.nextID,
		vt: vt.New(vt.Options{
			Cols:       20,
			Rows:       5,
			Scrollback: 0,
			Reply:      nil,
		}),
		sess:  nil,
		cols:  0,
		rows:  0,
		title: "",
		snap: vt.Snapshot{
			Cols:          0,
			Rows:          0,
			Cells:         nil,
			CursorX:       0,
			CursorY:       0,
			CursorVisible: false,
			Offset:        0,
			Scrollback:    0,
			Top:           0,
			Title:         "",
			Modes: vt.Modes{
				AppCursor:   false,
				AltScreen:   false,
				Bracketed:   false,
				FocusEvents: false,
				Mouse:       0,
				MouseSGR:    false,
			},
		},
	}
	tab := &termTab2
	a.term.sh = tab
	return tab
}

func TestTerminalOSC52Copies(t *testing.T) {
	a := newTestApp(t, "x\n")
	tab := addTermTab(a)
	tab.vt.Write([]byte("\x1b]52;c;5pel5pys6Kqe\x07"))
	a.Update(termOutputMsg{ID: tab.id})
	if a.core.Clipboard != "日本語" {
		t.Fatalf("clipboard = %q, want 日本語", a.core.Clipboard)
	}
	if a.toast.on {
		t.Fatal("a copy by a program (OSC 52) is not a selection: no Copied notice")
	}
	if a.core.Status.Err || !strings.Contains(tr(a.core.Status.Msg), "3 文字") {
		t.Fatalf("msg = %q (err=%v), want a notice with 3 文字", a.core.Status.Msg, a.core.Status.Err)
	}
}

func TestTerminalOSC52TooLarge(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.core.Clipboard = "keep"
	tab := addTermTab(a)
	tab.vt.Write([]byte("\x1b]52;c;" + strings.Repeat("A", 3<<20) + "\x07"))
	a.Update(termOutputMsg{ID: tab.id})
	if a.core.Clipboard != "keep" || !a.core.Status.Err {
		t.Fatalf("clipboard = %q msg = %q (err=%v); want unchanged and an error", a.core.Clipboard, a.core.Status.Msg, a.core.Status.Err)
	}
}

func TestTerminalDragSelectCopies(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.areas.showTerm = true
	tab := addTermTab(a)
	a.View() // sizes the tab to the panel
	tab.vt.Write([]byte("hello world\r\n日本語です"))
	a.View()
	l := a.layout()
	x0, y0 := l.rightX, l.panelY+2
	a.HandleMouse(a.locate(x0+6, y0, input.Mouse{
		Action: input.MousePress,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(x0+3, y0+1, input.Mouse{
		Action: input.MouseMotion,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(x0+3, y0+1, input.Mouse{
		Action: input.MouseRelease,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if want := "world\n日本"; a.core.Clipboard != want {
		t.Fatalf("clipboard = %q, want %q", a.core.Clipboard, want)
	}
	if !a.toast.on {
		t.Fatal("no Copied notice")
	}
	if a.core.Focus != core.FocusTerminal || !strings.Contains(tr(a.core.Status.Msg), "8 文字") {
		t.Fatalf("focus = %v msg = %q", a.core.Focus, a.core.Status.Msg)
	}
	if !a.term.sel.on {
		t.Fatal("selection should stay drawn after the release")
	}
	a.Update(input.Key{
		Code:        'a',
		Text:        "a",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	if a.term.sel.on {
		t.Fatal("a key press should clear the selection")
	}
}

func TestTerminalClickDoesNotCopy(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.areas.showTerm = true
	tab := addTermTab(a)
	a.View()
	tab.vt.Write([]byte("hello"))
	a.core.Clipboard = "keep"
	l := a.layout()
	a.HandleMouse(a.locate(l.rightX+1, l.panelY+2, input.Mouse{
		Action: input.MousePress,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(l.rightX+1, l.panelY+2, input.Mouse{
		Action: input.MouseRelease,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if a.core.Clipboard != "keep" || a.term.sel.on {
		t.Fatalf("clipboard = %q sel = %+v; a click should not copy", a.core.Clipboard, a.term.sel)
	}
}

func TestTerminalShiftDragSelectsInMouseProgram(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.areas.showTerm = true
	tab := addTermTab(a)
	a.View()
	tab.vt.Write([]byte("\x1b[?1002h\x1b[?1006habc"))
	a.View()
	l := a.layout()
	y := l.panelY + 2
	a.HandleMouse(a.locate(l.rightX, y, input.Mouse{
		Action: input.MousePress,
		Button: input.MouseLeft,
		Shift:  true,
		Region: 0,
		Row:    0,
		Col:    0,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(l.rightX+2, y, input.Mouse{
		Action: input.MouseMotion,
		Button: input.MouseLeft,
		Shift:  true,
		Region: 0,
		Row:    0,
		Col:    0,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(l.rightX+2, y, input.Mouse{
		Action: input.MouseRelease,
		Button: input.MouseLeft,
		Shift:  true,
		Region: 0,
		Row:    0,
		Col:    0,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if a.core.Clipboard != "abc" || a.term.grab {
		t.Fatalf("clipboard = %q grab = %v, want abc copied without the program", a.core.Clipboard, a.term.grab)
	}
}

func TestTerminalSelectionRendersReversed(t *testing.T) {
	cells := make([]vt.Cell, 4)
	for i, r := range "abcd" {
		cells[i] = vt.Cell{
			Rune:  r,
			Width: 1,
			Comb:  "",
			FG:    0,
			BG:    0,
			Attr:  0,
		}
	}
	plain := renderVTRowSel(cells, 4, -1, 0, 0)
	sel := renderVTRowSel(cells, 4, -1, 1, 3)
	if plain == sel || ansi.Strip(sel) != "abcd" {
		t.Fatalf("plain = %q sel = %q", plain, sel)
	}
}
