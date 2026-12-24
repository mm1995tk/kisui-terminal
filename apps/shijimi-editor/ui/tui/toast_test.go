package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/mouse"
)

func selectInHover(t *testing.T, a *App) {
	t.Helper()
	bx, by := openPointerHover(t, a, "alpha beta\ngamma delta\n")
	hoverMouse(a, mouse.Press, bx+2, by+2)
	hoverMouse(a, mouse.Motion, bx+2+4, by+2)
	hoverMouse(a, mouse.Release, bx+2+4, by+2)
	if a.core.Helix.Register != "alpha" {
		t.Fatalf("clipboard = %q", a.core.Helix.Register)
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
	label := "│ " + tr(core.MsgT("toast.copied")) + " │"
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

// In the primary terminal of a GUI workspace the GUI shows its own notice; when
// the GUI does not know the request, this one shows it.
func TestSelectionCopyAsksTheGUI(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	var ops []string
	fail := false
	a.SetGUIPane(func(r core.PaneRequest) (core.PaneReply, error) {
		ops = append(ops, r.Op)
		if fail {
			return core.PaneReply{
				OK:    false,
				Error: "",
				ID:    "",
				Alive: false,
				Lines: nil,
			}, errors.New("unknown op")
		}
		return core.PaneReply{
			OK:    true,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, nil
	})
	selectInHover(t, a)
	runLater(a)
	if len(ops) != 1 || ops[0] != "copied" || a.toast.on {
		t.Fatalf("ops %v, own notice %v", ops, a.toast.on)
	}
	fail = true
	a.core.Helix.Register = ""
	a.core.LspUI.Hover.Text = ""
	selectInHover(t, a)
	runLater(a)
	if !a.toast.on {
		t.Fatal("an older mux.GUI: no notice")
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
