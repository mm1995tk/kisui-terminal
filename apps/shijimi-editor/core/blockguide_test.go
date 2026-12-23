package core

import (
	"slices"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
)

// brightRows are the rows of src whose guide at column col is bright with the
// cursor at at.
func brightRows(t *testing.T, src string, at buffer.Pos, col int) []int {
	t.Helper()
	tb := paneTab(src)
	p := BuildTextPane(tb, 80, len(tb.Buf.Lines), PaneOpts{
		cursorAt:     at,
		extras:       nil,
		IndentGuides: true,
		title:        nil,
		diags:        nil,
		point:        nil,
		marks:        nil,
	})
	var rows []int
	for _, ln := range p.Lines {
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

func TestCursorBlockGuide(t *testing.T) {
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

// Brackets in strings and comments are not those of a block.
func TestCursorBlockSkipsQuoted(t *testing.T) {
	tb := paneTab("f {\n    '}'\n    a\n}")
	str := CurTheme.Syntax.String
	colors := [][]string{nil, {"", "", "", "", str, str, str}, nil, nil}
	got := cursorBlock(tb.Buf, colors, buffer.Pos{Row: 2, Col: 4})
	if got == nil || *got != (guideBlock{open: 0, close: 3, col: 0}) {
		t.Errorf("block = %+v", got)
	}
}

func BenchmarkCursorBlock(b *testing.B) {
	src := "f {\n"
	for range 20000 {
		src += "    g(a[1], func() { return b(2) })\n"
	}
	tb := paneTab(src + "}")
	for b.Loop() {
		cursorBlock(tb.Buf, nil, buffer.Pos{Row: 20000, Col: 4})
	}
}
