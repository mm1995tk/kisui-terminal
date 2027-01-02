package shapes_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/shapes"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// maxRunes is where a line is cut.
const maxRunes = 4000

// maker makes the lines of a text of a pane that is on side of a diff.
func maker(side core.DiffSide) shapes.Liner {
	t := core.Text{
		ID: "", Head: core.Bar{Left: nil, Short: nil, Tail: nil, Right: nil, Bg: "", Shrink: 0, Give: "", Keys: nil, Choice: nil},
		View: core.Viewport{Rows: 0, Cols: 0, Total: 0, Top: 0, Left: 0}, From: 0, Lines: nil, Edit: nil, Side: side, Dim: false, Images: nil, Bar: nil,
		Start: nil,
	}
	return shapes.Liner{Text: t, Popup: false, Selected: nil}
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
	got := maker(core.SideNew).Line(row(3, "a\tあ\x1bb", func(l *core.PaneLine) {
		l.Diag = []core.LineDiagnostic{{Start: 2, End: 3, Severity: 1, Message: "bad\nmore", Cont: false}}
		l.Words = []core.Cols{{Start: 1, End: 4}}
	}))
	if want := "a   あ␛b"; got.Spans[0].Text != want || got.W != 8 {
		t.Errorf("the text is %q of %d cells, want %q of 8", got.Spans[0].Text, got.W, want)
	}
	if want := []schema.Mark{{From: 4, To: 6, Color: core.DiagStyle(1)}}; !slices.Equal(got.Under, want) {
		t.Errorf("underlined %v, want %v", got.Under, want)
	}
	if want := []schema.Mark{{From: 1, To: 7, Color: core.StyleDiffAddWordBg}}; !slices.Equal(got.Marked, want) {
		t.Errorf("marked %v, want %v", got.Marked, want)
	}
	if got.After == nil || got.After.Text != "● bad" {
		t.Errorf("after the line is %v", got.After)
	}
}

// A line of a minified file is cut, and says so.
func TestLongLineIsCut(t *testing.T) {
	got := maker(core.SideNone).Line(row(0, strings.Repeat("あ", maxRunes+1)))
	if !got.Cut || got.W != 2*maxRunes {
		t.Errorf("cut %v at %d cells", got.Cut, got.W)
	}
	if got := maker(core.SideNone).Line(row(0, strings.Repeat("a", maxRunes))); got.Cut {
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
		b, err := json.Marshal(maker(c.side).Line(c.in))
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != c.want {
			t.Errorf("%s: %s, want %s", c.name, b, c.want)
		}
	}
}

// The window has an element for each mark: of a line that is cut it gets those on the
// text that it has, and the match that the text is at, and matches that touch are one.
func TestMatchesOfALongLine(t *testing.T) {
	const n = 3 * maxRunes
	line := func(every, now int) schema.Line {
		var found []core.TextFound
		for i := 0; i < n; i += every {
			found = append(found, core.TextFound{Row: 0, Cols: core.Cols{Start: i, End: i + 1}, Now: i == now})
		}
		lm := maker(core.SideNone)
		edit := core.TextEdit{
			CurLine: 0, Lit: false, Cursors: nil, Selections: nil, Cursor: "", Focused: false, Relative: false, Numbers: 1, TabWidth: core.UsualTabWidth, Found: found,
		}
		lm.Text.Edit = &edit
		return lm.Line(row(0, strings.Repeat("a", n)))
	}
	if got, want := line(1, 2).Marked, []schema.Mark{
		{From: 0, To: 2, Color: core.StyleMatch}, {From: 2, To: 3, Color: core.StyleMatchNow}, {From: 3, To: maxRunes, Color: core.StyleMatch},
	}; !slices.Equal(got, want) {
		t.Errorf("each character: marked %v, want %v", got, want)
	}
	got := line(2, n-2).Marked
	if last := (schema.Mark{From: n - 2, To: n - 1, Color: core.StyleMatchNow}); len(got) != maxRunes/2+1 || got[len(got)-1] != last {
		t.Errorf("each other one: %d marks, the last %v", len(got), got[len(got)-1])
	}
}

// A tab is as wide as the text says, to the next of its stops.
func TestTabsOfAWidth(t *testing.T) {
	lm := maker(core.SideNone)
	edit := core.TextEdit{
		CurLine: 0, Lit: false, Cursors: nil, Selections: nil, Cursor: "", Focused: false, Relative: false, Numbers: 1, TabWidth: 2, Found: nil,
	}
	lm.Text.Edit = &edit
	got := lm.Line(row(0, "\ta\tb"))
	if want := "  a b"; got.W != len(want) || len(got.Spans) != 1 || got.Spans[0].Text != want {
		t.Errorf("drawn as %+v, want %q", got, want)
	}
}
