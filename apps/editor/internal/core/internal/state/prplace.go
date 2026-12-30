package state

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
)

// prplace.go is the one place that says which line of which side of a pull
// request's diff a place on the screen is: a display row of a pane, or the
// cursor. The base and the head commit number their lines apart, and the
// diff view shows both, so everything that goes from the screen to a review
// thread or back (the marks, a click on a mark, opening the thread of the
// cursor line, where a card hangs, writing a comment) asks here, and gets a
// prline.Range: the side together with the line.

// fileTab is the tab of the file when t is the left side of its diff, and t
// otherwise.
func (t *Tab) fileTab() *Tab {
	if t.IsText() && t.leftOf != nil {
		return t.leftOf
	}
	return t
}

// cursorLines are the lines the cursor of the diff of t is on, or the lines
// it selects: lines of the base while the cursor is on the left side,
// otherwise lines of the file (the head commit, while the file equals it).
func (a *State) cursorLines(t *Tab) prline.Range {
	side, b := prline.Head, t.Buf
	if lt := a.DiffLeft(t); lt != nil {
		side, b = prline.Base, lt.Buf
	}
	first, last := b.Cur.Row, b.Cur.Row
	if s, e, ok := b.Selection(); ok {
		first, last = s.Row, e.Row
		if e.Col == 0 && e.Row > s.Row {
			last-- // a whole-line selection ends at the start of the next line
		}
	}
	return prline.Lines(side, first+1, last+1)
}

// cursorRowLines are the lines shown on the row of the cursor of the diff of
// t, in the pane the cursor is in (RowLines). Outside a diff it is the cursor
// line of the file.
func (a *State) cursorRowLines(t *Tab) []prline.Range {
	at := prline.Line(prline.Head, t.Buf.Cur.Row+1)
	if lt := a.DiffLeft(t); lt != nil {
		at = prline.Line(prline.Base, lt.Buf.Cur.Row+1)
	}
	dv := a.DiffOf(t)
	if dv == nil {
		return []prline.Range{at}
	}
	idx, ok := dv.RowOf(at)
	if !ok {
		return nil
	}
	return dv.RowLines(idx, at.Side() == prline.Base)
}

// RowThreads are the review threads whose mark is on display row idx of the
// diff of t, in the pane of the base (left) or the pane of the file.
func (a *State) RowThreads(t *Tab, idx int, left bool) []*prdata.Thread {
	dv := a.DiffOf(t)
	if dv == nil || !a.gd.PrShown() {
		return nil
	}
	p := a.RepoPath(t.Buf.Path)
	if a.gd.IsStale(p) {
		return nil // the marks would be on the wrong lines
	}
	return a.review.MarkedAt(p, dv.RowLines(idx, left)...)
}

// CommentMark says which display rows of the diff of t, in which pane of it
// (left is the pane of the base), have the mark of a review thread. It is nil
// when no row has one.
func (a *State) CommentMark(t *Tab) func(idx int, left bool) bool {
	dv := a.DiffOf(t)
	if dv == nil || !a.gd.PrShown() || t.Buf.Path == "" {
		return nil
	}
	p := a.RepoPath(t.Buf.Path)
	if a.gd.IsStale(p) {
		return nil // the marks would land on the wrong lines
	}
	marked := a.review.MarkedLines(p)
	if len(marked) == 0 {
		return nil
	}
	return func(idx int, left bool) bool {
		for _, l := range dv.RowLines(idx, left) {
			if marked[l] {
				return true
			}
		}
		return false
	}
}

// CursorOnThread reports whether the cursor of the diff of t is on the row,
// and in the pane, that shows the mark of th.
func (a *State) CursorOnThread(t *Tab, th *prdata.Thread) bool {
	if t = t.fileTab(); t == nil {
		return false
	}
	return slices.ContainsFunc(a.cursorRowLines(t), th.MarkAt)
}

// markAt is where the mark of thread th is in the panes of t, the tab of its
// file. Side by side, a thread on the base is in the pane of the base; in one
// pane it is on the row that shows the line of the base, a deleted one too. ok is
// false when no row has the mark.
func (a *State) markAt(t *Tab, th *prdata.Thread) (at view.AtText, ok bool) {
	dv := a.DiffOf(t)
	if th.File || th.Outdated || dv == nil {
		return at, false
	}
	idx, ok := dv.RowOf(th.Lines.End())
	id := t.Path()
	if th.Lines.Side() == prline.Base && dv.TwoPanes() {
		id = basePaneID(id)
	}
	return view.AtText{ID: id, Row: idx, Rows: 1, Col: 0, Above: false}, ok
}

// basePaneID is the ID of the Pane that shows the base of the file at path
// in a side by side diff.
func basePaneID(path string) string { return path + ":base" }
