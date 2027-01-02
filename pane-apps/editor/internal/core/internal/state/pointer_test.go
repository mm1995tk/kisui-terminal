package state_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// textsIn is the texts of v, from the left.
func textsIn(v view.View) []view.Text {
	switch v := v.(type) {
	case view.Text:
		return []view.Text{v}
	case view.Split:
		return append(textsIn(v.First), textsIn(v.Second)...)
	case view.Tree, view.List:
		// have no text
	}
	return nil
}

// holdsTheView checks for every scroll that the rows a UI holds are, where the
// view is, the rows in view, and that Scroll.To goes to the row it is given.
func holdsTheView(t *testing.T, a *editor, scroll func(row int), rows int) {
	t.Helper()
	for row := range rows {
		scroll(row)
		seen := testRoom(false)
		all := seen
		all.Main.Hold, all.Main.HoldPreview = frame.RowRange{From: 0, To: 10000}, frame.RowRange{From: 0, To: 10000}
		inView, whole := textsIn(a.Screen(seen).Main), textsIn(a.Screen(all).Main)
		for i, v := range inView {
			w := whole[i]
			if v.From != v.View.Top || w.From != 0 || w.View != v.View {
				t.Fatalf("row %d: from %d and %d, view %+v and %+v", row, v.From, w.From, v.View, w.View)
			}
			end := min(len(w.Lines), v.From+len(v.Lines))
			if part := w.Lines[v.From:end]; !reflect.DeepEqual(part, v.Lines) {
				t.Fatalf("row %d of %s: held %+v\nin view %+v", row, v.ID, part, v.Lines)
			}
			some := w.Lines[min(end, v.From+2):min(end, v.From+4)]
			if part := held(a, i, v.From+2, v.From+4); len(part) != len(some) || len(some) > 0 && !reflect.DeepEqual(part, some) {
				t.Fatalf("row %d of %s: two rows are %+v", row, v.ID, part)
			}
		}
	}
}

// held is the rows [from, to) of the text i of the screen.
func held(a *editor, i, from, to int) []textline.Line {
	r := testRoom(false)
	r.Main.Hold, r.Main.HoldPreview = frame.RowRange{From: from, To: to}, frame.RowRange{From: from, To: to}
	return textsIn(a.Screen(r).Main)[i].Lines
}

func TestHeldRowsAreThoseOfTheView(t *testing.T) {
	t.Run("a file with marks and a bubble", func(t *testing.T) {
		a, fa, _ := tourApp(t)
		markCall(t, a, "add", fa, "3", "look")
		markCall(t, a, "add", fa, "9", "here")
		pointCall(a, fa, "5-6", "the words")
		tb := a.Facts().Cur.Text()
		if a.Panes().Texts.Hang(tb).Rows.Bubble.Rows == 0 {
			t.Fatal("no bubble")
		}
		holdsTheView(t, a, func(row int) { tb.Buf.ScrollRow = row }, len(tb.Buf.Lines))
		total, _ := desk.BarRows(tb, a.Panes().Texts.Hang(tb))
		if got := held(a, 0, 0, 10000); len(got) != total {
			t.Errorf("%d rows, want %d", len(got), total)
		}
	})
	for _, split := range []bool{true, false} {
		a, tb, _, h := longDeletionDiff(t, split)
		holdsTheView(t, a, func(row int) { a.Scroll().To(tb, row, 0) }, 100-h)
	}
	t.Run("a preview", func(t *testing.T) {
		a, _, _ := coreWithPreview(t, "# T\n\na\n\n![](a.png)\n\nb\n\nc\n\nd\n\ne\n\nf\n\ng\n")
		tb := a.Facts().Cur.Text()
		a.Panes().Previews.Pane(tb, 30, 10) // where the cursor is
		holdsTheView(t, a, func(row int) { tb.Preview().ScrollTo(row) }, 8)
	})
}

// A UI that scrolls by itself says a display row: it is at the top after that.
func TestScrollTextToADisplayRow(t *testing.T) {
	a, tb, dv, h := longDeletionDiff(t, true)
	for row := range len(dv.Rows()) - h {
		a.Scroll().To(tb, row, 3)
		if top := a.Scroll().Top(tb); top != row || tb.Buf.ScrollCol != 3 {
			t.Fatalf("row %d: top %d, column %d", row, top, tb.Buf.ScrollCol)
		}
	}
	b, fa, _ := tourApp(t)
	markCall(t, b, "add", fa, "3", "look")
	inside(b).Files.Open(fa)
	tb = b.Facts().Cur.Text()
	for row, top := range []int{0, 1, 2, 2, 4, 5} { // the note is no place to start: its line is
		if b.Scroll().To(tb, row, 0); b.Scroll().Top(tb) != top {
			t.Errorf("row %d: top %d, want %d", row, b.Scroll().Top(tb), top)
		}
	}
}

