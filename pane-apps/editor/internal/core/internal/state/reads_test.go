package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
)

// What is typed goes to what is open over the text, and to the text or the terminal
// under it only when nothing is.
func TestTypingFollowsWhatIsOpen(t *testing.T) {
	a := popupCore(t)
	steps := []struct {
		name string
		do   func()
		want scene.TypingIn
	}{
		{name: "the text", do: func() {}, want: scene.TypingText},
		{name: "the terminal", do: func() { a.SetFocus(regions.FocusTerminal) }, want: scene.TypingTerminal},
		{name: "the file tree", do: func() { a.SetFocus(regions.FocusExplorer) }, want: scene.TypingNowhere},
		{name: "the find box", do: func() { a.SetFocus(regions.FocusEditor); a.FindBox().Open(a.Facts().Cur.Text(), false) }, want: scene.TypingFind},
		{name: "the terminal, with the find box open", do: func() { a.SetFocus(regions.FocusTerminal) }, want: scene.TypingTerminal},
		{name: "the find box again", do: func() { a.SetFocus(regions.FocusEditor) }, want: scene.TypingFind},
		{name: "the palette over it", do: func() { inside(a).Pal.Show(a.Facts().Root, "") }, want: scene.TypingPalette},
		{name: "the project search over it", do: func() { a.SearchWindow().Open(search.FQuery) }, want: scene.TypingSearch},
	}
	for _, s := range steps {
		if s.do(); a.Caret().Typing().In != s.want {
			t.Errorf("%s: typing goes to %d, want %d", s.name, a.Caret().Typing().In, s.want)
		}
	}
}

// The facts of a tab are those of the pane that shows it, and a tab that is not shown
// has none.
func TestFactsOfATab(t *testing.T) {
	a := popupCore(t)
	was := a.Facts().Cur.Text()
	a.TwoPanes().Split()
	next := filepath.Join(a.Facts().Root, "next.txt")
	if err := os.WriteFile(next, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	inside(a).Files.Open(next)
	f := a.Facts()
	if !f.Split || f.Cur.Tab == was || f.Other.Tab != was {
		t.Fatalf("not two files side by side: %+v beside %+v", f.Cur, f.Other)
	}
	if got := f.Of(f.Cur.Tab); got != f.Cur {
		t.Errorf("the pane with the focus: %+v", got)
	}
	if got := f.Of(was); got != f.Other {
		t.Errorf("the pane beside it: %+v", got)
	}
	var hidden desk.Tab
	if got := f.Of(&hidden); got.Tab != &hidden || got.Diff != nil || got.Split || got.Full {
		t.Errorf("a tab that is not shown: %+v", got)
	}
}
