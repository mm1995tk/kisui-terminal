package tui_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
)

// Rendering never lexes: colors come from a lexing command.
func TestHighlightLexesOutsideRender(t *testing.T) {
	a, tb := newGoApp(t, "package main\n")
	if tb.Syntax().Colors(tb.Buf) != nil {
		t.Fatal("colors before any lexing")
	}
	a.render()
	if tb.Syntax().Colors(tb.Buf) != nil {
		t.Fatal("render lexed the buffer")
	}
	lex(t, a, tb)
	if c := tb.Syntax().Colors(tb.Buf); len(c) == 0 || c[0][0] == "" {
		t.Fatalf("package keyword not colored: %v", c)
	}
}

// lexing returns the lexing of the tab. Update starts one whenever the
// colors fall behind, but tests drop the commands Update returns.
func lexing(t *testing.T, a *testApp, tb *core.Tab) func() core.Event {
	t.Helper()
	tb.Syntax().Running = false
	for _, e := range coretest.LexTabs(a.core) {
		if r, ok := e.(core.Run); ok {
			return r.Run
		}
	}
	t.Fatal("no lexing to run")
	return nil
}

// lex runs the tab's lexing, as bubbletea would.
func lex(t *testing.T, a *testApp, tb *core.Tab) {
	t.Helper()
	a.Update(lexing(t, a, tb)())
}

// IME text arrives one rune per message. Edits during a lexing wait for it,
// then one more lexing catches up with all of them.
func TestHighlightCatchesUpAfterBurst(t *testing.T) {
	a, tb := newGoApp(t, "package main\n")
	lex(t, a, tb)
	keys(a, "o")
	running := lexing(t, a, tb)
	for _, r := range "あいう" {
		a.Update(textKey(string(r)))
		if coretest.LexTabs(a.core) != nil {
			t.Fatal("a second lexing started while one runs")
		}
	}
	a.Update(running()) // lexed before あいう
	if tb.Syntax().Version == tb.Buf.Version {
		t.Fatal("stale lexing claims the latest version")
	}
	lex(t, a, tb)
	if tb.Syntax().Version != tb.Buf.Version {
		t.Fatal("colors did not catch up")
	}
}
