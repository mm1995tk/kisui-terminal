// Package hang is the rows that hang under the lines of a file as a view shows
// it.
//
// The editor shows a note row under each line with a mark, and leaves room for
// the bubble of the pointing under the lines it points at, so its rows are no
// longer its lines: these turn one into the other in the plain editor. The
// diff view has the same rows among its display rows and needs none of them.
package hang

// Bubble is the room of the bubble of the pointing: Rows rows under line
// After, below its note row when it has one. Rows is 0 when there is none.
type Bubble struct{ After, Rows int }

// Rows is the rows that hang under the lines of a file as a view shows them.
type Rows struct {
	Notes  map[int]string // the note of each line that has one
	Bubble Bubble
}

// At is how many rows hang under line.
func (r Rows) At(line int) int {
	n := 0
	if _, ok := r.Notes[line]; ok {
		n = 1
	}
	if line == r.Bubble.After {
		n += r.Bubble.Rows
	}
	return n
}

// In is how many rows hang under the lines [from, to).
func (r Rows) In(from, to int) int {
	n := 0
	for l := range r.Notes {
		if l >= from && l < to {
			n++
		}
	}
	if r.Bubble.After >= from && r.Bubble.After < to {
		n += r.Bubble.Rows
	}
	return n
}

// none reports whether no row hangs under any line.
func (r Rows) none() bool { return len(r.Notes) == 0 && r.Bubble.Rows == 0 }

// RowOf is the row of line in a plain editor whose top line is top, counting
// the rows that hang between them (negative above the view).
func (r Rows) RowOf(top, line int) int {
	if line >= top {
		return line - top + r.In(top, line)
	}
	return line - top - r.In(line, top)
}

// LineAt is the line that a plain editor whose top line is top shows on row
// (0 = the first row of the text), and whether the row hangs under the line
// (its note, the room of the bubble) rather than being the line itself. Past
// the end of the file the line is past the last one, as without such rows.
func (r Rows) LineAt(top, row int) (line int, under bool) {
	if row <= 0 || r.none() {
		return top + row, false
	}
	at := 0 // the row of line
	for line = top; ; line++ {
		if at == row {
			return line, false
		}
		at += 1 + r.At(line)
		if at > row {
			return line, true
		}
	}
}

// ScrollAbove is the scroll (the top line) of a plain editor h rows high,
// further down than top when the rows that hang above the cursor's line cur
// push it below the margin that the editor keeps under it.
func (r Rows) ScrollAbove(top, cur, h int) int {
	if r.none() || h <= 0 {
		return top
	}
	margin := min(3, (h-1)/2)
	for top < cur && r.RowOf(top, cur) >= h-margin {
		top++
	}
	return top
}

// MaxScroll is the last scroll of a view h rows high over n lines: the first
// line that puts the last line (and the rows under it) on the bottom row.
func (r Rows) MaxScroll(n, h int) int {
	if r.none() {
		return max(0, n-max(1, h)) // which the loop below comes to as well
	}
	rows, s := 0, n
	for s > 0 {
		add := 1 + r.At(s-1)
		if rows+add > max(1, h) {
			break
		}
		rows += add
		s--
	}
	return max(0, min(s, n-1))
}

// LineOf is the line that row, one of all the rows of a file of n lines, belongs to.
func (r Rows) LineOf(row, n int) int {
	at := 0
	for l := range n {
		at += 1 + r.At(l)
		if at > row {
			return l
		}
	}
	return max(0, n-1)
}
