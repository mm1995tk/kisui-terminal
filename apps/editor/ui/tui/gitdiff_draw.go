package tui

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
)

// dvGeom is where the parts of the diff view of the focused pane are in
// layout l.
func (a *App) dvGeom(l layout) core.DiffGeom {
	split := a.core.SplitShown()
	leftW := 0
	if split {
		leftW = a.diffLeftWidth(max(0, l.rightW-1))
	}
	return draw.DiffGeomIn(l.editArea(), split, leftW)
}

// diffMouseToCursor moves the cursor to the buffer line under (x, y) in a
// diff view. Rows that exist only on the base side snap to the next line.
func (a *App) diffMouseToCursor(t *core.Tab, dv *core.DiffView, l layout, row, col int, extend bool) bool {
	if lt := a.core.DiffLeft(t); lt != nil {
		return a.leftMouseToCursor(t, lt, dv, l, row, col, extend)
	}
	g := a.dvGeom(l)
	b := t.Buf
	// g is in screen cells; row and col count from the pane's corner.
	gTop, gLeft := g.Top-l.top, g.RightX-l.rightX
	// on text: a row that has a line on this side, right of the gutter
	onText := row >= gTop && row < gTop+g.H && col >= gLeft+core.GutterWidth(b)
	if onText {
		onText = dv.HasNew(dv.Start(b.ScrollRow) + row - gTop)
	}
	col = core.Clamp(col, gLeft, gLeft+g.RightW-1)
	if row < gTop {
		b.MoveLines(-1, extend)
	} else if row >= gTop+g.H {
		b.MoveLines(1, extend)
	}
	idx := core.Clamp(dv.Start(b.ScrollRow)+core.Clamp(row-gTop, 0, max(0, g.H-1)), 0, len(dv.Rows)-1)
	newRow := -1
	for i := idx; i < len(dv.Rows) && newRow < 0; i++ {
		newRow = dv.Rows[i].New
	}
	for i := idx; i >= 0 && newRow < 0; i-- {
		newRow = dv.Rows[i].New
	}
	if newRow < 0 {
		return false
	}
	vis := max(0, col-gLeft-core.GutterWidth(b)) + b.ScrollCol
	if extend {
		b.SetCursorDrag(newRow, vis)
	} else {
		b.StartDrag(newRow, vis)
	}
	a.core.FollowCursor()
	return onText
}

// leftMouseToCursor is diffMouseToCursor with the cursor on the left side lt:
// the base line under (row, col), the rows that exist only on the right side
// snapping to the next base line.
func (a *App) leftMouseToCursor(t, lt *core.Tab, dv *core.DiffView, l layout, row, col int, extend bool) bool {
	g := a.dvGeom(l)
	b := lt.Buf
	gTop := g.Top - l.top
	onText := row >= gTop && row < gTop+g.H && col >= core.GutterWidthFor(len(dv.OldIdx)) && col < g.LeftW
	if onText {
		onText = dv.HasOld(dv.Start(t.Buf.ScrollRow) + row - gTop)
	}
	col = core.Clamp(col, 0, max(0, g.LeftW-1))
	if row < gTop {
		b.MoveLines(-1, extend)
	} else if row >= gTop+g.H {
		b.MoveLines(1, extend)
	}
	idx := core.Clamp(dv.Start(t.Buf.ScrollRow)+core.Clamp(row-gTop, 0, max(0, g.H-1)), 0, len(dv.Rows)-1)
	oldRow := dv.NearestOld(idx)
	vis := max(0, col-core.GutterWidthFor(len(dv.OldIdx))) + t.Buf.ScrollCol
	if extend {
		b.SetCursorDrag(oldRow, vis)
	} else {
		b.StartDrag(oldRow, vis)
	}
	a.core.FollowCursor()
	return onText
}
