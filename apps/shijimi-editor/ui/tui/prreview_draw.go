package tui

import (
	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

// cardOverlay is the open card as it shows in layout l; ok is false when the
// editor area is too narrow for it.
func (a *App) cardOverlay(l layout) (ov screen.Overlay, ok bool) {
	cols, maxH, ok := core.CardSize(l.rightW, l.editH)
	if !ok {
		return screen.Overlay{
			Kind:      "",
			Pane:      "",
			At:        nil,
			Title:     msg.Msg{Key: "", Args: nil},
			Lines:     nil,
			Items:     nil,
			Active:    0,
			Field:     nil,
			View:      nil,
			Hint:      msg.Msg{Key: "", Args: nil},
			CopyLabel: msg.Msg{Key: "", Args: nil},
			Images:    nil,
			Compose:   nil,
		}, false
	}
	return a.core.CardOverlay(a.core.OpenCard(), cols, maxH), true
}

// fitCard keeps the open card's scroll inside its rows in layout l and sends
// the images in view to the terminal (see cardBox).
func (a *App) fitCard(l layout) {
	if !a.core.CardOpen() {
		return
	}
	cols, maxH, ok := core.CardSize(l.rightW, l.editH)
	if !ok {
		return
	}
	a.core.FitCard(cols, maxH)
	ov := a.core.CardOverlay(a.core.OpenCard(), cols, maxH)
	a.sendMdImages(ov.Images, ov.View.Cols)
}

// cardBox lays out the open card for layout l.
func (a *App) cardBox(l layout) (rows []string, x, y int) {
	c := a.core.OpenCard()
	ov, ok := a.cardOverlay(l)
	if !ok {
		return nil, 0, 0
	}
	rows = draw.Card(ov, a.core.Previews.Image)
	cx, cy := l.rightX+2, l.editY
	if c.At != nil {
		cx, cy = c.At.X, c.At.Y
	} else if t := a.core.CurText(); t != nil && t.Buf.Path != "" && a.core.RepoPath(t.Buf.Path) == c.Path {
		// under the cursor when it is on the thread's line, on its side of the diff
		if a.core.CursorOnThread(t, c.Thread) {
			cx, cy = a.cursorScreen(t, l)
		}
	}
	x, y = draw.PopupPos(l.editArea(), a.w, max(cx-4, l.rightX), cy, rows)
	return rows, x, y
}

// composerParts is the open comment editor as it shows in layout l: the box's
// width, the text area as the widget draws it and the rest as an Overlay.
func (a *App) composerParts(l layout) (w int, input []string, ov screen.Overlay) {
	w, iw := draw.ComposerWidth(l.rightW)
	input = draw.ComposerRows(a.core.OpenComposer().Ta)
	prevH := max(0, l.editH-(len(input)+2)-1)
	return w, input, a.core.ComposerOverlay(iw, min(prevH, 12))
}

// fitComposer gives the open comment editor's text area the width it is drawn
// in and sends the images of its preview to the terminal (see composerBox).
func (a *App) fitComposer(l layout) {
	if !a.core.Composing() {
		return
	}
	_, iw := draw.ComposerWidth(l.rightW)
	a.core.OpenComposer().Ta.SetWidth(iw)
	if _, _, ov := a.composerParts(l); ov.Compose != nil && !ov.Compose.PreviewLabel.IsZero() {
		a.sendMdImages(ov.Images, ov.View.Cols)
	}
}

// composerBox draws the editor over the bottom of the editor area. The text
// area's width was set by fitComposer.
func (a *App) composerBox(l layout) (rows []string, x, y int) {
	w, input, ov := a.composerParts(l)
	rows = draw.Composer(ov, input, a.core.Previews.Image)
	x = l.rightX + max(0, (l.rightW-w)/2)
	y = max(l.editY, l.editY+l.editH-len(rows))
	return rows, x, y
}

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

// composerCaret is the screen cell of the comment editor's cursor, where an
// IME shows its composition.
func (a *App) composerCaret(l layout) (x, y int, ok bool) {
	rows, bx, by := a.composerBox(l)
	cx, cy, ok := a.core.ComposerArea().CursorCell()
	if !ok {
		return 0, 0, false
	}
	x, y = bx+2+cx, by+1+cy
	return x, y, y < by+len(rows) && x < a.w
}
