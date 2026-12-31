package state

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// The order in which the open things and the places get a key, and which of them pass it on.

// opened is popupCore with the popups names open, in that order. The names can also be
// "snippet", which is filled in over the first line.
func opened(t *testing.T, names ...view.PopupName) *State {
	t.Helper()
	a, open := popupCore(t), openers()
	for _, name := range names {
		if name == "snippet" {
			b := a.desk.CurText().Buf
			b.SetCursor(0, 0, false)
			a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, "${1:one} ${2:def}")
			continue
		}
		open[name](a)
	}
	return a
}

// stillOpen is what of the things that can get a key is open.
func stillOpen(a *State) []string {
	var out []string
	add := func(on bool, name string) {
		if on {
			out = append(out, name)
		}
	}
	p := a.link.Agent().Point().Cur()
	add(a.pal.Open(), "palette")
	add(a.pulls.Review().Card() != nil, "card")
	add(p != nil && p.Bubble, "bubble")
	add(a.lang.Popups().Hover().Open(), "hover")
	add(a.lang.Popups().CompletionOpen(), "completion")
	add(a.snip.Open(), "snippet")
	add(a.editKeys.Mode() == editkeys.Insert, "insert")
	return out
}

func TestEscGoesThroughWhatIsOpen(t *testing.T) {
	a := opened(t, view.PopupPoint, "snippet", view.PopupCompletion, view.PopupHover, view.PopupCard, view.PopupPalette)
	for i, want := range [][]string{
		{"palette", "card", "bubble", "hover", "completion", "snippet", "insert"},
		{"card", "bubble", "hover", "completion", "snippet", "insert"},
		{"bubble", "hover", "completion", "snippet", "insert"},
		{"hover", "completion", "snippet", "insert"},
		{"completion", "snippet", "insert"},
		nil, // the list and the snippet pass Esc on to the text
	} {
		if i > 0 {
			pressKeys(a, "esc")
		}
		if got := stillOpen(a); !slices.Equal(got, want) {
			t.Fatalf("after %d Esc: %q, want %q", i, got, want)
		}
	}
}

// A key that none of them has a use for closes them and does what it does in the text.
func TestTypedKeyGoesThroughToTheText(t *testing.T) {
	a := opened(t, view.PopupPoint, "snippet", view.PopupHover, view.PopupCard)
	b := a.desk.CurText().Buf
	b.SetCursor(0, 3, false)
	pressKeys(a, "w")
	if got := stillOpen(a); !slices.Equal(got, []string{"snippet", "insert"}) {
		t.Errorf("open are %q", got)
	}
	if got := string(b.Lines[0]); got != "onew defone" {
		t.Errorf("the line is %q", got)
	}
}

func TestTabIsOfTheFirstThatHasAUseForIt(t *testing.T) {
	a := opened(t, "snippet", view.PopupCompletion, view.PopupHover)
	b := a.desk.CurText().Buf
	ctrlI(a)
	if got := stillOpen(a); !slices.Equal(got, []string{"hover", "completion", "snippet", "insert"}) {
		t.Errorf("Tab in the hover popup: %q", got)
	}
	a.lang.Popups().Hover().Close()
	if ctrlI(a); string(b.Lines[0]) != "one defone" || a.lang.Popups().CompletionOpen() {
		t.Errorf("Tab in the list: %q", string(b.Lines[0]))
	}
	if ctrlI(a); b.SelectedText() != "def" {
		t.Errorf("Tab in the snippet: %q is selected", b.SelectedText())
	}
}

// The shell gets every key but two, whatever is open over the text.
func TestTerminalKeepsItsKeys(t *testing.T) {
	a := opened(t, view.PopupPoint, view.PopupCard)
	front := a.out.ui.(*testFront)
	a.regions.SetFocus(regions.FocusTerminal)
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
	a.regions.SetFocus(regions.FocusTerminal)
	pressKeys(a, "x", "esc")
	if front := a.out.ui.(*testFront); len(front.termKeys) != 0 || a.pal.Open() {
		t.Errorf("the shell got %v, open %v", front.termKeys, a.pal.Open())
	}
}

