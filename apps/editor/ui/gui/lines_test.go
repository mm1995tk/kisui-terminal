package gui

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
)

// maker makes the lines of a text of a pane that is on side of a diff.
func maker(side core.DiffSide) lineMaker {
	t := core.Text{
		ID: "", Head: core.Bar{Left: nil, Short: nil, Tail: nil, Right: nil, Bg: "", Shrink: 0, Give: ""},
		View: core.Viewport{Rows: 0, Cols: 0, Total: 0, Top: 0, Left: 0}, From: 0, Lines: nil, Edit: nil, Side: side, Dim: false, Images: nil, Bar: nil,
	}
	return lineMaker{text: t, popup: false, selected: nil}
}

// row is line no with text, changed by the functions of as.
func row(no int, text string, as ...func(*core.PaneLine)) core.PaneLine {
	l := core.PaneLine{
		No:    no,
		Spans: []core.Span{{Text: text, Style: "", Bg: "", Bold: false, Italic: false, Underline: false, Strike: false, Link: ""}},
		Marks: nil, Diag: nil, Guides: nil, Bright: nil, Blank: false, Words: nil, Indent: 0, Dim: false, Point: false, Right: nil, Rule: false, Note: "",
	}
	for _, f := range as {
		f(&l)
	}
	return l
}

func dimmed(l *core.PaneLine)  { l.Dim = true }
func pointed(l *core.PaneLine) { l.Point = true }

func marked(kind core.MarkKind) func(*core.PaneLine) {
	return func(l *core.PaneLine) { l.Marks = []core.Mark{{Kind: kind, Style: core.StyleMark}} }
}

// The window counts no characters: what it gets is in cells.
func TestLineIsInCells(t *testing.T) {
	got := maker(core.SideNew).line(row(3, "a\tあ\x1bb", func(l *core.PaneLine) {
		l.Diag = []core.LineDiagnostic{{Start: 2, End: 3, Severity: 1, Message: "bad\nmore", Cont: false}}
		l.Words = []core.Cols{{Start: 1, End: 4}}
	}))
	if want := "a   あ␛b"; got.Spans[0].Text != want || got.W != 8 {
		t.Errorf("the text is %q of %d cells, want %q of 8", got.Spans[0].Text, got.W, want)
	}
	if want := []mark{{From: 4, To: 6, Color: core.DiagStyle(1)}}; !slices.Equal(got.Under, want) {
		t.Errorf("underlined %v, want %v", got.Under, want)
	}
	if want := []mark{{From: 1, To: 7, Color: core.StyleDiffAddWordBg}}; !slices.Equal(got.Marked, want) {
		t.Errorf("marked %v, want %v", got.Marked, want)
	}
	if got.After == nil || got.After.Text != "● bad" {
		t.Errorf("after the line is %v", got.After)
	}
}

// A line of a minified file is cut, and says so.
func TestLongLineIsCut(t *testing.T) {
	got := maker(core.SideNone).line(row(0, strings.Repeat("あ", maxRunes+1)))
	if !got.Cut || got.W != 2*maxRunes {
		t.Errorf("cut %v at %d cells", got.Cut, got.W)
	}
	if got := maker(core.SideNone).line(row(0, strings.Repeat("a", maxRunes))); got.Cut {
		t.Error("a line that fits is cut")
	}
}

func TestLooksOfLines(t *testing.T) {
	for _, c := range []struct {
		name string
		side core.DiffSide
		in   core.PaneLine
		want string
	}{
		{name: "added", side: core.SideNew, in: row(4, "x", marked(core.MarkAdded)), want: `{"no":4,"w":1,"t":[{"s":"x"}],"bg":"diff.add.bg"}`},
		{name: "deleted", side: core.SideUnified, in: row(4, "x", marked(core.MarkDeleted)), want: `{"no":4,"w":1,"t":[{"s":"x"}],"bg":"diff.del.bg","sign":{"s":"-","fg":"diff.del.sign"},"fixed":true}`},
		{name: "drifted", side: core.SideOld, in: row(4, "x", marked(core.MarkDeleted), dimmed), want: `{"no":4,"w":1,"t":[{"s":"x","fg":"dim"}],"bg":"side.bg","sign":{"s":"-","fg":"dim"}}`},
		{name: "changed outside a diff", side: core.SideNone, in: row(4, "x", marked(core.MarkAdded)), want: `{"no":4,"w":1,"t":[{"s":"x"}]}`},
		{name: "thread", side: core.SideNone, in: row(4, "x", marked(core.MarkThread)), want: `{"no":4,"w":1,"t":[{"s":"x"}],"sign":{"s":"●","fg":"mark"}}`},
		{name: "point", side: core.SideNone, in: row(1, "x", pointed), want: `{"no":1,"w":1,"t":[{"s":"x"}],"bg":"point.bg","sign":{"s":"▌","fg":"point"}}`},
		{name: "blank", side: core.SideOld, in: row(-1, "", func(l *core.PaneLine) { l.Blank = true }), want: `{"no":-1,"w":0,"bg":"side.bg"}`},
	} {
		b, err := json.Marshal(maker(c.side).line(c.in))
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != c.want {
			t.Errorf("%s: %s, want %s", c.name, b, c.want)
		}
	}
}
