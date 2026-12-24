package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/draw"
)

// firstLineNumber is the number in the gutter of the first line: 1 when
// absolute, the cursor row when relative.
func firstLineNumber(a *App) string {
	rows := draw.RenderEditor(a.core.CurText(), 40, 5, a.core.EditorOpts(a.core.CurText(), true))
	return strings.Fields(ansi.Strip(rows[0]))[0]
}

func TestLineFlipWhileHeld(t *testing.T) {
	a := newTestApp(t, strings.Repeat("x\n", 20))
	keys(a, "5", "g")
	a.Update(tea.KeyboardEnhancementsMsg{Flags: ansi.KittyReportEventTypes})
	if got := firstLineNumber(a); got != "1" {
		t.Fatalf("absolute: %q, want 1", got)
	}
	a.Update(backslash)
	repeat := backslash
	repeat.Repeat = true
	a.Update(repeat) // a repeat keeps it flipped
	if got := firstLineNumber(a); got != "4" || !a.core.LineFlip {
		t.Fatalf("held: %q flip=%v, want relative", got, a.core.LineFlip)
	}
	a.Update(tea.KeyReleaseMsg{Code: '\\'})
	if a.core.LineFlip {
		t.Fatal("still flipped after the release")
	}

	// another key ends it, as its release may never come
	a.Update(backslash)
	keys(a, "j")
	if a.core.LineFlip {
		t.Fatal("still flipped after another key")
	}
}

func TestLineFlipTogglesWithoutKeyReleases(t *testing.T) {
	a := newTestApp(t, strings.Repeat("x\n", 20))
	a.core.Cfg.Editor.LineNumber = "relative"
	keys(a, "5", "g")
	if got := firstLineNumber(a); got != "4" {
		t.Fatalf("relative: %q, want 4", got)
	}
	a.Update(backslash)
	if got := firstLineNumber(a); got != "1" {
		t.Fatalf("after \\: %q, want 1", got)
	}
	keys(a, "j", "k")
	if !a.core.LineFlip {
		t.Fatal("other keys ended the switch")
	}
	a.Update(backslash)
	if a.core.LineFlip {
		t.Fatal("second \\ did not switch back")
	}
}

// \ only switches how the line numbers are counted: with the cursor scrolled
// out of the view, the view stays where it is.
func TestLineFlipKeepsView(t *testing.T) {
	a := newTestApp(t, strings.Repeat("x\n", 200))
	b := a.core.CurText().Buf
	a.render()
	b.ScrollRow = 100 // as the wheel leaves it: the cursor (row 0) is out of view
	a.render()
	a.Update(backslash)
	a.render()
	if b.ScrollRow != 100 {
		t.Fatalf("scroll %d after \\, want 100", b.ScrollRow)
	}
	a.Update(backslash)
	a.render()
	if b.ScrollRow != 100 {
		t.Fatalf("scroll %d after the second \\, want 100", b.ScrollRow)
	}
}