func TestWholeTrees(t *testing.T) {
	a, _ := explorerApp(t)
	inside(a).Explorer.Wheel(2, 1)
	r := testRoom(false)
	r.Whole = true
	files := a.Screen(r).Side.(view.Tree)
	if len(files.Nodes) != len(inside(a).Explorer.Flat()) || files.Top != 0 {
		t.Fatalf("%d nodes from %d, want all %d", len(files.Nodes), files.Top, len(inside(a).Explorer.Flat()))
	}
	a.SidePointer().PressNode(shape.TreeFiles, 0, false) // dir opens
	if n := len(a.Screen(r).Side.(view.Tree).Nodes); n != len(files.Nodes)+1 {
		t.Errorf("%d nodes after a press on the folder", n)
	}
	a.SidePointer().PressNode(shape.TreeFiles, 2, true)
	if tb := a.Facts().Cur.Tab; tb == nil || tb.Title() != "a.txt" || a.Facts().Focus != regions.FocusEditor {
		t.Errorf("a double press opened %v, focus %v", tb, a.Facts().Focus)
	}

	g, _ := gitDiffApp(t)
	*gitdiff.PartsForTest(inside(g).Desk.Diff()).Scroll = 1
	split := g.Screen(r).Side.(view.Split)
	changes := split.Second.(view.Tree)
	if len(changes.Nodes) != 2 || changes.Top != 0 {
		t.Fatalf("changes = %+v", changes)
	}
	g.SidePointer().PressNode(shape.TreeChanges, 1, false)
	if tb := g.Facts().Cur.Tab; tb == nil || tb.Title() != "new.txt" {
		t.Errorf("a press on the second change shows %v", tb)
	}
	g.SidePointer().PressNode(shape.TreeChanges, 9, false) // below the last one
	if g.Facts().Focus != regions.FocusChanges {
		t.Errorf("focus = %v", g.Facts().Focus)
	}
}

func TestPressAndDragOnText(t *testing.T) {
	a := newCoreWithText(t, "one two\n\tthree\nあいう\n")
	a.Regions().SetSizes(frame.Sizes{ScreenW: 80, ScreenH: 24, EditRows: 10, EditorCols: 60, TextCols: 40, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0})
	tb := a.Facts().Cur.Text()
	press := func(row, col int, word bool) buffer.Pos {
		if drag := a.TextPointer().Press(false, row, col, false, word); !drag {
			t.Errorf("a press at %d %d begins no drag", row, col)
		}
		return tb.Buf.Cur
	}
	for _, c := range []struct {
		row, col int
		want     buffer.Pos
	}{
		{row: 0, col: 4, want: buffer.Pos{Row: 0, Col: 4}},
		{row: 0, col: -2, want: buffer.Pos{Row: 0, Col: 0}}, // the line numbers
		{row: 1, col: 5, want: buffer.Pos{Row: 1, Col: 2}},  // a tab is four cells
		{row: 2, col: 2, want: buffer.Pos{Row: 2, Col: 1}},  // a wide character is two
		{row: 9, col: 0, want: buffer.Pos{Row: 3, Col: 0}},  // below the last line
	} {
		if got := press(c.row, c.col, false); got != c.want {
			t.Errorf("a press at %d %d puts the cursor at %+v, want %+v", c.row, c.col, got, c.want)
		}
	}
	press(0, 5, true)
	if s, e, ok := tb.Buf.Selection(); !ok || s.Col != 4 || e.Col != 7 {
		t.Errorf("a double press selects %+v %+v %v", s, e, ok)
	}
	press(0, 1, false)
	a.TextPointer().PointAt(1, 5, true)
	if s, e, ok := tb.Buf.Selection(); !ok || s != (buffer.Pos{Row: 0, Col: 1}) || e.Row != 1 {
		t.Errorf("a drag selects %+v %+v %v", s, e, ok)
	}
}

