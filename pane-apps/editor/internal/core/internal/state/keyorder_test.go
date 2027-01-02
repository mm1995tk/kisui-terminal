package state_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
)

// The order in which the open things and the places get a key, and which of them pass it on.

// opened is popupCore with the popups names open, in that order. The names can also be
// "snippet", which is filled in over the first line.
func opened(t *testing.T, names ...view.PopupName) *editor {
	t.Helper()
	a, open := popupCore(t), openers()
	for _, name := range names {
		if name == "snippet" {
			b := a.Facts().Cur.Text().Buf
			b.SetCursor(0, 0, false)
			fillIn(a, "${1:one} ${2:def}")
			continue
		}
		open[name](a)
	}
	return a
}

// stillOpen is what of the things that can get a key is open, but for the snippet, which Tab
// shows.
func stillOpen(a *editor) []string {
	var out []string
	add := func(on bool, name string) {
		if on {
			out = append(out, name)
		}
	}
	p := inside(a).Agent.Point().Cur()
	add(inside(a).Pal.Open(), "palette")
	add(a.Facts().Card != nil, "card")
	add(p != nil && p.Bubble, "bubble")
	add(a.Facts().HoverOpen, "hover")
	add(inside(a).LspUI.CompletionOpen(), "completion")
	add(inside(a).EditKeys.Mode() == editkeys.Insert, "insert")
	return out
}

func TestEscGoesThroughWhatIsOpen(t *testing.T) {
	a := opened(t, view.PopupPoint, "snippet", view.PopupCompletion, view.PopupHover, view.PopupCard, view.PopupPalette)
	nextStop := func() bool {
		inside(a).EditKeys.StartInsert()
		ctrlI(a)
		return a.Facts().Cur.Text().Buf.SelectedText() == "def"
	}
	for i, want := range [][]string{
		{"palette", "card", "bubble", "hover", "completion", "insert"},
		{"card", "bubble", "hover", "completion", "insert"},
		{"bubble", "hover", "completion", "insert"},
		{"hover", "completion", "insert"},
		{"completion", "insert"},
		nil, // the list and the snippet pass Esc on to the text
	} {
		if i > 0 {
			pressKeys(a, "esc")
		}
		if got := stillOpen(a); !slices.Equal(got, want) {
			t.Fatalf("after %d Esc: %q, want %q", i, got, want)
		}
	}
	if nextStop() {
		t.Error("the snippet is filled in after Esc in the text")
	}
	a = opened(t, view.PopupPoint, "snippet", view.PopupHover, view.PopupCard, view.PopupPalette)
	if pressKeys(a, "esc", "esc", "esc", "esc"); !nextStop() {
		t.Error("the Esc of what is over the text ends the snippet")
	}
}

// A key that none of them has a use for closes them and does what it does in the text.
func TestTypedKeyGoesThroughToTheText(t *testing.T) {
	a := opened(t, view.PopupPoint, "snippet", view.PopupHover, view.PopupCard)
	b := a.Facts().Cur.Text().Buf
	b.SetCursor(0, 3, false)
	pressKeys(a, "w")
	if got := stillOpen(a); !slices.Equal(got, []string{"insert"}) {
		t.Errorf("open are %q", got)
	}
	if got := string(b.Lines[0]); got != "onew defone" {
		t.Errorf("the line is %q", got)
	}
	if ctrlI(a); b.SelectedText() != "def" {
		t.Errorf("the snippet ended: Tab selects %q", b.SelectedText())
	}
}

func TestTabIsOfTheFirstThatHasAUseForIt(t *testing.T) {
	a := opened(t, "snippet", view.PopupCompletion, view.PopupHover)
	b := a.Facts().Cur.Text().Buf
	ctrlI(a)
	if got := stillOpen(a); !slices.Equal(got, []string{"hover", "completion", "insert"}) {
		t.Errorf("Tab in the hover popup: %q", got)
	}
	inside(a).LspUI.Hover().Close()
	if ctrlI(a); string(b.Lines[0]) != "one defone" || inside(a).LspUI.CompletionOpen() {
		t.Errorf("Tab in the list: %q", string(b.Lines[0]))
	}
	if ctrlI(a); b.SelectedText() != "def" {
		t.Errorf("Tab in the snippet: %q is selected", b.SelectedText())
	}
}

// The shell gets every key but two, whatever is open over the text.
func TestTerminalKeepsItsKeys(t *testing.T) {
	a := opened(t, view.PopupPoint, view.PopupCard)
	front := a.front
	inside(a).Regions.SetFocus(regions.FocusTerminal)
	a.Update(ctrlKey('s'))
	pressKeys(a, "j", "esc")
	if len(front.termKeys) != 3 || !slices.Equal(stillOpen(a), []string{"card", "bubble", "insert"}) {
		t.Errorf("the shell got %v, open are %q", front.termKeys, stillOpen(a))
	}
	a.Update(ctrlKey('`'))
	if pressKeys(a, "ctrl+q"); len(front.termKeys) != 3 || !front.exited {
		t.Errorf("the shell got %v, exited %v", front.termKeys, front.exited)
	}
}

