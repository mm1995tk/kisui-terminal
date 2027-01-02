package pullreq

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
)

// place.go is the one place that says which line of which side of a pull request's diff a
// place on the screen is: a display row of a pane, or the cursor. The base and the head
// commit number their lines apart, and the diff view shows both, so everything that goes
// from the screen to a review thread or back (the marks, a click on a mark, opening the
// thread of the cursor line, where a card hangs, writing a comment) asks here, and gets a
// prline.Range: the side together with the line. dv is the diff that is shown of the tab,
// nil when none is.

// cursorLines are the lines the cursor of the diff of t is on, or the lines it selects:
// lines of the base while the cursor is on the left side, otherwise lines of the file (the
// head commit, while the file equals it).
func cursorLines(d *desk.State, t *desk.Tab) prline.Range {
	side, b := prline.Head, t.Buf
	if lt := d.DiffLeft(t); lt != nil {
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

// cursorRowLines are the lines shown on the row of the cursor of the diff of t, in the pane
// the cursor is in (RowLines). Outside a diff it is the cursor line of the file.
func cursorRowLines(d *desk.State, t *desk.Tab, dv *desk.DiffView) []prline.Range {
	at := prline.Line(prline.Head, t.Buf.Cur.Row+1)
	if lt := d.DiffLeft(t); lt != nil {
		at = prline.Line(prline.Base, lt.Buf.Cur.Row+1)
	}
	if dv == nil {
		return []prline.Range{at}
	}
	idx, ok := dv.RowOf(at)
	if !ok {
		return nil
	}
	return dv.RowLines(idx, at.Side() == prline.Base)
}

// marksOf is the file whose threads have marks in the diff dv of t. ok is false when they
// have none there: they would be on the wrong lines of a file that differs from the pull
// request.
func marksOf(d *desk.State, t *desk.Tab, dv *desk.DiffView) (p string, ok bool) {
	if dv == nil || !d.Diff().PrShown() || t.Buf.Path == "" {
		return "", false
	}
	p = d.RepoPath(t.Buf.Path)
	return p, !d.Diff().IsStale(p)
}

// RowThreads are the review threads whose mark is on display row idx of the diff of t, in
// the pane of the base (left) or the pane of the file.
func (s *State) RowThreads(d *desk.State, t *desk.Tab, dv *desk.DiffView, idx int, left bool) []*prdata.Thread {
	p, ok := marksOf(d, t, dv)
	if !ok {
		return nil
	}
	return s.review.MarkedAt(p, dv.RowLines(idx, left)...)
}

// CommentMark says which display rows of the diff of t, in which pane of it (left is the
// pane of the base), have the mark of a review thread. It is nil when no row has one.
func (s *State) CommentMark(d *desk.State, t *desk.Tab, dv *desk.DiffView) func(idx int, left bool) bool {
	p, ok := marksOf(d, t, dv)
	if !ok {
		return nil
	}
	marked := s.review.MarkedLines(p)
	if len(marked) == 0 {
		return nil
	}
	return func(idx int, left bool) bool {
		return slices.ContainsFunc(dv.RowLines(idx, left), func(l prline.Range) bool { return marked[l] })
	}
}

// CursorOnThread reports whether the cursor of the diff of t is on the row, and in the
// pane, that shows the mark of th.
func CursorOnThread(d *desk.State, t *desk.Tab, dv *desk.DiffView, th *prdata.Thread) bool {
	return slices.ContainsFunc(cursorRowLines(d, t, dv), th.MarkAt)
}

// ThreadAt is the review thread whose mark is at row and col of the diff of t, on the side
// of the base when base is set, nil when there is none. The mark is in the first cell of
// the line numbers: col counts from the left end of the text, which they are left of.
func (s *State) ThreadAt(d *desk.State, t *desk.Tab, dv *desk.DiffView, base bool, row, col int) *prdata.Thread {
	if dv == nil {
		return nil
	}
	lines := len(t.Buf.Lines)
	if base {
		lines = len(dv.Old())
	}
	if col > -textline.GutterWidthFor(lines) {
		return nil
	}
	if ts := s.RowThreads(d, t, dv, row, base && dv.TwoPanes()); len(ts) > 0 {
		return ts[0]
	}
	return nil
}