// The card takes its own keys from the place under it, and passes the others on to it.
func TestCardOverTheTree(t *testing.T) {
	a := opened(t, view.PopupCard)
	a.stage().ShowSide(true)
	a.regions.SetFocus(regions.FocusExplorer)
	if pressKeys(a, "j"); !slices.Equal(stillOpen(a), []string{"card", "insert"}) {
		t.Errorf("j: open are %q", stillOpen(a))
	}
	if pressKeys(a, "?"); a.pulls.Review().Card() == nil || a.regions.Help() != regions.AreaCard {
		t.Errorf("?: the list of %v is open", a.regions.Help())
	}
	ctrlI(a)
	if a.pulls.Review().Card() != nil || a.regions.Focus() != regions.FocusEditor {
		t.Errorf("Tab: the card is open or the keys are in %v", a.regions.Focus())
	}
}

// What saves and quits comes before the keys of the place, and after the popups.
func TestKeysOfTheWholeEditor(t *testing.T) {
	for _, focus := range []regions.Focus{regions.FocusEditor, regions.FocusExplorer} {
		a := opened(t, view.PopupPoint)
		tab := a.desk.CurText()
		tab.Buf.Insert("x")
		a.regions.SetFocus(focus)
		if a.Update(ctrlKey('s')); tab.Dirty() || a.link.Agent().Point().Cur().Bubble {
			t.Errorf("%v: Ctrl+S: unsaved %v, open are %q", focus, tab.Dirty(), stillOpen(a))
		}
		before := a.regions.Layout().TermShown
		if a.Update(ctrlKey('`')); a.regions.Layout().TermShown == before && a.out.ui.(*testFront).termToggled == 0 {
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
	if a.Update(ctrlKey('`')); a.regions.Layout().TermShown || a.out.ui.(*testFront).termToggled != 0 {
		t.Error("Ctrl+` in single-file mode opens the terminal")
	}
}

// The first screen and an image have a few keys of their own, and the rest do nothing.
func TestKeysWithNoText(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "a.png"))
	for _, file := range []string{"", filepath.Join(dir, "a.png")} {
		a, _ := newTestCore(t, dir, file, 100, 30)
		a.regions.SetFocus(regions.FocusEditor)
		pressKeys(a, "i")
		a.Update(textKey(" "))
		if a.editKeys.Mode() != editkeys.Normal {
			t.Errorf("%q: i begins to type", file)
		}
		a.Update(keys.Key{Code: keys.KeySpace, ShiftedCode: 0, BaseCode: 0, Text: " ", Mod: 0, Repeat: false})
		if pressKeys(a, "esc"); a.editKeys.InSpaceTree() {
			t.Errorf("%q: Esc does not leave the Space tree", file)
		}
		pressKeys(a, "esc")
		if file == "" && a.regions.Focus() != regions.FocusExplorer || a.desk.CurTab() != nil {
			t.Errorf("%q: after Esc the keys are in %v, %v is shown", file, a.regions.Focus(), a.desk.CurTab())
		}
	}
}

// The tour has its keys after what is open over the text, and before the text.
func TestTourOverTheText(t *testing.T) {
	a, fa, _ := tourApp(t)
	tourCall(a, stopAt(fa, 10), stopAt(fa, 20), stopAt(fa, 30))
	openers()[view.PopupHover](a)
	if ctrlI(a); a.link.Agent().Tour().At != 0 || !a.lang.Popups().Hover().Open() {
		t.Error("Tab is not of the hover popup")
	}
	if pressKeys(a, "n"); a.link.Agent().Tour().At != 1 || a.lang.Popups().Hover().Open() {
		t.Errorf("n: at the stop %d, open are %q", a.link.Agent().Tour().At, stillOpen(a))
	}
	row := a.desk.CurText().Buf.Cur.Row
	if pressKeys(a, "j"); a.link.Agent().Tour().At != 1 || a.desk.CurText().Buf.Cur.Row != row+1 {
		t.Errorf("j: at the stop %d, line %d", a.link.Agent().Tour().At, a.desk.CurText().Buf.Cur.Row)
	}
}

func stopAt(file string, line int) ctl.TourStop {
	return ctl.TourStop{Path: file, Line: fmt.Sprint(line), Text: "here"}
}
