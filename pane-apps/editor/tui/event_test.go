package tui_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// The core's Exit (the Port) ends the program. From then on the App asks the terminal for
// the same keyboard enhancements: the answer to another request would reach the shell.
func TestExitEndsProgram(t *testing.T) {
	a := newTestApp(t, "one\n")
	if !a.View().KeyboardEnhancements.ReportEventTypes {
		t.Fatal("setup: normal mode asks for key releases")
	}
	a.Exit()
	if !isQuit(a.settle()) {
		t.Fatal("Exit must end the program")
	}
	keys(a, "i")
	if !a.View().KeyboardEnhancements.ReportEventTypes {
		t.Error("the request to the terminal changed after Exit")
	}
}

// A timer that the core asks for comes back as its event.
func TestStartTimerDeliversEvent(t *testing.T) {
	a := newTestApp(t, "hello world\n")
	x, y := textCell(a, 0, 1)
	var got []core.HoverDwell
	for _, msg := range collect(a.move(x, y)) {
		if m, ok := msg.(core.HoverDwell); ok {
			got = append(got, m)
		}
	}
	if len(got) != 1 {
		t.Fatalf("the pointer that rests on a word gives %v, want one HoverDwell", got)
	}
}
