package core

import "github.com/mm1995tk/shijimi-editor/core/internal/prline"

// sideLines is the place of thread th as the tests print it: the side as
// GitHub names it, the first line of a range of lines (0 for one line) and
// the last line (0 for a thread on no line).
func sideLines(th *PrThread) (side string, start, line int) {
	side = ghSide(th.Lines.Side())
	first, last, _ := th.Lines.On(th.Lines.Side())
	if !th.Lines.Single() {
		start = first
	}
	return side, start, last
}

// inHunk is dv.InHunk for line row (0-based) of the head commit.
func inHunk(dv *DiffView, row int) bool { return dv.InHunk(prline.Line(prline.Head, row+1)) }
