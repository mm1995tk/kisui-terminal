package core

import (
	"slices"

	"github.com/mm1995tk/shijimi-editor/core/internal/prhost"
	"github.com/mm1995tk/shijimi-editor/core/internal/prline"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// prplace.go is the one place that says which line of which side of a pull
// request's diff a place on the screen is: a display row of a pane, or the
// cursor. The base and the head commit number their lines apart, and the
// diff view shows both, so everything that goes from the screen to a review
// thread or back (the marks, a click on a mark, opening the thread of the
// cursor line, where a card hangs, writing a comment) asks here, and gets a
// prline.Range: the side together with the line.

// twoPanes reports whether the diff shows the base in a pane of its own, on
// the left.
func (dv *DiffView) twoPanes() bool { return dv.split && !dv.Single }

// RowLines are the lines that display row idx of the diff shows in one of
// its panes: the pane of the base (left; there is one only side by side), or
// the pane of the file. Side by side, each pane shows the lines of its own
// side. The one pane of a unified diff shows both: a deleted line is a line
// of the base, an added line one of the head commit, and an unchanged line
// is the same line of both, each with its own number. A new file has no
// lines of the base.
func (dv *DiffView) RowLines(idx int, left bool) []prline.Range {
	if idx < 0 || idx >= len(dv.Rows) || dv.Rows[idx].note || (left && !dv.twoPanes()) {
		return nil
	}
	r := dv.Rows[idx]
	var out []prline.Range
	if !left && r.New >= 0 {
		out = append(out, prline.Line(prline.Head, r.New+1))
	}
	if (left || !dv.twoPanes()) && !dv.Single && r.old >= 0 {
		out = append(out, prline.Line(prline.Base, r.old+1))
	}
	return out
}

// rowOf is the display row that shows l, one line of one side.
func (dv *DiffView) rowOf(l prline.Range) (idx int, ok bool) {
	idxs := dv.NewIdx
	if l.Side() == prline.Base {
		idxs = dv.OldIdx
	}
	_, last, ok := l.On(l.Side())
	if !ok || last > len(idxs) {
		return 0, false
	}
	return idxs[last-1], true
}

// fileTab is the tab of the file when t is the left side of its diff, and t
// otherwise.
func (a *Core) fileTab(t *Tab) *Tab {
	if t != nil && t.leftOf != nil {
		return t.leftOf
	}
	return t
}

// cursorLines are the lines the cursor of the diff of t is on, or the lines
// it selects: lines of the base while the cursor is on the left side,
// otherwise lines of the file (the head commit, while the file equals it).
func (a *Core) cursorLines(t *Tab) prline.Range {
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
func (a *Core) cursorRowLines(t *Tab) []prline.Range {
	at := prline.Line(prline.Head, t.Buf.Cur.Row+1)
	if lt := a.DiffLeft(t); lt != nil {
		at = prline.Line(prline.Base, lt.Buf.Cur.Row+1)
	}
	dv := a.DiffOf(t)
	if dv == nil {
		return []prline.Range{at}
	}
	idx, ok := dv.rowOf(at)
	if !ok {
		return nil
	}
	return dv.RowLines(idx, at.Side() == prline.Base)
}

// RowThreads are the review threads whose mark is on display row idx of the
// diff of t, in the pane of the base (left) or the pane of the file.
func (a *Core) RowThreads(t *Tab, idx int, left bool) []*prhost.Thread {
	dv := a.DiffOf(t)
	if dv == nil || !a.Gd.PrShown() {
		return nil
	}
	p := a.RepoPath(t.Buf.Path)
	if a.Gd.IsStale(p) {
		return nil // the marks would be on the wrong lines
	}
	return a.Gd.Rv.MarkedAt(p, dv.RowLines(idx, left)...)
}

// CommentMark returns the color of the mark of the review threads for each
// display row of the diff of t and pane of it (left is the pane of the
// base), "" for a row without one. It is nil when no row has a mark.
func (a *Core) CommentMark(t *Tab) func(idx int, left bool) string {
	dv := a.DiffOf(t)
	if dv == nil || !a.Gd.PrShown() || t.Buf.Path == "" {
		return nil
	}
	p := a.RepoPath(t.Buf.Path)
	if a.Gd.IsStale(p) {
		return nil // the marks would land on the wrong lines
	}
	marked := map[prline.Range]bool{}
	for _, th := range a.Gd.Rv.threadsIn(p) {
		if th.MarkAt(th.Lines.End()) {
			marked[th.Lines.End()] = true
		}
	}
	if len(marked) == 0 {
		return nil
	}
	return func(idx int, left bool) string {
		for _, l := range dv.RowLines(idx, left) {
			if marked[l] {
				return CurTheme.Renamed
			}
		}
		return ""
	}
}

// CursorOnThread reports whether the cursor of the diff of t is on the row,
// and in the pane, that shows the mark of th.
func (a *Core) CursorOnThread(t *Tab, th *prhost.Thread) bool {
	if t = a.fileTab(t); t == nil {
		return false
	}
	return slices.ContainsFunc(a.cursorRowLines(t), th.MarkAt)
}

// markPlace is where the mark of thread th is in the panes of t, the tab of
// its file: the Pane, and the line of that Pane's buffer. Side by side, a
// thread on the base is in the pane of the base, at its line of the base. In
// one pane it is at the line of the file that shows the same line (an
// unchanged one); a deleted line is no line of that pane's buffer, and has no
// place (at is nil).
func (a *Core) markPlace(t *Tab, th *prhost.Thread) (pane string, at *screen.Pos) {
	pane = t.Path()
	if th.File || th.Outdated {
		return pane, nil
	}
	if _, last, ok := th.Lines.On(prline.Head); ok {
		pos := screen.Pos{Line: last - 1, Col: 0}
		return pane, &pos
	}
	_, last, ok := th.Lines.On(prline.Base)
	dv := a.DiffOf(t)
	if !ok || dv == nil {
		return pane, nil
	}
	if dv.twoPanes() {
		pos2 := screen.Pos{Line: last - 1, Col: 0}
		return basePaneID(t.Buf.Path), &pos2
	}
	if idx, ok := dv.rowOf(th.Lines.End()); ok && dv.Rows[idx].New >= 0 {
		pos3 := screen.Pos{Line: dv.Rows[idx].New, Col: 0}
		return pane, &pos3
	}
	return pane, nil
}

// basePaneID is the ID of the Pane that shows the base of the file at path
// in a side by side diff.
func basePaneID(path string) string { return path + ":base" }
