package tui

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"

// markerAt returns the thread whose marker is at screen cell (x, y), if any.
func (a *App) markerAt(l layout, x, y int) *core.PrThread {
	t := a.core.CurText()
	if t == nil || !a.core.Gd.PrShown() {
		return nil
	}
	dv := a.core.DiffFor(t)
	if dv == nil {
		return nil
	}
	g := a.dvGeom(l)
	left := g.LeftW > 0 && x == l.rightX // the first cell of the base's pane
	if (!left && x != g.RightX) || y < g.Top || y >= g.Top+g.H {
		return nil
	}
	if ts := a.core.RowThreads(t, dv.Start(t.Buf.ScrollRow)+y-g.Top, left); len(ts) > 0 {
		return ts[0]
	}
	return nil
}
