package tui

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
)

// dvGeom is where the parts of the diff view of the focused pane are in
// layout l.
func (a *App) dvGeom(l layout) core.DiffGeom {
	split := a.core.Facts().Cur.Split
	leftW := 0
	if split {
		leftW = a.diffLeftWidth(max(0, l.rightW-1))
	}
	return draw.DiffGeomIn(l.editArea(), split, leftW)
}
