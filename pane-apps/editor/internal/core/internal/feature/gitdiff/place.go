package gitdiff

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"

// TwoPanes reports whether the diff shows the base in a pane of its own, on
// the left.
func (dv *View) TwoPanes() bool { return dv.split && !dv.single }

// RowLines are the lines that display row idx of the diff shows in one of
// its panes: the pane of the base (left; there is one only side by side), or
// the pane of the file. Side by side, each pane shows the lines of its own
// side. The one pane of a unified diff shows both: a deleted line is a line
// of the base, an added line one of the head commit, and an unchanged line
// is the same line of both, each with its own number. A new file has no
// lines of the base.
func (dv *View) RowLines(idx int, left bool) []prline.Range {
	if idx < 0 || idx >= len(dv.rows) || dv.rows[idx].Note || (left && !dv.TwoPanes()) {
		return nil
	}
	r := dv.rows[idx]
	var out []prline.Range
	if !left && r.New >= 0 {
		out = append(out, prline.Line(prline.Head, r.New+1))
	}
	if (left || !dv.TwoPanes()) && !dv.single && r.Old >= 0 {
		out = append(out, prline.Line(prline.Base, r.Old+1))
	}
	return out
}

// RowOf is the display row that shows l, one line of one side.
func (dv *View) RowOf(l prline.Range) (idx int, ok bool) {
	idxs := dv.newIdx
	if l.Side() == prline.Base {
		idxs = dv.oldIdx
	}
	_, last, ok := l.On(l.Side())
	if !ok || last > len(idxs) {
		return 0, false
	}
	return idxs[last-1], true
}

// InHunk reports whether the lines at (its first and its last) lie in a hunk
// of the diff GitHub shows: a changed line, or one of the 3 lines of context
// around a change. A hunk holds lines of both sides: the deleted lines and
// the context of the base, the added lines and the context of the head.
func (dv *View) InHunk(at prline.Range) bool {
	side := at.Side()
	first, last, ok := at.On(side)
	return ok && dv.RowInHunk(side, first-1) && dv.RowInHunk(side, last-1)
}

// RowInHunk is InHunk for line row (0-based) of side.
func (dv *View) RowInHunk(side prline.Side, row int) bool {
	if dv.single {
		// the whole file is one added hunk, and the base has no line
		return side == prline.Head && row >= 0 && row < len(dv.newIdx)
	}
	next := 0 // line of side the rows so far end before
	for _, r := range dv.rows {
		n := r.New
		if side == prline.Base {
			n = r.Old
		}
		if n >= 0 {
			next = n + 1
		}
		if !r.Changed {
			continue
		}
		if n >= 0 {
			if row >= n-3 && row <= n+3 {
				return true
			}
		} else if row >= next-3 && row <= next+2 {
			// a line of the other side alone (for the head, a deleted
			// line) sits between lines next-1 and next
			return true
		}
	}
	return false
}