func TestPaletteOverTheTerminalHasTheKeys(t *testing.T) {
	a := opened(t, view.PopupPalette)
	inside(a).Regions.SetFocus(regions.FocusTerminal)
	pressKeys(a, "x", "esc")
	if front := a.front; len(front.termKeys) != 0 || inside(a).Pal.Open() {
		t.Errorf("the shell got %v, open %v", front.termKeys, inside(a).Pal.Open())
	}
}

// The card takes its own keys from the place under it, and passes the others on to it.
func TestCardOverTheTree(t *testing.T) {
	a := opened(t, view.PopupCard)
	inside(a).Stage.ShowSide(true)
	inside(a).Regions.SetFocus(regions.FocusExplorer)
	if pressKeys(a, "j"); !slices.Equal(stillOpen(a), []string{"card", "insert"}) {
		t.Errorf("j: open are %q", stillOpen(a))
	}
	if pressKeys(a, "?"); a.Facts().Card == nil || inside(a).Regions.Help() != regions.AreaCard {
		t.Errorf("?: the list of %v is open", inside(a).Regions.Help())
	}
	ctrlI(a)
	if a.Facts().Card != nil || a.Facts().Focus != regions.FocusEditor {
		t.Errorf("Tab: the card is open or the keys are in %v", a.Facts().Focus)
	}
}

// What saves and quits comes before the keys of the place, and after the popups.
func TestKeysOfTheWholeEditor(t *testing.T) {
	for _, focus := range []regions.Focus{regions.FocusEditor, regions.FocusExplorer} {
		a := opened(t, view.PopupPoint)
		tab := a.Facts().Cur.Text()
		tab.Buf.Insert("x")
		inside(a).Regions.SetFocus(focus)
		if a.Update(ctrlKey('s')); tab.Dirty() || inside(a).Agent.Point().Cur().Bubble {
			t.Errorf("%v: Ctrl+S: unsaved %v, open are %q", focus, tab.Dirty(), stillOpen(a))
		}
		before := a.Facts().Layout.TermShown
		if a.Update(ctrlKey('`')); a.Facts().Layout.TermShown == before && a.front.termToggled == 0 {
			t.Errorf("%v: Ctrl+` does nothing", focus)
		}
	}
	file := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(file, []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := newSingleCore(file)
	if err != nil {
		t.Fatal(err)
	}
	if a.Update(ctrlKey('`')); a.Facts().Layout.TermShown || a.front.termToggled != 0 {
		t.Error("Ctrl+` in single-file mode opens the terminal")
	}
}

// The first screen and an image have a few keys of their own, and the rest do nothing.
func TestKeysWithNoText(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "a.png"))
	for _, file := range []string{"", filepath.Join(dir, "a.png")} {
		a, _ := newTestCore(t, dir, file, 100, 30)
		inside(a).Regions.SetFocus(regions.FocusEditor)
		pressKeys(a, "i")
		a.Update(textKey(" "))
		if inside(a).EditKeys.Mode() != editkeys.Normal {
			t.Errorf("%q: i begins to type", file)
		}
		a.Update(keys.Key{Code: keys.KeySpace, ShiftedCode: 0, BaseCode: 0, Text: " ", Mod: 0, Repeat: false})
		if pressKeys(a, "esc"); inside(a).EditKeys.InSpaceTree() {
			t.Errorf("%q: Esc does not leave the Space tree", file)
		}
		pressKeys(a, "esc")
		if file == "" && a.Facts().Focus != regions.FocusExplorer || inside(a).Desk.CurTab() != nil {
			t.Errorf("%q: after Esc the keys are in %v, %v is shown", file, a.Facts().Focus, inside(a).Desk.CurTab())
		}
	}
}

// The tour has its keys after what is open over the text, and before the text.
func TestTourOverTheText(t *testing.T) {
	a, fa, _ := tourApp(t)
	tourCall(a, stopAt(fa, 10), stopAt(fa, 20), stopAt(fa, 30))
	openers()[view.PopupHover](a)
	if ctrlI(a); inside(a).Agent.Tour().At != 0 || !a.Facts().HoverOpen {
		t.Error("Tab is not of the hover popup")
	}
	if pressKeys(a, "n"); inside(a).Agent.Tour().At != 1 || a.Facts().HoverOpen {
		t.Errorf("n: at the stop %d, open are %q", inside(a).Agent.Tour().At, stillOpen(a))
	}
	row := a.Facts().Cur.Text().Buf.Cur.Row
	if pressKeys(a, "j"); inside(a).Agent.Tour().At != 1 || a.Facts().Cur.Text().Buf.Cur.Row != row+1 {
		t.Errorf("j: at the stop %d, line %d", inside(a).Agent.Tour().At, a.Facts().Cur.Text().Buf.Cur.Row)
	}
}

func stopAt(file string, line int) ctl.TourStop {
	return ctl.TourStop{Path: file, Line: fmt.Sprint(line), Text: "here"}
}
