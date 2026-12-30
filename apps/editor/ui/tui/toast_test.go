package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

func selectInHover(t *testing.T, a *App) {
	t.Helper()
	bx, by := openPointerHover(t, a, "alpha beta\ngamma delta\n")
	hoverMouse(a, mouse.Press, bx+2, by+2)
	hoverMouse(a, mouse.Motion, bx+2+4, by+2)
	hoverMouse(a, mouse.Release, bx+2+4, by+2)
	if inside(a).EditKeys.Register() != "alpha" {
		t.Fatalf("clipboard = %q", inside(a).EditKeys.Register())
	}
}

// A copy of text selected with the mouse shows "Copied" over the bottom middle
// of the screen, above the status line, for a moment.
func TestSelectionCopyShowsToast(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	selectInHover(t, a)
	if !a.toast.on {
		t.Fatal("no notice")
	}
	rows := strings.Split(a.render(), "\n")
	mid := ansi.Strip(rows[len(rows)-3])
	label := "│ " + core.MsgT(dict.Dict.ToastCopied).String() + " │"
	if i := strings.Index(mid, label); i < 0 || absInt(ansi.StringWidth(mid[:i])+ansi.StringWidth(label)/2-a.w/2) > 1 {
		t.Fatalf("notice row: %q", mid)
	}
	a.toastEvent(copiedToastFade{seq: a.toast.seq - 1}) // the fade of an older copy
	if !a.toast.on {
		t.Fatal("an older fade took the notice away")
	}
	a.toastEvent(copiedToastFade{seq: a.toast.seq})
	if rows := strings.Split(a.render(), "\n"); a.toast.on || strings.Contains(ansi.Strip(rows[len(rows)-3]), label) {
		t.Fatal("the notice did not go away")
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
