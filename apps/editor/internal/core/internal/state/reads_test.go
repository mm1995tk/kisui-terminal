package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
)

// What is typed goes to what is open over the text, and to the text or the terminal
// under it only when nothing is.
func TestTypingFollowsWhatIsOpen(t *testing.T) {
	a := popupCore(t)
	steps := []struct {
		name string
		do   func()
		want TypingIn
	}{
		{name: "the text", do: func() {}, want: TypingText},
		{name: "the terminal", do: func() { a.SetFocus(regions.FocusTerminal) }, want: TypingTerminal},
		{name: "the file tree", do: func() { a.SetFocus(regions.FocusExplorer) }, want: TypingNowhere},
		{name: "the find box", do: func() { a.SetFocus(regions.FocusEditor); a.FindBox().Open(a.desk.CurText(), false) }, want: TypingFind},
		{name: "the terminal, with the find box open", do: func() { a.SetFocus(regions.FocusTerminal) }, want: TypingTerminal},
		{name: "the find box again", do: func() { a.SetFocus(regions.FocusEditor) }, want: TypingFind},
		{name: "the palette over it", do: func() { a.pal.Show(a.root, "") }, want: TypingPalette},
		{name: "the project search over it", do: func() { a.SearchWindow().Open(search.FQuery) }, want: TypingSearch},
	}
	for _, s := range steps {
		if s.do(); a.Caret().Typing().In != s.want {
			t.Errorf("%s: typing goes to %d, want %d", s.name, a.Caret().Typing().In, s.want)
		}
	}
}

// With no file open the keys of the editor type nowhere.
func TestTypingNowhereWithoutAFile(t *testing.T) {
	a, _ := newTestCore(t, t.TempDir(), "", 100, 30)
	a.SetFocus(regions.FocusEditor)
	if got := a.Caret().Typing(); got.In != TypingNowhere || got.Shown {
		t.Errorf("typing goes to %+v", got)
	}
}

// The cursor of the side bar is on the selected row while that is in view and the side
// bar has the keys.
func TestSideCursor(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, _ := newTestCore(t, dir, "", 100, 30)
	resized(a, 100, 30)
	a.SetFocus(regions.FocusExplorer)
	a.explorer.SelectRow(1)
	if row, _, ok := a.Caret().Side(); !ok || row != 2 { // below the title and the first file
		t.Errorf("row %d, %v", row, ok)
	}
	a.SetFocus(regions.FocusEditor)
	if _, _, ok := a.Caret().Side(); ok {
		t.Error("the side bar has a cursor without the keys")
	}
	a.SetFocus(regions.FocusExplorer)
	a.stage().ShowSide(false)
	if _, _, ok := a.Caret().Side(); ok {
		t.Error("a side bar that is not shown has a cursor")
	}
}

// The facts of a tab are those of the pane that shows it, and a tab that is not shown
// has none.
func TestFactsOfATab(t *testing.T) {
	a := popupCore(t)
	was := a.desk.CurText()
	a.TwoPanes().Split()
	next := filepath.Join(a.root, "next.txt")
	if err := os.WriteFile(next, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.files().Open(next)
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
