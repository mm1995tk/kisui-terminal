package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// firstLineNumber is the number in the gutter of the first line: 1 when
// absolute, the cursor row when relative.
func firstLineNumber(a *App) string {
	rows := a.drawLines(a.core.Facts().Cur.Text(), 40, 5)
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
	if got := firstLineNumber(a); got != "4" || !*inside(a).LineFlip {
		t.Fatalf("held: %q flip=%v, want relative", got, *inside(a).LineFlip)
	}
	a.Update(tea.KeyReleaseMsg{Code: '\\'})
	if *inside(a).LineFlip {
		t.Fatal("still flipped after the release")
	}

	// another key ends it, as its release may never come
	a.Update(backslash)
	keys(a, "j")
	if *inside(a).LineFlip {
		t.Fatal("still flipped after another key")
	}
}

func TestLineFlipTogglesWithoutKeyReleases(t *testing.T) {
	a := newTestApp(t, strings.Repeat("x\n", 20))
	inside(a).Cfg.Editor.LineNumber = "relative"
	keys(a, "5", "g")
	if got := firstLineNumber(a); got != "4" {
		t.Fatalf("relative: %q, want 4", got)
	}
	a.Update(backslash)
	if got := firstLineNumber(a); got != "1" {
		t.Fatalf("after \\: %q, want 1", got)
	}
	keys(a, "j", "k")
	if !*inside(a).LineFlip {
		t.Fatal("other keys ended the switch")
	}
	a.Update(backslash)
	if *inside(a).LineFlip {
		t.Fatal("second \\ did not switch back")
	}
}

// \ only switches how the line numbers are counted: with the cursor scrolled
// out of the view, the view stays where it is.
func TestLineFlipKeepsView(t *testing.T) {
	a := newTestApp(t, strings.Repeat("x\n", 200))
	b := a.core.Facts().Cur.Text().Buf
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
