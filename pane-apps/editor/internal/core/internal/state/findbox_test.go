package state_test

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// newFindCore is newCoreWithText on a screen whose rows the core knows.
func newFindCore(t *testing.T, content string) *editor {
	t.Helper()
	a := newCoreWithText(t, content)
	resized(a, 100, 30)
	if inside(a).Regions.Sizes().EditRows < 20 {
		t.Fatalf("setup: %d rows", inside(a).Regions.Sizes().EditRows)
	}
	return a
}

// litOn is the matches that are lit in the text of t, "row:start-end" each, the one
// that the text is at with a star.
func litOn(a *editor, t *desk.Tab) string {
	b := t.Buf
	var out []string
	for _, f := range a.Panes().Matches(t, textPane(a, t, 200, len(b.Lines)).Lines) {
		s := fmt.Sprintf("%d:%d-%d", f.Row, f.Cols.Start, f.Cols.End)
		if f.Now {
			s += "*"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

// findSays is what the find box says about its search.
func findSays(a *editor) string {
	return spansText(shape.Find(a.FindBox().Shown()).Body[0].(view.Text).Lines[0].Spans)
}

func paste(a *editor, s string) { a.Update(keys.Paste{Content: s}) }

func TestFindBox(t *testing.T) {
	a := newFindCore(t, "Retry\nx retry\nretry retries\n")
	tab := a.Facts().Cur.Text()
	b := tab.Buf
	step := func(what, says, lit string, cur buffer.Pos) {
		t.Helper()
		if got := findSays(a); a.Facts().FindOpen && got != says {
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
	step("typed", dict.Current().FindCount(2, 3), "0:0-5 1:2-7* 2:0-5", buffer.Pos{Row: 1, Col: 7})
	pressKeys(a, "down", "down")
	step("down goes round", dict.Current().FindCount(1, 3), "0:0-5* 1:2-7 2:0-5", buffer.Pos{Row: 0, Col: 5})
	pressKeys(a, "ctrl+k")
	step("ctrl+k", dict.Current().FindCount(3, 3), "0:0-5 1:2-7 2:0-5*", buffer.Pos{Row: 2, Col: 5})
	a.Update(altKey("c"))
	step("the case told apart", dict.Current().FindCount(1, 2), "1:2-7* 2:0-5", buffer.Pos{Row: 1, Col: 7})
	pressKeys(a, "enter")
	step("Enter", "", "1:2-7* 2:0-5", buffer.Pos{Row: 1, Col: 7})
	if a.Facts().FindOpen || b.SelectedText() != "retry" || inside(a).EditKeys.Mode() != editkeys.Normal {
		t.Fatalf("Enter: open %v, %q selected", a.Facts().FindOpen, b.SelectedText())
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
	b := a.Facts().Cur.Text().Buf
	pressKeys(a, "j", "j")
	from := b.Cur
	for _, esc := range []string{"esc", "ctrl+c"} {
		pressKeys(a, "/")
		paste(a, "needle")
		if b.Cur.Row != 100 || b.ScrollRow == 0 {
			t.Fatalf("at the match: line %d, scrolled to %d", b.Cur.Row, b.ScrollRow)
		}
		pressKeys(a, esc)
		if a.Facts().FindOpen || b.Cur != from || b.ScrollRow != 0 || b.SelectedText() != "" || litOn(a, a.Facts().Cur.Text()) != "" {
			t.Errorf("%s: open %v, the cursor at %+v, scrolled to %d, %q lit", esc, a.Facts().FindOpen, b.Cur, b.ScrollRow, litOn(a, a.Facts().Cur.Text()))
		}
	}
}

func TestFindBoxSaysWhatIsWrong(t *testing.T) {
	a := newFindCore(t, "ab\n")
	pressKeys(a, "/", "z")
	if got := findSays(a); got != dict.Current().FindNone() {
		t.Errorf("nothing found: %q", got)
	}
	pressKeys(a, "enter")
	if !a.Facts().FindOpen {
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
	b := a.Facts().Cur.Text().Buf
	for _, c := range []struct{ scroll, row int }{{scroll: 0, row: 150}, {scroll: 100, row: 102}, {scroll: 100, row: 20}} {
		b.ScrollRow = c.scroll
		pressKeys(a, "/")
		paste(a, fmt.Sprintf("line %d.", c.row))
		if at := c.row - b.ScrollRow; b.Cur.Row != c.row || at != inside(a).Regions.Sizes().EditRows/2 {
			t.Errorf("line %d from %d: on row %d", c.row, c.scroll, at)
		}
		pressKeys(a, "enter")
	}
}

func TestPressesOnTheFindBox(t *testing.T) {
	a := newFindCore(t, "ab AB ab\n")
	b := a.Facts().Cur.Text().Buf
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
	if got := findSays(a); got != dict.Current().FindCount(2, 3) {
		t.Errorf("down: %q", got)
	}
	press("↑")
	press("Alt+C")
	if got := findSays(a); got != dict.Current().FindCount(1, 2) || !inside(a).Find.Case() {
		t.Errorf("the case: %q", got)
	}
	a.PressItem(view.PopupFind, 9, 9) // nothing is there
	press("Enter")
	if a.Facts().FindOpen || b.SelectedText() != "ab" {
		t.Errorf("Enter: open %v, %q selected", a.Facts().FindOpen, b.SelectedText())
	}
	pressKeys(a, "/", "x")
	a.PopupPointer().Dismiss(view.PopupFind)
	if a.Facts().FindOpen {
		t.Error("a press outside left the box open")
	}
}

// The keys that both searches have do the same in the two.
func TestBothSearchesHaveTheSameKeys(t *testing.T) {
	window := map[string]string{}
	for _, r := range search.Keys {
		for _, k := range append([]string{r.Key}, r.Also...) {
			window[k] = r.Label(dict.Current())
		}
	}
	for _, r := range find.Keys {
		for _, k := range append([]string{r.Key}, r.Also...) {
			if k != "enter" && window[k] != r.Label(dict.Current()) {
				t.Errorf("%s is %s in the find box and %q in the search window", k, r.Label(dict.Current()), window[k])
			}
		}
	}
}

// In select mode a match extends the selection, as n does.
func TestFindBoxInSelectMode(t *testing.T) {
	a := newFindCore(t, "one two three\n")
	pressKeys(a, "w", "v", "/", "t", "w", "o", "enter")
	if got := a.Facts().Cur.Text().Buf.SelectedText(); got != "one two" {
		t.Errorf("%q is selected", got)
	}
}

// Only the pane that the cursor is in has its matches lit.
func TestFindBoxInOnePaneOfTwo(t *testing.T) {
	a := newFindCore(t, "ab\n")
	left := a.Facts().Cur.Text()
	a.TwoPanes().Split()
	inside(a).Pal.Close()
	if err := os.WriteFile(filepath.Join(a.Facts().Root, "b.txt"), []byte("ba\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	inside(a).Files.Open(filepath.Join(a.Facts().Root, "b.txt"))
	right := a.Facts().Cur.Text()
	if left == right {
		t.Fatal("setup: one pane")
	}
	pressKeys(a, "/", "a")
	if l, r := litOn(a, left), litOn(a, right); l != "" || r != "0:1-2*" {
		t.Errorf("lit are %q on the left, %q on the right", l, r)
	}
}

// A press on the text closes the find box as Enter does, and the count of its matches is
// shown only while the cursor stays in the text that was searched.
func TestCountGoesWithTheTextSearched(t *testing.T) {
	a := newFindCore(t, "ab\nab\n")
	pressKeys(a, "/", "a")
	a.Apply(func() []event.Effect {
		a.PopupPointer().PressElsewhere()
		a.TextPointer().Press(false, 1, 0, false, false)
		return nil
	})
	if want := dict.Current().EditingFound("a", 1, 2); a.Facts().FindOpen || inside(a).Status.Msg().String() != want {
		t.Errorf("after a press on the same text: the box is open %v, %q; want %q", a.Facts().FindOpen, inside(a).Status.Msg(), want)
	}

	a.TwoPanes().Split()
	inside(a).Pal.Close()
	if err := os.WriteFile(filepath.Join(a.Facts().Root, "b.txt"), []byte("ba\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	inside(a).Files.Open(filepath.Join(a.Facts().Root, "b.txt"))
	pressKeys(a, "/", "a")
	other := inside(a).Desk.Other()
	a.Apply(func() []event.Effect { a.PopupPointer().PressElsewhere(); a.TwoPanes().Focus(0); return nil })
	if a.Facts().Cur.Tab != other || a.Facts().FindOpen || !inside(a).Status.Msg().IsZero() {
		t.Errorf("after a press on the other pane: moved %v, the box is open %v, %q", a.Facts().Cur.Tab == other, a.Facts().FindOpen, inside(a).Status.Msg())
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
	a.DiffSides().SetDiffSide(false)
	pressKeys(a, "/")
	paste(a, "line")
	if l, r := litOn(a, left), litOn(a, right); l != "" || r != "0:0-4* 1:0-4" {
		t.Errorf("on the right: lit are %q, %q in the file", l, r)
	}
}

// The text goes away under the open find box without a key or a press: another process
// (the ctl) or an agent opens a file or closes the tab. The next press used to panic.
func TestFindBoxWhenItsTextGoesAway(t *testing.T) {
	const pic = "x.png"
	for _, c := range []struct {
		what string
		goes func(a *editor) []event.Effect
	}{
		{what: "an image in its place", goes: func(a *editor) []event.Effect { inside(a).Files.Open(filepath.Join(a.Facts().Root, pic)); return nil }},
		{what: "no tab left", goes: func(a *editor) []event.Effect { return a.Closing().Close(true) }},
	} {
		for _, r := range []struct {
			how string
			run func(a *editor)
		}{
			{how: "in a message of its own", run: func(a *editor) { a.Apply(func() []event.Effect { return c.goes(a) }) }},
			{how: "in the message of the press", run: func(a *editor) { c.goes(a) }},
		} {
			t.Run(c.what+", "+r.how, func(t *testing.T) {
				a := newFindCore(t, "ab ab\n")
				writePNG(t, filepath.Join(a.Facts().Root, pic))
				pressKeys(a, "/", "a")
				r.run(a)
				if a.Facts().Cur.Tab.IsText() {
					t.Fatal("setup: a text is shown")
				}
				a.PopupPointer().PressElsewhere()
				if a.Facts().FindOpen || inside(a).EditKeys.Search() != nil {
					t.Errorf("open %v, looked for %+v", a.Facts().FindOpen, inside(a).EditKeys.Search())
				}
			})
		}
	}
}

// A press on the box, a paste and a key find no text to search either.
func TestInputOfTheFindBoxWithoutAText(t *testing.T) {
	for what, do := range map[string]func(a *editor){
		"a press on the box": func(a *editor) { a.PressItem(view.PopupFind, 2, 0) },
		"a paste":            func(a *editor) { paste(a, "b") },
		"a key":              func(a *editor) { pressKeys(a, "b") },
		"a key of the box":   func(a *editor) { pressKeys(a, "down") },
		"Esc":                func(a *editor) { pressKeys(a, "esc") },
		"Enter":              func(a *editor) { pressKeys(a, "enter") },
	} {
		t.Run(what, func(t *testing.T) {
			a := newFindCore(t, "ab ab\n")
			pressKeys(a, "/", "a")
			a.Closing().Close(true)
			inside(a).Regions.SetFocus(regions.FocusEditor)
			do(a)
			if a.Facts().FindOpen {
				t.Error("the box is open")
			}
		})
	}
}

// Another text comes under the open find box: the box stays, as what is typed goes on
// into it, and searches that one. Nothing of the first is left in it.
func TestFindBoxWhenAnotherTextComes(t *testing.T) {
	a := newFindCore(t, "ab\nab\nab\n")
	first := a.Facts().Cur.Text()
	if err := os.WriteFile(filepath.Join(a.Facts().Root, "b.txt"), []byte("x\nab ab\nab ab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pressKeys(a, "/", "a", "down")
	if got := findSays(a); got != dict.Current().FindCount(2, 3) {
		t.Fatalf("setup: it says %q", got)
	}
	a.Apply(func() []event.Effect { inside(a).Files.Open(filepath.Join(a.Facts().Root, "b.txt")); return nil })
	second := a.Facts().Cur.Text()
	if got := findSays(a); got != dict.Current().FindCount(0, 4) {
		t.Errorf("it says %q", got)
	}
	if l, r := litOn(a, first), litOn(a, second); l != "" || r != "1:0-1 1:3-4 2:0-1 2:3-4" {
		t.Errorf("lit are %q in the first, %q in the second", l, r)
	}
	if want := (buffer.Pos{Row: 0, Col: 0}); second.Buf.Cur != want {
		t.Errorf("the cursor of the second went to %+v", second.Buf.Cur)
	}
	// Enter goes to a match in it, and Ctrl+O from there back to where it was
	pressKeys(a, "enter")
	if a.Facts().FindOpen || second.Buf.Cur != (buffer.Pos{Row: 1, Col: 1}) || litOn(a, second) != "1:0-1* 1:3-4 2:0-1 2:3-4" {
		t.Errorf("Enter: open %v, the cursor at %+v, lit are %q", a.Facts().FindOpen, second.Buf.Cur, litOn(a, second))
	}
	pressKeys(a, "ctrl+o")
	if a.Facts().Cur.Text() != second || second.Buf.Cur != (buffer.Pos{Row: 0, Col: 0}) {
		t.Errorf("Ctrl+O: at %+v of %s", a.Facts().Cur.Text().Buf.Cur, a.Facts().Cur.Text().Path())
	}
}

// The text changes under the open find box (another process wrote the file): the count
// is that of the text as it is.
func TestFindBoxWhenItsTextChanges(t *testing.T) {
	a := newFindCore(t, "ab\nab\nab\n")
	tab := a.Facts().Cur.Text()
	pressKeys(a, "/", "a", "down", "down")
	if got := findSays(a); got != dict.Current().FindCount(3, 3) {
		t.Fatalf("setup: it says %q", got)
	}
	if err := os.WriteFile(tab.Path(), []byte("ab\nx\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.Apply(func() []event.Effect {
		if err := tab.Buf.Reload(); err != nil {
			t.Fatal(err)
		}
		return nil
	})
	if got := findSays(a); got != dict.Current().FindCount(0, 1) {
		t.Errorf("it says %q", got)
	}
}

// Going into a diff, and to the other side of it, the box searches the side that the
// cursor is on.
func TestFindBoxWhenADiffComes(t *testing.T) {
	a, right, left := shortenedApp(t)
	a.Apply(func() []event.Effect { a.DiffSides().SetDiffSide(false); return nil })
	pressKeys(a, "/")
	paste(a, "line")
	for _, c := range []struct {
		onLeft bool
		says   string
	}{{onLeft: true, says: "9"}, {onLeft: false, says: "2"}} {
		a.Apply(func() []event.Effect { a.DiffSides().SetDiffSide(c.onLeft); return nil })
		if got := findSays(a); !strings.HasSuffix(got, "/ "+c.says) {
			t.Errorf("on the left %v: it says %q, want of %s", c.onLeft, got, c.says)
		}
		if l, r := litOn(a, left), litOn(a, right); (l != "") != c.onLeft || (r != "") == c.onLeft {
			t.Errorf("on the left %v: lit are %q on the left, %q on the right", c.onLeft, l, r)
		}
	}
	a.PopupPointer().PressElsewhere()
}

// Esc after another text came under the open find box brings that one back to where it
// was, and leaves the first at the match it was at. Nothing is looked for from then on.
func TestFindBoxEscAfterAnotherTextCame(t *testing.T) {
	a := newFindCore(t, "ab\nab\nab\n")
	first := a.Facts().Cur.Text()
	path := filepath.Join(a.Facts().Root, "b.txt")
	if err := os.WriteFile(path, []byte("x\nab ab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pressKeys(a, "/", "a", "down")
	a.Apply(func() []event.Effect { inside(a).Files.Open(path); return nil })
	second := a.Facts().Cur.Text()
	pressKeys(a, "b")
	if got := findSays(a); got != dict.Current().FindCount(1, 2) || second.Buf.SelectedText() != "ab" {
		t.Fatalf("typed on: it says %q, %q selected", got, second.Buf.SelectedText())
	}
	pressKeys(a, "esc")
	if a.Facts().FindOpen || inside(a).EditKeys.Search() != nil || litOn(a, second) != "" {
		t.Errorf("open %v, looked for %+v, lit are %q", a.Facts().FindOpen, inside(a).EditKeys.Search(), litOn(a, second))
	}
	if second.Buf.Cur != (buffer.Pos{Row: 0, Col: 0}) || second.Buf.SelectedText() != "" {
		t.Errorf("the second: the cursor at %+v, %q selected", second.Buf.Cur, second.Buf.SelectedText())
	}
	if first.Buf.Cur != (buffer.Pos{Row: 1, Col: 1}) || first.Buf.SelectedText() != "a" {
		t.Errorf("the first: the cursor at %+v, %q selected", first.Buf.Cur, first.Buf.SelectedText())
	}
}

// A search that is given up leaves the one before it as it was: what is lit, what is
// selected, what n goes to and where Ctrl+O goes back to.
func TestFindBoxEscKeepsTheSearchBefore(t *testing.T) {
	a := newFindCore(t, "x\nab\nab\ncd\n")
	tab := a.Facts().Cur.Text()
	pressKeys(a, "/", "a", "b", "enter")
	const lit = "1:0-2* 2:0-2"
	if got := litOn(a, tab); got != lit {
		t.Fatalf("setup: lit are %q", got)
	}
	pressKeys(a, "/", "c", "d")
	if got := litOn(a, tab); got != "3:0-2*" {
		t.Errorf("in the box: lit are %q", got)
	}
	pressKeys(a, "esc")
	if got := litOn(a, tab); got != lit || tab.Buf.SelectedText() != "ab" || tab.Buf.Cur.Row != 1 {
		t.Errorf("Esc: lit are %q, %q selected on line %d", got, tab.Buf.SelectedText(), tab.Buf.Cur.Row)
	}
	pressKeys(a, "n")
	if got := litOn(a, tab); got != "1:0-2 2:0-2*" {
		t.Errorf("n: lit are %q", got)
	}
	// back over the n, then over the first search: the one given up is no stop between them
	for _, want := range []buffer.Pos{{Row: 1, Col: 2}, {Row: 0, Col: 0}} {
		if pressKeys(a, "ctrl+o"); tab.Buf.Cur != want {
			t.Errorf("Ctrl+O: the cursor at %+v, want %+v", tab.Buf.Cur, want)
		}
	}
}

// An image under the open find box closes it, and neither the text that was searched
// nor the search before it changes.
func TestFindBoxWhenAnImageComes(t *testing.T) {
	a := newFindCore(t, "ab\ncd\nab\n")
	tab := a.Facts().Cur.Text()
	pic := filepath.Join(a.Facts().Root, "x.png")
	writePNG(t, pic)
	pressKeys(a, "/", "a", "b", "enter", "/", "c")
	a.Apply(func() []event.Effect { inside(a).Files.Open(pic); return nil })
	if a.Facts().FindOpen || a.Facts().Cur.Tab.IsText() {
		t.Fatalf("open %v, a text is shown %v", a.Facts().FindOpen, a.Facts().Cur.Tab.IsText())
	}
	a.Apply(func() []event.Effect { inside(a).Files.Open(tab.Path()); return nil })
	if a.Facts().Cur.Text() != tab || a.Facts().FindOpen {
		t.Fatalf("back on the text: open %v", a.Facts().FindOpen)
	}
	if got := litOn(a, tab); got != "0:0-2 2:0-2" || tab.Buf.SelectedText() != "c" {
		t.Errorf("lit are %q, %q selected", got, tab.Buf.SelectedText())
	}
}

// Esc and Enter in a diff act on the side that is searched, and the other stays.
func TestEndsOfTheFindBoxInADiff(t *testing.T) {
	for _, c := range []struct {
		key, selected, lit string
		cur                buffer.Pos
	}{
		{key: "esc", selected: "", lit: "", cur: buffer.Pos{Row: 8, Col: 0}},
		{key: "enter", selected: "line 5", lit: "4:0-6*", cur: buffer.Pos{Row: 4, Col: 6}},
	} {
		t.Run(c.key, func(t *testing.T) {
			a, right, left := shortenedApp(t)
			other := right.Buf.Cur
			pressKeys(a, "/")
			paste(a, "line 5")
			pressKeys(a, c.key)
			if a.Facts().FindOpen || left.Buf.SelectedText() != c.selected || left.Buf.Cur != c.cur || litOn(a, left) != c.lit {
				t.Errorf("open %v, %q selected, the cursor at %+v, lit are %q",
					a.Facts().FindOpen, left.Buf.SelectedText(), left.Buf.Cur, litOn(a, left))
			}
			if right.Buf.Cur != other || right.Buf.SelectedText() != "" || litOn(a, right) != "" {
				t.Errorf("the other side: the cursor at %+v, %q selected, lit are %q",
					right.Buf.Cur, right.Buf.SelectedText(), litOn(a, right))
			}
		})
	}
}

func writePNG(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
}
