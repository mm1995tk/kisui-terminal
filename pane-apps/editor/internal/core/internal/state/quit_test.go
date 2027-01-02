package state_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The question of AskQuit has the keys before everything that is open, and what
// was open is there again after n.
func TestAskQuitTakesTheKeys(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.Facts().Cur.Text().Buf.Insert("y")
	inside(a).Pal.Show(a.Facts().Root, ">")
	inside(a).Ask.Open(ops.Question{Prompt: msg.S("really?"), Yes: msg.S("Do"), No: msg.S("Keep"), OnYes: nil, OnNo: nil, Discards: false})
	a.Leaving().AskQuit()
	a.Leaving().AskQuit()
	if p := popupNamed(t, a, view.PopupConfirm); p.Title != dict.Current().CloseAsk(1) {
		t.Fatalf("asked %q", p.Title)
	}
	pressKeys(a, "q", "ctrl+q", "enter")
	if !inside(a).Ask.Leaving() || inside(a).Pal.Input().Value() != ">" {
		t.Fatalf("asked %v, the palette has %q", inside(a).Ask.Current(), inside(a).Pal.Input().Value())
	}
	pressKeys(a, "n")
	if inside(a).Ask.Leaving() || !inside(a).Ask.Asking() || !inside(a).Pal.Open() {
		t.Errorf("after n: asked %v, palette %v", inside(a).Ask.Current(), inside(a).Pal.Open())
	}
}

// Ctrl+Q with unsaved changes asks on the status line, also from the terminal.
// Only y quits: not Enter, nor Ctrl+Q again.
func TestQuitAsks(t *testing.T) {
	for _, focus := range []regions.Focus{regions.FocusEditor, regions.FocusTerminal} {
		a := newCoreWithText(t, "x\n")
		a.Facts().Cur.Text().Buf.Insert("y")
		inside(a).Regions.SetFocus(focus)
		f := a.front
		for _, no := range []string{"n", "esc", "ctrl+c"} {
			pressKeys(a, "ctrl+q")
			p := popupNamed(t, a, view.PopupConfirm)
			if got := answers(p); p.Title != dict.Current().QuitUnsaved(1) || !slices.Equal(got, []string{"y " + dict.Current().ConfirmQuit(), "n " + dict.Current().ConfirmEdit()}) {
				t.Fatalf("asked %q, answers %q", p.Title, got)
			}
			if pressKeys(a, "ctrl+q", "enter", "q"); f.exited || inside(a).Ask.Current() == nil {
				t.Fatal("answered by a key that is not an answer")
			}
			if pressKeys(a, no); f.exited || inside(a).Ask.Current() != nil || a.Facts().Focus != focus {
				t.Fatalf("%s: quit %v, asked %v, focus %v", no, f.exited, inside(a).Ask.Current(), a.Facts().Focus)
			}
		}
		if pressKeys(a, "ctrl+q", "y"); !f.exited {
			t.Error("y does not quit")
		}
	}
}

// answers is what the question p shows of its answers: the key and what it does.
func answers(p view.Popup) []string {
	var out []string
	for _, it := range p.Body[0].(view.List).Items {
		out = append(out, it.Key+" "+it.Label[0].Text)
	}
	return out
}

// Asking with Ctrl+Q and then closing the pane does not lose the changes.
func TestAskQuitAfterQuit(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.Facts().Cur.Text().Buf.Insert("y")
	f := a.front
	a.Leaving().Quit()
	a.Leaving().AskQuit()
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
	for _, focus := range []regions.Focus{regions.FocusEditor, regions.FocusExplorer} {
		a := newCoreAt(t.TempDir(), "")
		a.SetFocus(focus)
		pressKeys(a, "space", "q", "q")
		if !a.front.exited {
			t.Errorf("with the focus on %v, Space q q does not quit", focus)
		}
	}
}
