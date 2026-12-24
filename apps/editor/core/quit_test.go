package core

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/view"
)

// The question of AskQuit has the keys before everything that is open, and what
// was open is there again after n.
func TestAskQuitTakesTheKeys(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.CurText().Buf.Insert("y")
	a.Pal.Show(a.Root, ">")
	other := YesNo{Prompt: msg.S("really?"), yes: nil, no: nil}
	a.Confirm = &other
	a.AskQuit()
	a.AskQuit()
	if p := popupNamed(t, a, view.PopupConfirm); p.Title != "app.closeask(1)" {
		t.Fatalf("asked %q", p.Title)
	}
	pressKeys(a, "q", "ctrl+q", "enter")
	if a.closing.outside == nil || a.Pal.Input.Value() != ">" {
		t.Fatalf("asked %v, the palette has %q", a.closing.outside, a.Pal.Input.Value())
	}
	pressKeys(a, "n")
	if a.closing.outside != nil || a.Confirm != &other || !a.Pal.Open {
		t.Errorf("after n: asked %v, confirm %v, palette %v", a.closing.outside, a.Confirm, a.Pal.Open)
	}
}

// Asking with Ctrl+Q and then closing the pane does not lose the changes.
func TestAskQuitAfterQuit(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.CurText().Buf.Insert("y")
	f := a.port.(*testFront)
	a.Quit()
	a.AskQuit()
	if f.exited {
		t.Fatal("closed without an answer")
	}
	if pressKeys(a, "y"); !f.exited {
		t.Error("y does not close")
	}
}

// The first screen names the keys that quit, and they do, also when it has the
// keys itself and not the file tree.
func TestQuitFromFirstScreen(t *testing.T) {
	for _, focus := range []Focus{FocusEditor, FocusExplorer} {
		a := newCoreAt(t.TempDir(), "")
		a.SetFocus(focus)
		pressKeys(a, "space", "q", "q")
		if !a.port.(*testFront).exited {
			t.Errorf("with the focus on %v, Space q q does not quit", focus)
		}
	}
}
