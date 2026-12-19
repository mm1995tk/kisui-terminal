package draw

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// Area is a rectangle of the screen in cells: the text of an editor pane,
// which the boxes drawn over it (popups, the menus, the cards) stay inside.
type Area struct {
	X, Y, W, H int
}

// BoxWidth is the width of the widest row of box.
func BoxWidth(box []string) int {
	bw := 0
	for _, s := range box {
		bw = max(bw, ansi.StringWidth(s))
	}
	return bw
}

// BelowOrAbove is the top row of a box n rows high hung from the rows ys to ye
// of the area from row top, h rows high: right under them, or above them when
// there is no room below, kept inside the area.
func BelowOrAbove(top, h, ys, ye, n int) int {
	y := ye + 1
	if y+n > top+h && ys-n >= top {
		y = ys - n
	}
	return max(top, min(y, top+h-n))
}

// PopupPos places box below the cursor cell (cx, cy), or above it when there
// is no room below, clamped to the area a of a screen w cells wide.
func PopupPos(a Area, w, cx, cy int, box []string) (x, y int) {
	x = core.Clamp(cx, a.X, max(a.X, w-BoxWidth(box)))
	return x, BelowOrAbove(a.Y, a.H, cy, cy, len(box))
}

// SignaturePos puts the box on the row above the cursor, or below it when the
// cursor is on the top row of the area a.
func SignaturePos(a Area, w, cx, cy int, box []string) (x, y int) {
	x = core.Clamp(cx, a.X, max(a.X, w-BoxWidth(box)))
	y = cy - len(box)
	if y < a.Y {
		y = cy + 1
	}
	return x, y
}

// Centered is where box stands in the middle of the area a.
func Centered(a Area, box []string) (x, y int) {
	return a.X + max(0, (a.W-BoxWidth(box))/2), a.Y + max(0, (a.H-len(box))/2)
}

// MenuOver draws the menu ov (Menu) over the bottom-right corner of the area
// a of rows.
func MenuOver(rows []string, ov screen.Overlay, a Area) []string {
	box := Menu(ov, a.W, a.H)
	if box == nil {
		return rows
	}
	x := a.X + a.W - ansi.StringWidth(box[0])
	y := a.Y + a.H - len(box)
	return cells.Overlay(rows, box, x, max(0, y))
}

// DiffGeomIn is where the parts of a diff view are in the area a: the change
// bar in its last column and, when split, the base's side leftW cells wide
// with a separator before the changed side.
func DiffGeomIn(a Area, split bool, leftW int) core.DiffGeom {
	w := max(0, a.W-1) // the last column is the change bar
	rightX, rightW := a.X, w
	if split {
		rightX = a.X + leftW + 1
		rightW = w - leftW - 1
	} else {
		leftW = 0
	}
	return core.DiffGeom{
		Top:    a.Y,
		H:      max(0, a.H),
		RightX: rightX,
		RightW: rightW,
		BarX:   a.X + w,
		LeftW:  leftW,
	}
}
