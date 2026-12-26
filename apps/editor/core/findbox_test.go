package core

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/view"
)

// newFindCore is newCoreWithText on a screen whose rows the core knows.
func newFindCore(t *testing.T, content string) *Core {
	t.Helper()
	a := newCoreWithText(t, content)
	resized(a, 100, 30)
	if a.EditRows() < 20 {
		t.Fatalf("setup: %d rows", a.EditRows())
	}
	return a
}

// litOn is the matches that are lit in the text of t, "row:start-end" each, the one
// that the text is at with a star.
func litOn(a *Core, t *Tab) string {
	b := t.Buf
	var out []string
	for _, f := range a.foundIn(t, BuildTextPane(t, 200, len(b.Lines), a.EditorOpts(t, true).PaneOpts).Lines) {
		s := fmt.Sprintf("%d:%d-%d", f.Row, f.Cols.Start, f.Cols.End)
		if f.Now {
			s += "*"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

// findSays is what the find box says about its search.
func findSays(a *Core) string { return a.findStatus().Text }

func paste(a *Core, s string) { a.Update(keys.Paste{Content: s}) }

func TestFindBox(t *testing.T) {
	a := newFindCore(t, "Retry\nx retry\nretry retries\n")
	tab := a.CurText()
	b := tab.Buf
	step := func(what, says, lit string, cur buffer.Pos) {
		t.Helper()
		if got := findSays(a); a.Find.Open && got != says {
			t.Errorf("%s: it says %q, want %q", what, got, says)
		}
		if got := litOn(a, tab); got != lit {
			t.Errorf("%s: lit are %q, want %q", what, got, lit)
		}
		if b.Cur != cur {
			t.Errorf("%s: the cursor is at %+v, want %+v", what, b.Cur, cur)
		}
	}
	pressKeys(a, "l", "/")
	step("nothing typed", "", "", buffer.Pos{Row: 0, Col: 1})
	pressKeys(a, "r", "e", "t", "r", "y")
	step("typed", `find.count(2, 3)`, "0:0-5 1:2-7* 2:0-5", buffer.Pos{Row: 1, Col: 7})
	pressKeys(a, "down", "down")
	step("down goes round", `find.count(1, 3)`, "0:0-5* 1:2-7 2:0-5", buffer.Pos{Row: 0, Col: 5})
	pressKeys(a, "ctrl+k")
	step("ctrl+k", `find.count(3, 3)`, "0:0-5 1:2-7 2:0-5*", buffer.Pos{Row: 2, Col: 5})
	a.Update(altKey("c"))
	step("the case told apart", `find.count(1, 2)`, "1:2-7* 2:0-5", buffer.Pos{Row: 1, Col: 7})
	pressKeys(a, "enter")
	step("Enter", "", "1:2-7* 2:0-5", buffer.Pos{Row: 1, Col: 7})
	if a.Find.Open || b.SelectedText() != "retry" || a.Helix.Mode != ModeNormal {
		t.Fatalf("Enter: open %v, %q selected", a.Find.Open, b.SelectedText())
	}
	pressKeys(a, "n")
	step("n", "", "1:2-7 2:0-5*", buffer.Pos{Row: 2, Col: 5})
	pressKeys(a, "N")
	step("N", "", "1:2-7* 2:0-5", buffer.Pos{Row: 1, Col: 7})
	pressKeys(a, "j")
	step("a move", "", "1:2-7 2:0-5", b.Cur)
	pressKeys(a, "esc")
	step("Esc", "", "", b.Cur)
	pressKeys(a, "n", "i", "x")
	step("an edit", "", "", b.Cur)
}

func TestFindBoxEscGoesBack(t *testing.T) {
	a := newFindCore(t, strings.Repeat("a\n", 100)+"needle\n")
	b := a.CurText().Buf
	pressKeys(a, "j", "j")
	from := b.Cur
	for _, esc := range []string{"esc", "ctrl+c"} {
		pressKeys(a, "/")
		paste(a, "needle")
		if b.Cur.Row != 100 || b.ScrollRow == 0 {
			t.Fatalf("at the match: line %d, scrolled to %d", b.Cur.Row, b.ScrollRow)
		}
		pressKeys(a, esc)
		if a.Find.Open || b.Cur != from || b.ScrollRow != 0 || b.SelectedText() != "" || litOn(a, a.CurText()) != "" {
			t.Errorf("%s: open %v, the cursor at %+v, scrolled to %d, %q lit", esc, a.Find.Open, b.Cur, b.ScrollRow, litOn(a, a.CurText()))
		}
	}
}

func TestFindBoxSaysWhatIsWrong(t *testing.T) {
	a := newFindCore(t, "ab\n")
	pressKeys(a, "/", "z")
	if got := findSays(a); got != "find.none()" {
		t.Errorf("nothing found: %q", got)
	}
	pressKeys(a, "enter")
	if !a.Find.Open {
		t.Error("Enter with nothing found closed the box")
	}
	a.Update(altKey("r"))
	pressKeys(a, "(")
	if got := findSays(a); !strings.Contains(got, "missing closing )") {
		t.Errorf("a bad regular expression: %q", got)
	}
}

// What is found is in the middle when it is out of view or where the box may be.
func TestMatchIsNotUnderTheFindBox(t *testing.T) {
	lines := make([]string, 200)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d.", i)
	}
	a := newFindCore(t, strings.Join(lines, "\n"))
	b := a.CurText().Buf
	for _, c := range []struct{ scroll, row int }{{scroll: 0, row: 150}, {scroll: 100, row: 102}, {scroll: 100, row: 20}} {
		b.ScrollRow = c.scroll
		pressKeys(a, "/")
		paste(a, fmt.Sprintf("line %d.", c.row))
		if at := c.row - b.ScrollRow; b.Cur.Row != c.row || at != a.EditRows()/2 {
			t.Errorf("line %d from %d: on row %d", c.row, c.scroll, at)
		}
		pressKeys(a, "enter")
	}
}

func TestPressesOnTheFindBox(t *testing.T) {
	a := newFindCore(t, "ab AB ab\n")
	b := a.CurText().Buf
	pressKeys(a, "/", "a", "b")
	p := popupNamed(t, a, view.PopupFind)
	var lists []view.List
	for _, v := range p.Body {
		if l, ok := v.(view.List); ok {
			lists = append(lists, l)
		}
	}
	// press presses the item with key
	press := func(key string) {
		t.Helper()
		for i, l := range lists {
			if at := slices.IndexFunc(l.Items, func(it view.Item) bool { return it.Key == key }); at >= 0 {
				a.PressItem(view.PopupFind, i, at)
				return
			}
		}
		t.Fatalf("no item %s", key)
	}
	press("↓")
	if got := findSays(a); got != "find.count(2, 3)" {
		t.Errorf("down: %q", got)
	}
	press("↑")
	press("Alt+C")
	if got := findSays(a); got != "find.count(1, 2)" || !a.Find.Case {
		t.Errorf("the case: %q", got)
	}
	a.PressItem(view.PopupFind, 9, 9) // nothing is there
	press("Enter")
	if a.Find.Open || b.SelectedText() != "ab" {
		t.Errorf("Enter: open %v, %q selected", a.Find.Open, b.SelectedText())
	}
	pressKeys(a, "/", "x")
	a.Dismiss(view.PopupFind)
	if a.Find.Open {
		t.Error("a press outside left the box open")
	}
}

// The keys that both searches have do the same in the two.
func TestBothSearchesHaveTheSameKeys(t *testing.T) {
	window := map[string]string{}
	for _, n := range areaTables[AreaSearch].rows {
		for _, k := range append([]string{n.key}, n.also...) {
			window[k] = n.label
		}
	}
	for _, n := range areaTables[AreaFind].rows {
		for _, k := range append([]string{n.key}, n.also...) {
			if k != "enter" && window[k] != n.label {
				t.Errorf("%s is %s in the find box and %q in the search window", k, n.label, window[k])
			}
		}
	}
}

// In select mode a match extends the selection, as n does.
func TestFindBoxInSelectMode(t *testing.T) {
	a := newFindCore(t, "one two three\n")
	pressKeys(a, "w", "v", "/", "t", "w", "o", "enter")
	if got := a.CurText().Buf.SelectedText(); got != "one two" {
		t.Errorf("%q is selected", got)
	}
}

// Only the pane that the cursor is in has its matches lit.
func TestFindBoxInOnePaneOfTwo(t *testing.T) {
	a := newFindCore(t, "ab\n")
	left := a.CurText()
	a.SplitOpen()
	a.Pal.Close()
	if err := os.WriteFile(filepath.Join(a.Root, "b.txt"), []byte("ba\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.OpenFile(filepath.Join(a.Root, "b.txt"))
	right := a.CurText()
	if left == right {
		t.Fatal("setup: one pane")
	}
	pressKeys(a, "/", "a")
	if l, r := litOn(a, left), litOn(a, right); l != "" || r != "0:1-2*" {
		t.Errorf("lit are %q on the left, %q on the right", l, r)
	}
}

// In a diff the side with the cursor is searched, and a deleted line of a unified
// one is not a line of the file.
func TestFindBoxInADiff(t *testing.T) {
	a, right, left := shortenedApp(t)
	pressKeys(a, "/")
	paste(a, "line 2")
	if l, r := litOn(a, left), litOn(a, right); l != "1:0-6*" || r != "" {
		t.Errorf("on the left: lit are %q, %q in the file", l, r)
	}
	pressKeys(a, "esc")
	a.SetDiffSide(false)
	pressKeys(a, "/")
	paste(a, "line")
	if l, r := litOn(a, left), litOn(a, right); l != "" || r != "0:0-4* 1:0-4" {
		t.Errorf("on the right: lit are %q, %q in the file", l, r)
	}
}
