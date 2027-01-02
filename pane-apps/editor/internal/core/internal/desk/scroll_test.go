package desk_test

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// longText is a desk whose open file has 100 lines, "word 0" and so on, and its tab.
func longText(t *testing.T) (*desk.State, *desk.Tab) {
	t.Helper()
	s, paths := newDesk(t, "first.txt")
	p := filepath.Join(filepath.Dir(paths[0]), "long.md")
	write(t, p, strings.TrimSuffix(strings.Repeat("some words\n", 100), "\n"))
	open(t, s, p)
	return s, s.CurText()
}

// sight is an editor of 40 columns by 20 rows, with the rows of under under the lines.
func sight(gen int, under hang.Rows) desk.Sight {
	return desk.Sight{
		Sizes: frame.Sizes{
			ScreenW: 40, ScreenH: 22, EditRows: 20, EditorCols: 40, TextCols: 40, DiffBaseCols: 40,
			PopupPad: 0, PopupPadCols: 0,
		},
		Hang: desk.Hang{Rows: under, Gen: gen},
	}
}

// notes is a note under each of lines.
func notes(lines ...int) hang.Rows {
	r := hang.Rows{Notes: map[int]string{}, Bubble: hang.Bubble{After: 0, Rows: 0}}
	for _, l := range lines {
		r.Notes[l] = "note"
	}
	return r
}

func TestMaxScrollRow(t *testing.T) {
	cases := []struct{ n, h, want int }{{n: 100, h: 20, want: 80}, {n: 5, h: 20, want: 0}, {n: 20, h: 20, want: 0}, {n: 21, h: 20, want: 1}, {n: 10, h: 0, want: 9}, {n: 0, h: 0, want: 0}}
	for _, c := range cases {
		if got := desk.MaxScrollRow(c.n, c.h); got != c.want {
			t.Errorf("MaxScrollRow(%d, %d) = %d, want %d", c.n, c.h, got, c.want)
		}
	}
}

// The wheel stops with the last row on the bottom, whatever hangs under the lines, and
// leaves the cursor.
func TestWheelStops(t *testing.T) {
	s, tb := longText(t)
	for name, c := range map[string]struct {
		under hang.Rows
		end   int
	}{"plain": {under: notes(), end: 80}, "two notes at the end": {under: notes(97, 98), end: 82}} {
		v := sight(0, c.under)
		if s.Wheel(1000, v); tb.Buf.ScrollRow != c.end || tb.Buf.Cur.Row != 0 {
			t.Errorf("%s: scrolled to %d with the cursor on %d, want %d and 0", name, tb.Buf.ScrollRow, tb.Buf.Cur.Row, c.end)
		}
		if s.Wheel(-1000, v); tb.Buf.ScrollRow != 0 {
			t.Errorf("%s: back at %d", name, tb.Buf.ScrollRow)
		}
	}
}

// The wheel over a preview shown alone scrolls the preview.
func TestWheelOfThePreview(t *testing.T) {
	s, tb := longText(t)
	s.NextPreview(tb)
	if s.FullPreview(tb) {
		t.Error("the text is beside the preview first")
	}
	s.NextPreview(tb)
	if !s.FullPreview(tb) || tb.Preview().Mode() != markdown.PreviewFull {
		t.Fatal("the preview is not alone")
	}
	if s.Wheel(3, sight(0, notes())); tb.Buf.ScrollRow != 0 || tb.Preview().Top() != 3 {
		t.Errorf("text at %d, preview at %d", tb.Buf.ScrollRow, tb.Preview().Top())
	}
}

// A frame follows the cursor only when it was asked to, but a cursor that was in view
// stays in it when notes push it down.
func TestFit(t *testing.T) {
	s, tb := longText(t)
	v := sight(0, notes())
	s.Fit(tb, v)
	tb.Buf.GotoLine(51)
	if s.Fit(tb, v); tb.Buf.ScrollRow != 0 {
		t.Errorf("scrolled to %d with nothing asked", tb.Buf.ScrollRow)
	}
	s.Follow()
	if s.Fit(tb, v); tb.Buf.ScrollRow != 34 || s.Follows() {
		t.Errorf("scrolled to %d, want 34; still following: %v", tb.Buf.ScrollRow, s.Follows())
	}
	pushed := sight(1, notes(35, 36, 37, 38, 39, 40))
	if s.Fit(tb, pushed); tb.Buf.ScrollRow != 36 {
		t.Errorf("notes above the cursor: scrolled to %d, want 36", tb.Buf.ScrollRow)
	}
	s.ScrollTo(tb, 0, 0, pushed) // the person looks elsewhere
	s.Fit(tb, pushed)
	if s.Fit(tb, sight(2, notes(1))); tb.Buf.ScrollRow != 0 {
		t.Errorf("a cursor out of view pulled the view to %d", tb.Buf.ScrollRow)
	}
}

func TestShowMatch(t *testing.T) {
	s, tb := longText(t)
	v := sight(0, notes())
	for _, c := range []struct{ row, want int }{
		{row: 15, want: 0},  // in view
		{row: 50, want: 40}, // below: to the middle
		{row: 45, want: 35}, // under the box over the first 9 rows
		{row: 46, want: 35}, // in view again
	} {
		if s.ShowMatch(tb, c.row, 9, v); tb.Buf.ScrollRow != c.want {
			t.Errorf("line %d: scrolled to %d, want %d", c.row, tb.Buf.ScrollRow, c.want)
		}
	}
}

