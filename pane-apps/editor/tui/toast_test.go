package tui_test

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

func selectInHover(t *testing.T, a *testApp) {
	t.Helper()
	bx, by := openPointerHover(t, a, "alpha beta\ngamma delta\n")
	a.press(bx+2, by+2)
	a.drag(bx+2+4, by+2)
	a.release(bx+2+4, by+2)
	if inside(a).EditKeys.Register() != "alpha" {
		t.Fatalf("clipboard = %q", inside(a).EditKeys.Register())
	}
}

// A copy of text selected with the mouse shows "Copied" over the bottom middle
// of the screen, above the status line, for a moment.
func TestSelectionCopyShowsToast(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	if toastShown(a) {
		t.Fatal("a notice before any copy")
	}
	selectInHover(t, a)
	rows := frameRows(a)
	notice := rows[len(rows)-3]
	if i := strings.Index(notice, toastLabel()); i < 0 || abs(ansi.StringWidth(notice[:i])+ansi.StringWidth(toastLabel())/2-a.sizes().ScreenW/2) > 1 {
		t.Fatalf("notice row: %q", notice)
	}
}

// The notice goes away a moment after the last copy: the end of an older one leaves it.
func TestToastEndsAfterTheLastCopy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newTestApp(t, "x\n")
		a.SelectionCopied()
		older := a.settle()
		time.Sleep(time.Second)
		a.SelectionCopied()
		last := a.settle()
		drive(a, older)
		if !toastShown(a) {
			t.Fatal("the end of an older copy took the notice away")
		}
		drive(a, last)
		if toastShown(a) {
			t.Fatal("the notice did not go away")
		}
	})
}

func toastLabel() string { return "│ " + dict.Current().ToastCopied() + " │" }

// toastShown reports whether the notice of a copy is on the screen.
func toastShown(a *testApp) bool {
	rows := frameRows(a)
	return strings.Contains(rows[len(rows)-3], toastLabel())
}
