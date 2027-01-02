package tui

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
)

// popups.go puts the popups (core.Popups) on the screen: draw.Popup draws one, and
// here is where it stands in the layout. The mouse asks the same functions, so a
// click hits what is shown.

// drawPopup is p as it is drawn in layout l; ok is false when it is not on the
// screen now.
func (a *App) drawPopup(p core.Popup, l layout) (b draw.Box, ok bool) {
	r := draw.Room{W: a.w, H: a.h, Area: l.editArea(), Search: a.core.Facts().SearchGeom, Img: a.core.Images().Preview}
	rows := draw.Popup(p, r)
	if len(rows) == 0 {
		return b, false
	}
	var x, y int
	c := a.cardFrom
	switch at, hangs := p.At.(core.AtText); {
	case p.Name == core.PopupPoint:
		return a.bubbleBox(p, at, rows, l)
	case p.Name == core.PopupCard && c.card == a.core.Facts().Card:
		x, y = draw.PopupPos(r.Area, a.w, max(c.x-4, r.Area.X), c.y, rows)
	case hangs:
		cx, cy := a.cellOf(at, l)
		if p.Name == core.PopupCard {
			cx = max(cx-4, r.Area.X)
		}
		if x, y = draw.PopupPos(r.Area, a.w, cx, cy, rows); at.Above {
			if !a.cursorShown(a.core.Facts().Cur.Text(), l, cx, cy) {
				return b, false
			}
			x, y = draw.AbovePos(r.Area, a.w, cx, cy, rows)
		}
	default:
		x, y = r.Place(p.At.(core.AtPlace).Place, p.Name, rows)
	}
	b = draw.Box{Rows: rows, X: x, Y: y, Of: p}
	if p.Name == core.PopupHover && a.core.Facts().HoverSelected {
		b = b.Mark(func(row int) (int, int) {
			return a.core.HoverPointer().Selected(row, p.Body[0].(core.Text).View.Cols)
		})
	}
	return b, true
}

// popup is the popup called name as it is drawn in layout l; ok is false when it is
// not on the screen.
func (a *App) popup(name core.PopupName, l layout) (b draw.Box, ok bool) {
	for _, p := range a.core.Popups(a.room(l)) {
		if p.Name == name {
			return a.drawPopup(p, l)
		}
	}
	return b, false
}

// cellOf is the screen cell of at, a place in a text of the pane that layout l gives
// the focus to.
func (a *App) cellOf(at core.AtText, l layout) (x, y int) {
	t := a.core.Facts().Cur.Text()
	x, lines := l.rightX, len(t.Buf.Lines)
	if dv := a.core.Panes().Texts.DiffOf(t); dv != nil {
		if at.ID == t.Path() {
			x = a.dvGeom(l).RightX
		} else { // the base, beside it
			lines = len(dv.Old())
		}
	}
	return x + core.GutterWidthFor(lines) + at.Col - t.Buf.ScrollCol, l.editY + at.Row - a.core.Scroll().Top(t)
}

// cursorScreen is the screen cell of the cursor of t.
func (a *App) cursorScreen(t *core.Tab, l layout) (x, y int) {
	return a.cellOf(a.core.Panes().Texts.Cursor(t), l)
}

// bubbleBox is rows, the bubble p under the lines at, in the room the view leaves
// for it (State.BubbleRows), at the left edge of the text. What is scrolled out of
// view is cut off; only when the lines and the bubble together are higher than the
// pane does the bubble stay at the bottom, over the lines, until its room comes into
// view. ok is false when all of it is out of view.
func (a *App) bubbleBox(p core.Popup, at core.AtText, rows []string, l layout) (b draw.Box, ok bool) {
	x, top, h := l.rightX, l.editY, l.editH
	if a.core.Panes().Texts.DiffOf(a.core.Facts().Cur.Text()) != nil {
		x = a.dvGeom(l).RightX
	}
	_, first := a.cellOf(at, l)
	if first >= top+h {
		return b, false
	}
	y := first + at.Rows
	if y+len(rows)-first > h {
		y = min(y, top+h-len(rows))
	}
	from, to := max(0, top-y), min(len(rows), top+h-y)
	if from >= to {
		return b, false
	}
	return draw.Box{Rows: rows[from:to], X: x, Y: y + from, Of: p}, true
}

// pointerCard is a review card that the pointer opened and the cell of the mark it
// was on: the card stays there while it is open, also when the text moves.
type pointerCard struct {
	card *core.PrCard
	x, y int
}

// cardFromCell takes the cell (x, y) as the place of the review card when the
// pointer there opened it; before is the card that was open until then.
func (a *App) cardFromCell(before *core.PrCard, x, y int) {
	if c := a.core.Facts().Card; c != nil && c != before {
		a.cardFrom = pointerCard{card: c, x: x, y: y}
	}
}

// sendPopupImages sends the images of the open popups to the terminal.
func (a *App) sendPopupImages(l layout) {
	if !a.core.Facts().CardShown && !a.core.Facts().Composing {
		return
	}
	for _, p := range a.core.Popups(a.room(l)) {
		for _, v := range p.Body {
			if t, ok := v.(core.Text); ok {
				a.sendTextImages(t.Images, t.View.Cols)
			}
		}
	}
}

// composerCaret is the screen cell of at, the comment editor's cursor, where an
// IME shows its composition.
func (a *App) composerCaret(at core.Typing, l layout) (x, y int, ok bool) {
	b, shown := a.popup(core.PopupComposer, l)
	if !shown || !at.Shown {
		return 0, 0, false
	}
	x, y = b.X+2+at.Col, b.Y+1+at.Row
	return x, y, y < b.Y+len(b.Rows) && x < a.w
}
