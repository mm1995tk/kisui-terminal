package tui

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/draw"

// pointBox is the bubble of the pointing where it is drawn: right under the
// lines it points at in the focused pane, in the room the view leaves for it
// (Core.BubbleRows), as wide as the text of the pane (the changed side of a
// diff). What is scrolled out of view is cut off; only when the lines and the
// bubble together are higher than the pane does the bubble stay at the bottom,
// over the lines, until its room comes into view. ok is false when there is
// none to draw: no bubble, another file, or the bubble scrolled out of view.
func (a *App) pointBox(l layout) (box []string, x, y int, ok bool) {
	t := a.core.CurText()
	n := a.core.BubbleRows(t)
	if n == 0 {
		return nil, 0, 0, false
	}
	start, end, _ := a.core.PointBubble(t)
	x, w, top, h := l.rightX, a.editW(t, l), l.editY, l.editH
	ys, ye := top+a.core.TextRowOf(t, start), top+a.core.TextRowOf(t, end)
	if dv := a.core.DiffOf(t); dv != nil {
		if len(dv.NewIdx) == 0 {
			return nil, 0, 0, false
		}
		g := a.dvGeom(l)
		x, w, top, h = g.RightX, g.RightW, g.Top, g.H
		first := dv.Start(t.Buf.ScrollRow)
		row := func(line int) int { return top + dv.NewIdx[min(line, len(dv.NewIdx)-1)] - first }
		ys, ye = row(start), row(end)
	}
	if a.core.HasNoteRow(t, end) {
		ye++ // under the note row of the last line
	}
	if ys >= top+h {
		return nil, 0, 0, false
	}
	box = draw.PointBubble(a.core.Agent.Point.Overlay(w, n-2), w)
	y = ye + 1
	if y+len(box)-ys > h {
		y = min(y, top+h-len(box))
	}
	from, to := max(0, top-y), min(len(box), top+h-y)
	if from >= to {
		return nil, 0, 0, false
	}
	return box[from:to], x, y + from, true
}