// In insert mode the cursor goes to the side of the character that the pointer is
// nearer to; in normal mode it stays on the character.
func TestPressBesideACharacter(t *testing.T) {
	a := newCoreWithText(t, "one two\n\tthree\nあいう\n")
	a.Regions().SetSizes(frame.Sizes{ScreenW: 80, ScreenH: 24, EditRows: 10, EditorCols: 60, TextCols: 40, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0})
	b := a.Facts().Cur.Text().Buf
	for _, c := range []struct {
		name           string
		row, col       int
		right          bool
		insert, normal int // the column of the cursor
	}{
		{name: "left half", row: 0, col: 4, right: false, insert: 4, normal: 4},
		{name: "right half", row: 0, col: 4, right: true, insert: 5, normal: 4},
		{name: "left half of the last one", row: 0, col: 6, right: false, insert: 6, normal: 6},
		{name: "right half of the last one", row: 0, col: 6, right: true, insert: 7, normal: 6},
		{name: "past the end", row: 0, col: 20, right: false, insert: 7, normal: 7},
		{name: "the line numbers", row: 0, col: -1, right: true, insert: 0, normal: 0},
		{name: "wide, left cell", row: 2, col: 2, right: true, insert: 1, normal: 1},
		{name: "wide, right cell", row: 2, col: 3, right: false, insert: 2, normal: 1},
		{name: "tab, left half", row: 1, col: 1, right: true, insert: 0, normal: 0},
		{name: "tab, right half", row: 1, col: 2, right: false, insert: 1, normal: 0},
	} {
		for mode, want := range map[editkeys.Mode]int{editkeys.Insert: c.insert, editkeys.Normal: c.normal} {
			inside(a).EditKeys.BackToNormal()
			if mode == editkeys.Insert {
				inside(a).EditKeys.StartInsert()
			}
			if a.TextPointer().Press(false, c.row, c.col, c.right, false); b.Cur != (buffer.Pos{Row: c.row, Col: want}) {
				t.Errorf("%s, %s: the cursor is at %+v, want column %d", c.name, mode.Label(), b.Cur, want)
			}
		}
	}

	inside(a).EditKeys.StartInsert()
	a.TextPointer().Press(false, 0, 2, true, true)
	if got := b.SelectedText(); got != "one" {
		t.Errorf("a double press on the right half of the last character selects %q", got)
	}
	a.TextPointer().Press(false, 0, 2, true, false)
	a.TextPointer().PointAt(0, 4, true)
	if got := b.SelectedText(); got != "e t" {
		t.Errorf("a drag from the right half selects %q", got)
	}
}

// A UI that scrolls by itself can show more than the core knows of: a press goes
// where it says, and only a drag stops at the edge of the view.
func TestPressOutOfTheView(t *testing.T) {
	a := newCoreWithText(t, strings.Repeat("some words in a line\n", 200))
	a.Regions().SetSizes(frame.Sizes{ScreenW: 80, ScreenH: 24, EditRows: 10, EditorCols: 60, TextCols: 14, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0})
	tb := a.Facts().Cur.Text()
	for _, c := range []struct {
		row, col int
		want     buffer.Pos
		word     bool // the pointer is on text: a second press selects the word
	}{
		{row: 10, col: 1, want: buffer.Pos{Row: 10, Col: 1}, word: true}, // the row under the last whole one
		{row: 150, col: 17, want: buffer.Pos{Row: 150, Col: 17}, word: true},
		{row: 3, col: 6, want: buffer.Pos{Row: 3, Col: 6}, word: true},
		{row: 999, col: 3, want: buffer.Pos{Row: 200, Col: 0}, word: false},
		{row: -4, col: 3, want: buffer.Pos{Row: 0, Col: 3}, word: false},
	} {
		if a.TextPointer().Press(false, c.row, c.col, false, false); tb.Buf.Cur != c.want {
			t.Errorf("a press at %d %d puts the cursor at %+v, want %+v", c.row, c.col, tb.Buf.Cur, c.want)
		}
		a.TextPointer().Press(false, c.row, c.col, false, true)
		if _, _, ok := tb.Buf.Selection(); ok != c.word {
			t.Errorf("a double press at %d %d selects %v, want %v", c.row, c.col, ok, c.word)
		}
	}
	a.TextPointer().Press(false, 2, 0, false, false)
	if a.TextPointer().PointAt(150, 90, true); tb.Buf.Cur != (buffer.Pos{Row: 9, Col: 9}) {
		t.Errorf("a drag out of the view puts the cursor at %+v", tb.Buf.Cur)
	}

	d, tb, _, _ := longDeletionDiff(t, true) // lines 20 to 59 of the base are gone
	d.Regions().SetSizes(frame.Sizes{ScreenW: 100, ScreenH: 30, EditRows: 20, EditorCols: 80, TextCols: 20, DiffBaseCols: 20, PopupPad: 0, PopupPadCols: 0})
	d.TextPointer().Press(true, 55, 6, false, false)
	if l := inside(d).Desk.DiffLeft(tb); l == nil || l.Buf.Cur != (buffer.Pos{Row: 55, Col: 6}) {
		t.Errorf("a press on row 55 puts the cursor of the base at %+v", l)
	}
	d.TextPointer().Press(false, 70, 6, false, false)
	if tb.Buf.Cur != (buffer.Pos{Row: 30, Col: 6}) {
		t.Errorf("a press on row 70 puts the cursor of the file at %+v", tb.Buf.Cur)
	}
}

