package guide_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/guide"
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

// Brackets in strings and comments are not those of a block.
func TestAroundSkipsQuoted(t *testing.T) {
	b := textBuffer("f {\n    '}'\n    a\n}")
	str := theme.Current().Syntax.String
	colors := [][]string{nil, {"", "", "", "", str, str, str}, nil, nil}
	got := guide.Around(b, colors, buffer.Pos{Row: 2, Col: 4})
	if got == nil || *got != (guide.Block{Open: 0, Close: 3, Col: 0}) {
		t.Errorf("block = %+v", got)
	}
}

func BenchmarkAround(bench *testing.B) {
	src := "f {\n"
	for range 20000 {
		src += "    g(a[1], func() { return b(2) })\n"
	}
	b := textBuffer(src + "}")
	for bench.Loop() {
		guide.Around(b, nil, buffer.Pos{Row: 20000, Col: 4})
	}
}

// Pairs that nest deeply on one line take time in proportion to the line, not
// to the depth times the line.
func TestAroundDeepOnOneLine(t *testing.T) {
	const depth = 32000
	line := strings.Repeat("[", depth) + strings.Repeat("]", depth)
	at := buffer.Pos{Row: 1, Col: 4 + depth}
	for _, c := range []struct {
		name string
		src  string
		want guide.Block // the zero block: none
	}{
		{name: "alone", src: "\n    " + line + "\n", want: guide.Block{Open: 0, Close: 0, Col: 0}},
		{name: "in a block", src: "f {\n    " + line + "\n}", want: guide.Block{Open: 0, Close: 2, Col: 0}},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := textBuffer(c.src)
			start := time.Now()
			got := guide.Around(b, nil, at)
			if d := time.Since(start); d > 50*time.Millisecond {
				t.Errorf("took %v", d)
			}
			if got == nil && c.want != (guide.Block{Open: 0, Close: 0, Col: 0}) || got != nil && *got != c.want {
				t.Errorf("block = %+v, want %+v", got, c.want)
			}
		})
	}
}

// The guides of a line are as deep as its indent, one for each level of it, and
// a blank line's as deep as the deeper of the lines around it.
func TestWidthAndCols(t *testing.T) {
	b := textBuffer("a\n    b\n\n        c\n\n")
	line := func(i int) []rune { return b.Lines[i] }
	for row, want := range []int{0, 4, 8, 8, 8, 8} {
		if got := guide.Width(len(b.Lines), line, row, b.TabWidth()); got != want {
			t.Errorf("width of row %d = %d, want %d", row, got, want)
		}
	}
	if got := guide.Cols(8, 4); !slices.Equal(got, []int{0, 4}) {
		t.Errorf("columns = %v", got)
	}
	if got := guide.Cols(0, 4); got != nil {
		t.Errorf("columns of a line with no indent = %v", got)
	}
	b = textBuffer("\t\tb")
	b.SetIndent("", 2)
	if got := guide.Width(len(b.Lines), line, 0, b.TabWidth()); got != 4 {
		t.Errorf("width of two tabs of two = %d, want 4", got)
	}
}
