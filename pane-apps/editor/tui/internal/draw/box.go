package draw

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// Box is a popup as it is drawn: its rows and where its top-left corner is on the
// screen. Its methods find what the pointer is on, with the layout Popup draws: the
// text of a popup in a frame begins after a border and a blank cell.
type Box struct {
	Rows []string
	X, Y int
	Of   core.Popup
}

const textX, textY = 2, 1 // where the text begins in the box

// Has reports whether the screen cell (x, y) is on b.
func (b Box) Has(x, y int) bool {
	return x >= b.X && x < b.X+BoxWidth(b.Rows) && y >= b.Y && y < b.Y+len(b.Rows)
}

// TextPos is the cell of the text of b under the screen cell (x, y): its line among
// all the lines and its column. A cell that is not on the text is brought to the
// nearest one in view, so that a drag past the edge of the box stops at the edge.
func (b Box) TextPos(x, y int) (row, col int) {
	t, _ := textOf(b.Of)
	row = t.View.Top + core.Clamp(y-b.Y-textY, 0, t.View.Rows-1)
	return min(row, max(t.View.Total-1, 0)), core.Clamp(x-b.X-textX, 0, t.View.Cols-1)
}

// lineAt is the line of the text of b on the screen row y.
func (b Box) lineAt(y int) (l core.PaneLine, t core.Text, ok bool) {
	t, ok = textOf(b.Of)
	if i := y - b.Y - textY; ok && i >= 0 && i < len(t.Lines) {
		return t.Lines[i], t, true
	}
	return l, t, false
}

// Action is the operation of the button under the screen cell (x, y), "" when there
// is none. In a line with something at its right end, the first button takes all the
// rest of the line, from one border of the box to the other.
func (b Box) Action(x, y int) string {
	l, t, ok := b.lineAt(y)
	if !ok || !b.Has(x, y) || len(l.Right) == 0 {
		return ""
	}
	_, right := fitLine(l, t.View.Cols)
	if s, ok := spanAt(right, x-b.X-textX-(t.View.Cols-spansWidth(right))); ok {
		return action(s)
	}
	return action(l.Spans[0])
}

// Answer is which answer of the question b (PopupConfirm) is under the screen cell
// (x, y); ok is false when none is.
func (b Box) Answer(x, y int) (i int, ok bool) {
	list, _ := b.Of.Body[0].(core.List)
	if !b.Has(x, y) {
		return 0, false
	}
	at := b.X
	for i, it := range list.Items {
		from := at + keyGap(i)
		if at += keyCells(i, it); x >= from && x < at {
			return i, true
		}
	}
	return 0, false
}

// FindItem is the item of the find box b under the cell x of its row: the place of its
// list among those of the box, and its own in the list; ok is false when there is none.
func (b Box) FindItem(x int) (list, item int, ok bool) {
	at, parts := findParts(b.Of, BoxWidth(b.Rows))
	x -= b.X
	for _, v := range parts {
		l, isList := v.(core.List)
		cell := at
		for i, it := range l.Items {
			from := cell + keyGap(i)
			if cell += keyCells(i, it); x >= from && x < cell {
				return list, i, true
			}
		}
		at += partCells(v)
		if isList {
			list++
		}
	}
	return 0, 0, false
}

// Link is the address of the link under the screen cell (x, y), "" when there is
// none.
func (b Box) Link(x, y int) string {
	l, _, _ := b.lineAt(y)
	if s, ok := spanAt(l.Spans, x-b.X-textX); ok && !strings.HasPrefix(s.Link, core.ActionPrefix) {
		return s.Link
	}
	return ""
}

// spanAt is the one of spans that has the cell x.
func spanAt(spans []core.Span, x int) (s core.Span, ok bool) {
	if x < 0 {
		return s, false
	}
	for _, s := range spans {
		if x -= ansi.StringWidth(s.Text); x < 0 {
			return s, true
		}
	}
	return s, false
}

// Mark draws reversed the characters of the text of b that the columns cols gives for
// a line (by its number among all of them) cover: what is selected with the mouse.
// A heading and a rule are not text.
func (b Box) Mark(cols func(row int) (from, to int)) Box {
	t, _ := textOf(b.Of)
	rows := slices.Clone(b.Rows)
	for i, l := range t.Lines {
		if len(l.Right) > 0 || l.No < 0 {
			continue
		}
		if from, to := coveredCols(spansText(l.Spans), cols, l.No); from < to {
			rows[textY+i] = Reversed(rows[textY+i], textX+from, textX+to)
		}
	}
	b.Rows = rows
	return b
}

// coveredCols is the columns of the characters of text, line row, that cols covers.
func coveredCols(text string, cols func(row int) (from, to int), row int) (from, to int) {
	c0, c1 := cols(row)
	x := 0
	from = -1
	for len(text) > 0 {
		ch, w := ansi.FirstGraphemeCluster(text, ansi.GraphemeWidth)
		text = text[len(ch):]
		if x < c1 && x+w > c0 {
			if from < 0 {
				from = x
			}
			to = x + w
		}
		x += w
	}
	return max(from, 0), to
}

// Reversed draws the columns [s0, s1) of row reversed, keeping its colors.
func Reversed(row string, s0, s1 int) string {
	if s0 >= s1 {
		return row
	}
	mid := ansi.Cut(row, s0, s1)
	for _, reset := range []string{"\x1b[m", "\x1b[0m"} {
		mid = strings.ReplaceAll(mid, reset, reset+"\x1b[7m")
	}
	return ansi.Cut(row, 0, s0) + "\x1b[7m" + mid + "\x1b[27m" + ansi.Cut(row, s1, ansi.StringWidth(row))
}
