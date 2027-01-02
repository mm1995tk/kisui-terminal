package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// termApp is an App whose terminal panel is open and runs a program that has printed out
// and waits for more input. What is printed is drawn before the App is told of it, so a
// test of what the App does when it is told waits for that too, with and.
func termApp(t *testing.T, out string, and ...func(a *testApp) bool) *testApp {
	t.Helper()
	const ready = "ready" // the title that the program sets when all is printed
	dir := t.TempDir()
	printed, shell := filepath.Join(dir, "out"), filepath.Join(dir, "shell")
	if err := os.WriteFile(printed, []byte(out+"\x1b]2;"+ready+"\x07"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shell, []byte("#!/bin/sh\nstty -echo\ncat "+printed+"\nexec cat >/dev/null\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", shell)
	a := newTestApp(t, "x\n")
	a.render() // a shell starts with the size of the panel as it was drawn last
	_, cmd := a.Update(ctrlKey('`'))
	t.Cleanup(a.TermClose)
	pump(t, a, cmd, func() bool {
		for _, ok := range and {
			if !ok(a) {
				return false
			}
		}
		return strings.Contains(a.render(), ready)
	})
	return a
}

// pump runs cmd and what comes of it, as bubbletea does, until done.
func pump(t *testing.T, a *testApp, cmd tea.Cmd, done func() bool) {
	t.Helper()
	msgs, end := make(chan tea.Msg), t.Context().Done()
	var start func(cmd tea.Cmd)
	start = func(cmd tea.Cmd) {
		if cmd == nil {
			return
		}
		go func() {
			select {
			case msgs <- cmd():
			case <-end:
			}
		}()
	}
	start(cmd)
	late := time.After(20 * time.Second)
	for !done() {
		select {
		case msg := <-msgs:
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, c := range batch {
					start(c)
				}
				continue
			}
			_, next := a.Update(msg)
			start(next)
		case <-late:
			t.Fatalf("waited too long:\n%s", strings.Join(frameRows(a), "\n"))
		}
	}
}

// panelRow is row i of the program in the terminal panel, as it is drawn.
func panelRow(a *testApp, i int) string {
	l := a.layout()
	return cut(a.render(), l.fullX, l.panelY+2+i, l.fullW, 1)[0]
}

func TestTerminalOSC52Copies(t *testing.T) {
	a := termApp(t, "\x1b]52;c;5pel5pys6Kqe\x07", func(a *testApp) bool { return inside(a).EditKeys.Register() != "" })
	if inside(a).EditKeys.Register() != "日本語" {
		t.Fatalf("clipboard = %q, want 日本語", inside(a).EditKeys.Register())
	}
	if toastShown(a) {
		t.Fatal("a copy by a program (OSC 52) is not a selection: no Copied notice")
	}
	if inside(a).Status.Bad() || !strings.Contains(inside(a).Status.Msg().String(), "3 文字") {
		t.Fatalf("msg = %q (err=%v), want a notice with 3 文字", inside(a).Status.Msg(), inside(a).Status.Bad())
	}
	if got := a.term.take(); !strings.Contains(got, "\x1b]52;c;5pel5pys6Kqe\x07") {
		t.Errorf("the terminal was not told of the copy: %q", got)
	}
}

func TestTerminalOSC52TooLarge(t *testing.T) {
	a := termApp(t, "\x1b]52;c;a2VlcA==\x07\x1b]52;c;"+strings.Repeat("A", 3<<20)+"\x07", func(a *testApp) bool { return inside(a).Status.Bad() })
	if got := inside(a).EditKeys.Register(); got != "" && got != "keep" || !inside(a).Status.Bad() {
		t.Fatalf("clipboard = %q msg = %q (err=%v); want no large copy and an error", got, inside(a).Status.Msg(), inside(a).Status.Bad())
	}
}

func TestTerminalDragSelectCopies(t *testing.T) {
	a := termApp(t, "hello world\n日本語です")
	a.core.SetFocus(core.FocusEditor)
	plain := panelRow(a, 0)
	l := a.layout()
	x0, y0 := l.fullX, l.panelY+2
	a.press(x0+6, y0)
	a.drag(x0+3, y0+1)
	a.release(x0+3, y0+1)
	if want := "world\n日本"; inside(a).EditKeys.Register() != want {
		t.Fatalf("clipboard = %q, want %q", inside(a).EditKeys.Register(), want)
	}
	if !toastShown(a) {
		t.Fatal("no Copied notice")
	}
	if inside(a).Regions.Focus() != core.FocusTerminal || !strings.Contains(inside(a).Status.Msg().String(), "8 文字") {
		t.Fatalf("focus = %v msg = %q", inside(a).Regions.Focus(), inside(a).Status.Msg())
	}
	if panelRow(a, 0) == plain {
		t.Fatal("selection should stay drawn after the release")
	}
	keys(a, "a")
	if got := panelRow(a, 0); got != plain {
		t.Fatalf("a key press should clear the selection: %q, want %q", got, plain)
	}
}

func TestTerminalClickDoesNotCopy(t *testing.T) {
	a := termApp(t, "hello")
	inside(a).EditKeys.Keep("keep")
	plain := panelRow(a, 0)
	l := a.layout()
	a.click(l.fullX+1, l.panelY+2)
	if inside(a).EditKeys.Register() != "keep" || panelRow(a, 0) != plain {
		t.Fatalf("clipboard = %q; a click should not copy or select", inside(a).EditKeys.Register())
	}
}

// A program that asked for the mouse gets a drag, and with Shift held the drag selects.
func TestTerminalShiftDragSelectsInMouseProgram(t *testing.T) {
	a := termApp(t, "\x1b[?1002h\x1b[?1006habc")
	l := a.layout()
	x, y := l.fullX, l.panelY+2
	a.press(x, y)
	a.drag(x+2, y)
	a.release(x+2, y)
	if got := inside(a).EditKeys.Register(); got != "" {
		t.Fatalf("clipboard = %q: the drag is the program's", got)
	}
	a.point(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft, Mod: tea.ModShift})
	a.point(tea.MouseMotionMsg{X: x + 2, Y: y, Button: tea.MouseLeft, Mod: tea.ModShift})
	a.point(tea.MouseReleaseMsg{X: x + 2, Y: y, Button: tea.MouseLeft, Mod: tea.ModShift})
	if got := inside(a).EditKeys.Register(); got != "abc" {
		t.Fatalf("clipboard = %q, want abc copied without the program", got)
	}
}