// A press on the base side of a diff takes the cursor there.
func TestPressOnTheSidesOfADiff(t *testing.T) {
	a, tb, _, _ := longDeletionDiff(t, true)
	a.Regions().SetSizes(frame.Sizes{ScreenW: 100, ScreenH: 30, EditRows: 20, EditorCols: 80, TextCols: 40, DiffBaseCols: 39, PopupPad: 0, PopupPadCols: 0})
	a.Scroll().To(tb, 20, 0)
	a.TextPointer().Press(true, 25, 3, false, false)
	l := inside(a).Desk.DiffLeft(tb)
	if l == nil || l.Buf.Cur != (buffer.Pos{Row: 25, Col: 3}) {
		t.Fatalf("the cursor of the base is at %+v", l)
	}
	if at := a.Panes().Texts.AtBase(tb, l.Buf.Cur); at.Row != 25 || at.Col != 3 || at != a.Panes().Texts.Cursor(tb) {
		t.Errorf("the cursor is at %+v", at)
	}
	a.TextPointer().Press(false, 25, 3, false, false) // no line there: the next one
	if inside(a).Desk.DiffLeft(tb) != nil || tb.Buf.Cur.Row != 20 {
		t.Errorf("the cursor of the file is on line %d", tb.Buf.Cur.Row)
	}
}

// cardOn reports whether the open card is on the thread th.
func cardOn(a *editor, th *prdata.Thread) bool {
	c := a.Facts().Card
	return c != nil && c.Thread() == th
}

// The mark of a review thread takes a press, and a pointer that rests on it.
func TestPointerOnTheMarkOfAThread(t *testing.T) {
	a, tb, dv := prSidesApp(t, true)
	th := prdata.Thread{
		ID: "L10", Path: "a.txt", Lines: prline.Line(prline.Base, 10), Comments: nil, File: false, Resolved: false, Outdated: false, Pending: false,
	}
	*review.PartsForTest(inside(a).Review).Threads = append(*review.PartsForTest(inside(a).Review).Threads, &th)
	row, ok := dv.RowOf(th.Lines.End())
	if !ok {
		t.Fatal("no row has the thread")
	}
	mark := -textline.GutterWidthFor(len(dv.Old()))
	if drag := a.TextPointer().Press(true, row, mark, false, false); drag || !cardOn(a, &th) || a.Facts().CardByPointer {
		t.Errorf("a press on the mark: card %+v, drag %v", a.Facts().Card, drag)
	}
	a.PopupPointer().PressElsewhere()
	a.SetFocus(regions.FocusEditor)
	a.TextPointer().RestOnText(true, row, mark)
	if !cardOn(a, &th) || !a.Facts().CardByPointer {
		t.Errorf("resting on the mark: card %+v", a.Facts().Card)
	}
	a.TextPointer().RestOnText(true, row, 3)
	if a.Facts().CardShown {
		t.Error("the card stays after the pointer left the mark")
	}
	if a.TextPointer().Press(false, row, 0, false, false); a.Facts().CardShown || tb.Buf.Cur.Row != dv.Rows()[row].New {
		t.Errorf("a press beside it: card %+v, cursor %+v", a.Facts().Card, tb.Buf.Cur)
	}
}

func TestRestOnAWord(t *testing.T) {
	a := newCoreWithText(t, "one two\n")
	a.SetFocus(regions.FocusEditor)
	for _, c := range []struct {
		name     string
		row, col int
		waits    bool
	}{
		{name: "a word", row: 0, col: 5, waits: true},
		{name: "the same word", row: 0, col: 6, waits: false},
		{name: "past the line", row: 0, col: 9, waits: false},
		{name: "the word again", row: 0, col: 4, waits: true},
		{name: "the line numbers", row: 0, col: -1, waits: false},
	} {
		if effs := a.TextPointer().RestOnText(false, c.row, c.col); (len(effs) == 1) != c.waits {
			t.Errorf("%s: %#v", c.name, effs)
		}
	}
}
