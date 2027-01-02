package yanks

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// MostCols is the most characters shown of a line.
const MostCols = 1000

// mostRows is the most rows of the text that a List shows.
const mostRows = 10

// List is the texts of the history while they are listed to pick one: the whole
// text of the selected one is shown under them.
type List struct {
	list []Yank

	// the text shown
	of    int // which of list it is; -1 for none
	lines [][]rune
	color [][]string
	top   int // the first line in view
	rows  int // how many are in view
}

// NewList is a List of the texts of h.
func NewList(h *History) *List {
	l := List{list: h.All(), of: -1, lines: nil, color: nil, top: 0, rows: 0}
	return &l
}

// All is the texts listed.
func (l *List) All() []Yank { return l.list }

// Fit shows the text number sel (-1: none), in at most the room rows.
func (l *List) Fit(sel, room int) {
	if sel != l.of {
		l.of, l.top, l.lines, l.color = sel, 0, nil, nil
		if sel >= 0 {
			y := l.list[sel]
			b := buffer.NewReadOnly(y.Path, y.Text)
			l.lines, l.color = b.Lines, syntax.Now(y.Path, b)
			if n := len(l.lines); n > 1 && len(l.lines[n-1]) == 0 { // after the last "\n"
				l.lines = l.lines[:n-1]
			}
		}
	}
	l.rows = max(1, min(room, mostRows))
	l.Scroll(0)
}

// Text is the lines of the text shown with their colors, and which of them are in
// view: rows from top on.
func (l *List) Text() (lines [][]rune, color [][]string, top, rows int) {
	return l.lines, l.color, l.top, l.rows
}

// Overflows reports whether the text shown is longer than its place.
func (l *List) Overflows() bool { return len(l.lines) > l.rows }

// Scroll moves the text shown by rows. A nil List has none.
func (l *List) Scroll(by int) {
	if l != nil {
		l.top = max(0, min(l.top+by, len(l.lines)-l.rows))
	}
}

// Page scrolls the text shown by a page, when key is one that does.
func (l *List) Page(key string) bool {
	if l == nil {
		return false
	}
	switch key {
	case "pgdown":
		l.Scroll(l.rows)
	case "pgup":
		l.Scroll(-l.rows)
	default:
		return false
	}
	return true
}
