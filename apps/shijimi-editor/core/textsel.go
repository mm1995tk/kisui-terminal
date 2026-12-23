package core

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/cells"
)

// Text picked with the mouse in a pane that is not the editor (the Markdown
// preview, previewsel.go): the cells the drag went over, as rows and columns
// of what the pane shows.

// TextPos is a cell of the shown text: row indexes the whole text, so it stays
// on the same text while the view scrolls.
type TextPos struct{ Row, Col int }

func (p TextPos) less(q TextPos) bool {
	return p.Row < q.Row || p.Row == q.Row && p.Col < q.Col
}

// TextSel is the picked text. A is where the drag started and B where it is
// now; both cells are included.
type TextSel struct {
	On       bool // something is selected and drawn
	Dragging bool
	A, B     TextPos
}

func (s TextSel) ordered() (TextPos, TextPos) {
	if s.B.less(s.A) {
		return s.B, s.A
	}
	return s.A, s.B
}

// snapCols widens the columns [c0, c1) to whole characters of plain.
func snapCols(plain string, c0, c1 int) (int, int) {
	x := 0
	s0, s1 := c0, c1
	for _, w := range cells.Graphemes(plain) {
		if x < c0 && x+w > c0 {
			s0 = x
		}
		if x < c1 && x+w > c1 {
			s1 = x + w
		}
		x += w
	}
	return s0, s1
}

// rowCols returns the columns [s0, s1) of row i that are selected; s0 == s1
// when none are.
func (s TextSel) rowCols(i int, plain string, w int) (int, int) {
	if !s.On {
		return 0, 0
	}
	a, b := s.ordered()
	if i < a.Row || i > b.Row {
		return 0, 0
	}
	c0, c1 := 0, w
	if i == a.Row {
		c0 = a.Col
	}
	if i == b.Row {
		c1 = b.Col + 1
	}
	return snapCols(plain, c0, c1)
}

// MarkRow draws the columns [s0, s1) of the row reversed, keeping its colors.
func MarkRow(row string, w, s0, s1 int) string {
	if s0 >= s1 {
		return row
	}
	mid := ansi.Cut(row, s0, s1)
	for _, reset := range []string{"\x1b[m", "\x1b[0m"} {
		mid = strings.ReplaceAll(mid, reset, reset+"\x1b[7m")
	}
	return ansi.Cut(row, 0, s0) + "\x1b[7m" + mid + "\x1b[27m" + ansi.Cut(row, s1, w)
}

// CutCols returns the characters of plain that cover columns [c0, c1).
func CutCols(plain string, c0, c1 int) string {
	var sb strings.Builder
	x := 0
	for ch, w := range cells.Graphemes(plain) {
		if x < c1 && x+w > c0 {
			sb.WriteString(ch)
		}
		x += w
	}
	return sb.String()
}
