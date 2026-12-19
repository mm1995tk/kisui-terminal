package tui

import (
	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

func (a *App) dvGeom(l layout) core.DiffGeom {
	w := max(0, l.rightW-1) // the last column is the change bar
	leftW, rightX, rightW := 0, l.rightX, w
	if a.core.SplitShown() {
		leftW = a.diffLeftWidth(w)
		rightX = l.rightX + leftW + 1
		rightW = w - leftW - 1
	}
	return core.DiffGeom{
		Top:    l.editY,
		H:      max(0, l.editH),
		RightX: rightX,
		RightW: rightW,
		BarX:   l.rightX + w,
		LeftW:  leftW,
	}
}

// cursorScreen returns the screen position of the cursor cell.
func (a *App) cursorScreen(t *core.Tab, l layout) (x, y int) {
	if lt := a.core.DiffLeft(t); lt != nil {
		if dv := a.core.DiffOf(t); dv != nil && len(dv.OldIdx) > 0 {
			g := a.dvGeom(l)
			lb := lt.Buf
			x = l.rightX + core.GutterWidthFor(len(dv.OldIdx)) + core.VisualCol(lb.Lines[lb.Cur.Row], lb.Cur.Col) - t.Buf.ScrollCol
			y = g.Top + dv.OldIdx[min(lb.Cur.Row, len(dv.OldIdx)-1)] - dv.Start(t.Buf.ScrollRow)
			return x, y
		}
	}
	return a.posScreen(t, l, t.Buf.Cur)
}

// posScreen is the screen cell of the character at p in t's buffer.
func (a *App) posScreen(t *core.Tab, l layout, p core.Pos) (x, y int) {
	b := t.Buf
	x = l.rightX + core.GutterWidth(b) + core.VisualCol(b.Lines[p.Row], p.Col) - b.ScrollCol
	y = l.editY + a.core.TextRowOf(t, p.Row)
	if dv := a.core.DiffOf(t); dv != nil {
		g := a.dvGeom(l)
		x += g.RightX - l.rightX
		y = g.Top + dv.NewIdx[min(b.Cur.Row, len(dv.NewIdx)-1)] - dv.Start(b.ScrollRow)
	}
	return x, y
}

// renderDiffText draws the diff view of t in the area l gives the file: its
// header, which takes the place of the title row (the title row would only
// repeat the file name), and the Panes (BuildDiffPanes) with the change bar.
func (a *App) renderDiffText(t *core.Tab, dv *core.DiffView, l layout, focused bool) (header string, body []string) {
	g := a.dvGeom(l)
	opts := a.core.EditorOpts(t, focused)
	panes := a.core.BuildDiffPanes(t, dv, g, opts.PaneOpts)
	cur := panes[len(panes)-1]
	header = draw.DiffHeader(cur.Title, draw.DiffHint(dv), l.rightW, cur.Dim, a.core.Cfg.Editor.FileIcons)
	return header, draw.Diff(panes, g, opts, a.core.CommentMark(t), a.core.DiffLeft(t) != nil, a.separator(l, input.ResizeDiff))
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
