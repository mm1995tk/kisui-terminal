package cli_test

import (
	"strings"
	"testing"
)

// altScreen is what a program writes to draw on the whole terminal.
const altScreen = "\x1b[?1049h"

// A multiplexer draws its terminals in the pane, so the editor stays in its own
// one: the pane has the others in it too.
func TestStaysInTheTerminalOfAMultiplexer(t *testing.T) {
	for _, env := range []string{"TMUX=/tmp/tmux-1000/default,1,0", "STY=1.pts-0.host", "ZELLIJ=0", "HERDR_ENV=1"} {
		t.Run(env, func(t *testing.T) { startHidden(t, t.TempDir(), []string{env}, testBinary(t), "a.txt").drawsItself() })
	}
}

// A pipe is not a terminal the editor can be shown in place of.
func TestStaysInTheTerminalWithAPipe(t *testing.T) {
	startHidden(t, t.TempDir(), nil, "/bin/sh", "-c", `"$0" a.txt | cat`, testBinary(t)).drawsItself()
}

// --tui keeps the editor in the terminal.
func TestStaysInTheTerminalWhenTold(t *testing.T) {
	startHidden(t, t.TempDir(), nil, testBinary(t), "--tui", "a.txt").drawsItself()
}

// drawsItself checks that shj draws in the terminal, without having asked for the App.
func (h *hidden) drawsItself() {
	h.t.Helper()
	h.until("the editor draws", func() bool { return strings.Contains(h.output(), altScreen) })
	select {
	case a := <-h.asks:
		h.t.Errorf("it asked for the App: %+v", a.rq)
	default:
	}
}
