package gitdiff

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"

// follow.go is where the lines of the two sides are among the display rows, and
// the scroll that keeps the cursor of either side in view. The scroll of the
// view is that of the buffer of the file, whichever side the cursor is on.

// NewRow is the display row of line of the buffer, or of its last line when it
// has fewer.
func (dv *View) NewRow(line int) int { return rowIn(dv.newIdx, line) }

// OldRow is NewRow for the base; 0 when the base has no line (Old is empty).
func (dv *View) OldRow(line int) int { return rowIn(dv.oldIdx, line) }

func rowIn(idx []int, line int) int {
	if len(idx) == 0 {
		return 0
	}
	return idx[clamp(line, 0, len(idx)-1)]
}

// followMargin is the rows kept between the cursor and the edges of a view h
// rows high.
func followMargin(h int) int { return min(3, (h-1)/2) }

// FollowNew scrolls b, the buffer of the file, on until its cursor is in a view
// h rows high. The scroll of b already follows the cursor by the lines of b; this
// adds the rows between them that have no line there.
func (dv *View) FollowNew(b *buffer.Buffer, h int) {
	dv.sub = 0
	if h <= 0 {
		return
	}
	cur := dv.NewRow(b.Cur.Row)
	for b.ScrollRow < b.Cur.Row && cur-dv.Start(b.ScrollRow) >= h-followMargin(h) {
		b.ScrollRow++
	}
}

// FollowOld scrolls b, the buffer of the file, so that line of the base, which
// the cursor of the left side is on, is in a view h rows high.
func (dv *View) FollowOld(b *buffer.Buffer, line, h int) {
	if h <= 0 || len(dv.old) == 0 {
		return
	}
	margin := followMargin(h)
	r, top := dv.OldRow(line), dv.Start(b.ScrollRow)
	switch {
	case r < top+margin:
		dv.SetTop(b, r-margin, h)
	case r >= top+h-margin:
		dv.SetTop(b, r-h+margin+1, h)
	}
}

// SetLeftTop is SetTop with line of the base in the first row.
func (dv *View) SetLeftTop(b *buffer.Buffer, line, h int) {
	if len(dv.old) > 0 {
		dv.SetTop(b, dv.OldRow(line), h)
	}
}

// StartNear starts the view at the line of b, the buffer of the file, that is on
// display row top or the next one below it.
func (dv *View) StartNear(b *buffer.Buffer, top int) {
	dv.sub = 0
	b.ScrollRow = dv.ScrollFor(top)
}