// Lines that something points at are in view with the room under them, and the first of
// them always is.
func TestPlaceAt(t *testing.T) {
	s, tb := longText(t)
	v := sight(0, notes())
	for _, c := range []struct{ start, end, bubble, want int }{
		{start: 30, end: 31, bubble: 4, want: 27},
		{start: 30, end: 45, bubble: 6, want: 30}, // the first line stays in view
		{start: 99, end: 99, bubble: 0, want: 80},
	} {
		s.PlaceAt(tb, c.start, c.end, c.bubble, v)
		if tb.Buf.ScrollRow != c.want || tb.Buf.Cur.Row != c.start {
			t.Errorf("%+v: scrolled to %d, cursor on %d", c, tb.Buf.ScrollRow, tb.Buf.Cur.Row)
		}
	}
	var none desk.Sight
	if s.PlaceAt(tb, 5, 5, 0, none); !s.Follows() {
		t.Error("with no size yet, the view follows the cursor later")
	}
}

func TestHalfPage(t *testing.T) {
	s, tb := longText(t)
	v := sight(0, notes())
	if v.Page() != 18 {
		t.Fatalf("a page is %d rows", v.Page())
	}
	down, keep := editkeys.HalfPage{Dir: 1, Extend: false, Keep: false}, editkeys.HalfPage{Dir: 1, Extend: false, Keep: true}
	s.HalfPage(tb, down, v)
	s.HalfPage(tb, down, v)
	if tb.Buf.Cur.Row != 18 || tb.Buf.ScrollRow != 8 { // the line in the middle
		t.Errorf("cursor on %d, scrolled to %d", tb.Buf.Cur.Row, tb.Buf.ScrollRow)
	}
	s.HalfPage(tb, keep, v)
	if tb.Buf.Cur.Row != 20 || tb.Buf.ScrollRow != 17 { // pushed along the margin
		t.Errorf("keeping: cursor on %d, scrolled to %d", tb.Buf.Cur.Row, tb.Buf.ScrollRow)
	}
	tb.Buf.GotoLine(100)
	if s.ScrollLine(tb, editkeys.ScrollLine{Buf: tb.Buf, Dir: 1, Extend: false, Keep: false}, v) {
		t.Error("it moved past the end of the file")
	}
}

func TestPointAt(t *testing.T) {
	s, tb := longText(t)
	v := sight(0, notes(2))
	for _, c := range []struct {
		row, col int
		at       buffer.Pos
		on       bool
	}{
		{row: 1, col: 5, at: buffer.Pos{Row: 1, Col: 5}, on: true},
		{row: 3, col: 5, at: buffer.Pos{Row: 2, Col: 5}, on: false}, // the note under line 2
		{row: 4, col: 5, at: buffer.Pos{Row: 3, Col: 5}, on: true},
		{row: 4, col: -2, at: buffer.Pos{Row: 3, Col: 0}, on: false}, // the line numbers
		{row: 500, col: 0, at: buffer.Pos{Row: 99, Col: 0}, on: false},
	} {
		b, on := s.PointAt(tb, c.row, c.col, false, v)
		if b != tb.Buf || tb.Buf.Cur != c.at || on != c.on {
			t.Errorf("%d,%d: cursor %v, on text %v", c.row, c.col, tb.Buf.Cur, on)
		}
	}
	s.PointAt(tb, 1, 0, false, v)
	if s.PointAt(tb, 40, 2, true, v); tb.Buf.Cur.Row != 18 { // the last row in view: 19 lines and a note
		t.Errorf("a drag below the view: cursor on %d", tb.Buf.Cur.Row)
	}
	if pos, word, ok := s.WordAt(tb, 4, 6, v.Hang); !ok || pos.Row != 3 || word.Start != 5 || word.End != 10 {
		t.Errorf("word %v at %v, %v", word, pos, ok)
	}
	for _, at := range [][2]int{{3, 6}, {4, 10}, {4, -1}, {500, 0}} {
		if _, _, ok := s.WordAt(tb, at[0], at[1], v.Hang); ok {
			t.Errorf("a word at %v", at)
		}
	}
}

func TestPressBar(t *testing.T) {
	s, tb := longText(t)
	v := sight(0, notes(0, 1, 2))
	if total, top := desk.BarRows(tb, v.Hang); total != 103 || top != 0 {
		t.Errorf("%d rows from %d", total, top)
	}
	if s.PressBar(tb, 19, v); tb.Buf.ScrollRow != 80 {
		t.Errorf("the last cell: scrolled to %d", tb.Buf.ScrollRow)
	}
	if s.PressBar(tb, 20, v); tb.Buf.ScrollRow != 80 {
		t.Errorf("past the bar: scrolled to %d", tb.Buf.ScrollRow)
	}
	if s.PressBar(tb, 0, v); tb.Buf.ScrollRow != 0 {
		t.Errorf("the first cell: scrolled to %d", tb.Buf.ScrollRow)
	}
}
