package buffer

import "strings"

// EditTo returns one edit that turns the buffer into text by replacing only the
// lines between the common leading and trailing lines. ok is false when the
// buffer is text already.
func (b *Buffer) EditTo(text string) (e Edit, ok bool) {
	old := b.Lines
	nw := strings.Split(text, "\n")
	n := min(len(old), len(nw))
	p := 0
	for p < n && string(old[p]) == nw[p] {
		p++
	}
	s := 0
	for s < n-p && string(old[len(old)-1-s]) == nw[len(nw)-1-s] {
		s++
	}
	if p == len(old) && p == len(nw) {
		return Edit{Start: Pos{Row: 0, Col: 0}, End: Pos{Row: 0, Col: 0}, Text: ""}, false
	}
	repl := strings.Join(nw[p:len(nw)-s], "\n")
	var start, end Pos
	switch {
	case p < len(old)-s: // some old lines are replaced
		start = Pos{Row: p, Col: 0}
		end = Pos{Row: len(old) - s - 1, Col: len(old[len(old)-s-1])}
		if p == len(nw)-s { // pure deletion: take a line break along
			if s > 0 {
				end = Pos{Row: len(old) - s, Col: 0}
			} else {
				start = Pos{Row: p - 1, Col: len(old[p-1])}
			}
		}
	case p > 0: // pure insertion after line p-1
		start = Pos{Row: p - 1, Col: len(old[p-1])}
		end = start
		repl = "\n" + repl
	default: // pure insertion at the very start
		repl += "\n"
	}
	return Edit{Start: start, End: end, Text: repl}, true
}
