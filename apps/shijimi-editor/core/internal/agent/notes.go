package agent

// The note rows of the plain editor.
//
// The plain editor shows a note row under each line with a mark, so its rows
// are no longer its lines: these turn one into the other. The diff view has
// the note rows among its display rows and needs none of them. notes is the
// note of each line that has one (NotesOn).

// NotesIn is how many of the lines [from, to) have a note row.
func NotesIn(notes map[int]string, from, to int) int {
	n := 0
	for l := range notes {
		if l >= from && l < to {
			n++
		}
	}
	return n
}

// TextRowOf is the row of line in a plain editor whose top line is top,
// counting the note rows between them (negative above the view).
func TextRowOf(notes map[int]string, top, line int) int {
	if line >= top {
		return line - top + NotesIn(notes, top, line)
	}
	return line - top - NotesIn(notes, line, top)
}

// TextLineAt is the line that a plain editor whose top line is top shows on
// row (0 = the first row of the text), and whether the row is the note row
// under it rather than the line itself. Past the end of the file the line is
// past the last one, as without note rows.
func TextLineAt(notes map[int]string, top, row int) (line int, note bool) {
	if row <= 0 || len(notes) == 0 {
		return top + row, false
	}
	r := 0
	for line = top; ; line++ {
		if r == row {
			return line, false
		}
		r++
		if _, ok := notes[line]; ok {
			if r == row {
				return line, true
			}
			r++
		}
	}
}

// ScrollAboveNotes is the scroll (the top line) of a plain editor h rows high,
// further down than top when the note rows above the cursor's line cur push
// it below the margin that the editor keeps under it.
func ScrollAboveNotes(notes map[int]string, top, cur, h int) int {
	if len(notes) == 0 || h <= 0 {
		return top
	}
	margin := min(3, (h-1)/2)
	for top < cur && TextRowOf(notes, top, cur) >= h-margin {
		top++
	}
	return top
}

// MaxScrollNotes is the last scroll of a view h rows high over n lines of
// which those in notes have a note row: the first line that puts the last
// line (and its note) on the bottom row.
func MaxScrollNotes(n, h int, notes map[int]string) int {
	if len(notes) == 0 {
		return max(0, n-max(1, h)) // core.MaxScrollRow, which the loop below comes to as well
	}
	rows, s := 0, n
	for s > 0 {
		add := 1
		if _, ok := notes[s-1]; ok {
			add = 2
		}
		if rows+add > max(1, h) {
			break
		}
		rows += add
		s--
	}
	return max(0, min(s, n-1))
}
