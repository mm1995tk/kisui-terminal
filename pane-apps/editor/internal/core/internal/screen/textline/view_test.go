package textline_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/guide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// textBuffer is a buffer of src.
func textBuffer(src string) *buffer.Buffer {
	b := buffer.New()
	b.Lines = nil
	for l := range strings.SplitSeq(src, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	return b
}

// plainView is a View with indent guides unit columns apart and nothing else.
func plainView(unit int) textline.View {
	return textline.View{Unit: unit, Diags: nil, Point: nil, Under: hang.Rows{Notes: nil, Bubble: hang.Bubble{After: 0, Rows: 0}}}
}

// brightRows are the rows of src whose guide at column col is bright with the
// cursor at at.
func brightRows(t *testing.T, src string, at buffer.Pos, col int) []int {
	t.Helper()
	b := textBuffer(src)
	var rows []int
	for _, ln := range plainView(b.IndentWidth()).Lines(b, nil, guide.Around(b, nil, at), len(b.Lines)) {
		if len(ln.Bright) == 0 {
			continue
		}
		if !slices.Equal(ln.Bright, []int{col}) {
			t.Errorf("row %d bright = %v, want [%d]", ln.No, ln.Bright, col)
		}
		rows = append(rows, ln.No)
	}
	return rows
}

func TestLinesBrightenTheBlock(t *testing.T) {
	src := "impl X {\n" + // 0
		"    fn key(self) -> K {\n" + // 1
		"        let a = match self {\n" + // 2
		"            A => f(1),\n" + // 3
		"\n" + // 4
		"        };\n" + // 5
		"        g(a)\n" + // 6
		"    }\n" + // 7
		"}\n" // 8
	fn := []int{2, 3, 4, 5, 6}
	for _, c := range []struct {
		name string
		at   buffer.Pos
		col  int
		want []int
	}{
		{name: "on the opening brace", at: buffer.Pos{Row: 1, Col: 22}, col: 4, want: fn},
		{name: "after the opening brace", at: buffer.Pos{Row: 1, Col: 23}, col: 4, want: fn},
		{name: "on the closing brace", at: buffer.Pos{Row: 7, Col: 4}, col: 4, want: fn},
		{name: "in the block", at: buffer.Pos{Row: 6, Col: 8}, col: 4, want: fn},
		{name: "in a pair on one line", at: buffer.Pos{Row: 6, Col: 10}, col: 4, want: fn},
		{name: "on a bracket of a pair on one line", at: buffer.Pos{Row: 6, Col: 9}, col: 4, want: fn},
		{name: "in the inner block", at: buffer.Pos{Row: 3, Col: 12}, col: 8, want: []int{3, 4}},
		{name: "before the opening brace", at: buffer.Pos{Row: 1, Col: 4}, col: 0, want: []int{1, 2, 3, 4, 5, 6, 7}},
		{name: "outside every block", at: buffer.Pos{Row: 0, Col: 0}, col: 0, want: nil},
		{name: "past the last line", at: buffer.Pos{Row: 99, Col: 0}, col: 0, want: nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := brightRows(t, src, c.at, c.col); !slices.Equal(got, c.want) {
				t.Errorf("bright rows = %v, want %v", got, c.want)
			}
		})
	}
	if got := brightRows(t, "f {\n    a\n", buffer.Pos{Row: 1, Col: 4}, 0); got != nil {
		t.Errorf("a brace that is not closed lights %v", got)
	}
}

// rowsOf is lines as text: the line numbers, "~" for a note and "-" for a blank.
func rowsOf(lines []textline.Line) string {
	var out []string
	for _, l := range lines {
		switch {
		case l.Blank:
			out = append(out, "-")
		case l.Note != "":
			out = append(out, "~"+l.Note)
		default:
			out = append(out, fmt.Sprint(l.No))
		}
	}
	return strings.Join(out, " ")
}

// The rows that hang under a line take the place of the lines below them, and
// no more rows are made than the pane is high.
func TestLinesWithRowsUnderThem(t *testing.T) {
	b := textBuffer("a\nb\nc\nd")
	b.ScrollRow = 1
	v := plainView(0)
	v.Under = hang.Rows{Notes: map[int]string{0: "above", 1: "n"}, Bubble: hang.Bubble{After: 1, Rows: 2}}
	v.Point = &[2]int{2, 2}
	for h, want := range []string{"", "1", "1 ~n", "1 ~n -", "1 ~n - -", "1 ~n - - 2", "1 ~n - - 2 3", "1 ~n - - 2 3"} {
		if got := rowsOf(v.Lines(b, nil, nil, h)); got != want {
			t.Errorf("%d rows high: %q, want %q", h, got, want)
		}
	}
	lines := v.Lines(b, nil, nil, 9)
	if !lines[0].HasMark(style.MarkNote) || lines[4].HasMark(style.MarkNote) {
		t.Errorf("marks: %v, %v", lines[0].Marks, lines[4].Marks)
	}
	if lines[0].Point || !lines[4].Point || lines[5].Point {
		t.Error("the lines pointed at are not the ones lit")
	}
	if lines[0].Guides != nil || lines[0].Indent != 0 {
		t.Error("guides without a unit")
	}
}

// A line shows the most severe diagnostic that starts on it; one that goes on
// from an earlier line only underlines it.
func TestDiagnosticsOnLines(t *testing.T) {
	diag := func(from, to lspdata.Position, sev int, text string) lspdata.Diagnostic {
		return lspdata.Diagnostic{
			Range:           lspdata.Range{Start: from, End: to},
			Severity:        sev,
			Message:         text,
			Source:          "",
			Code:            nil,
			Data:            nil,
			CodeDescription: nil,
		}
	}
	b := textBuffer("😀ab\ncd")
	v := plainView(0)
	v.Diags = []lspdata.Diagnostic{
		diag(lspdata.Position{Line: 0, Character: 2}, lspdata.Position{Line: 0, Character: 2}, 2, "warning"),
		diag(lspdata.Position{Line: 0, Character: 3}, lspdata.Position{Line: 1, Character: 1}, 0, "error"),
	}
	lines := v.Lines(b, nil, nil, 2)
	want := []textline.Diagnostic{
		{Start: 1, End: 2, Severity: lspdata.SeverityWarning, Message: "warning", Cont: false}, // an empty range is one rune
		{Start: 2, End: 4, Severity: lspdata.SeverityError, Message: "error", Cont: false},     // the end of the line is in it
	}
	if !slices.Equal(lines[0].Diag, want) {
		t.Errorf("line 0: %+v, want %+v", lines[0].Diag, want)
	}
	if d, ok := textline.HeadDiagnostic(lines[0].Diag); !ok || d.Message != "error" || lines[0].Marks[0].Style != style.StyleDiagError {
		t.Errorf("head = %+v (%v), marks %v", d, ok, lines[0].Marks)
	}
	if want := []textline.Diagnostic{{Start: 0, End: 1, Severity: lspdata.SeverityError, Message: "error", Cont: true}}; !slices.Equal(lines[1].Diag, want) {
		t.Errorf("line 1: %+v, want %+v", lines[1].Diag, want)
	}
	if _, ok := textline.HeadDiagnostic(lines[1].Diag); ok || len(lines[1].Marks) != 0 {
		t.Error("a line that a diagnostic goes on to shows it as its own")
	}
}
