package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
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
	rows = a.drawCard(ov)
	cx, cy := l.rightX+2, l.editY
	if c.At != nil {
		cx, cy = c.At.X, c.At.Y
	} else if t := a.core.CurText(); t != nil && t.Buf.Path != "" && a.core.RepoPath(t.Buf.Path) == c.Path {
		// under the cursor when it is on the thread's line, on its side of the diff
		if a.core.CursorOnThread(t, c.Thread) {
			cx, cy = a.cursorScreen(t, l)
		}
	}
	x, y = popupPos(l, a.w, max(cx-4, l.rightX), cy, rows)
	return rows, x, y
}

// composerWidth is the width of the comment editor's box in layout l, and of
// the text area inside it.
func composerWidth(l layout) (w, iw int) {
	w = min(96, l.rightW-2)
	if w < 24 {
		w = max(10, l.rightW)
	}
	return w, w - 4
}

// composerParts is the open comment editor as it shows in layout l: the box's
// width, the text area as the widget draws it and the rest as an Overlay.
func (a *App) composerParts(l layout) (w int, input []string, ov screen.Overlay) {
	w, iw := composerWidth(l)
	input = composerRows(a.core.OpenComposer().Ta)
	prevH := max(0, l.editH-(len(input)+2)-1)
	return w, input, a.core.ComposerOverlay(iw, min(prevH, 12))
}

// fitComposer gives the open comment editor's text area the width it is drawn
// in and sends the images of its preview to the terminal (see composerBox).
func (a *App) fitComposer(l layout) {
	if !a.core.Composing() {
		return
	}
	_, iw := composerWidth(l)
	a.core.OpenComposer().Ta.SetWidth(iw)
	if _, _, ov := a.composerParts(l); ov.Compose != nil && !ov.Compose.PreviewLabel.IsZero() {
		a.sendMdImages(ov.Images, ov.View.Cols)
	}
}

// composerBox draws the editor over the bottom of the editor area. The text
// area's width was set by fitComposer.
func (a *App) composerBox(l layout) (rows []string, x, y int) {
	w, input, ov := a.composerParts(l)
	rows = a.drawComposer(ov, input)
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

// drawCard draws a review card Overlay as a bordered box ov.View.Cols+4
// cells wide: the content rows, the hint on the bottom border and, when the
// card scrolls, where the rows are among all of them.
func (a *App) drawCard(ov screen.Overlay) []string {
	vw := *ov.View // CardOverlay always sets it
	w := vw.Cols + 4
	end := vw.Top + len(ov.Lines)
	bd := theme.BgFg(theme.CEditorBg, theme.CHoverBorder)
	iw := w - 2
	out := []string{bd.Render("╭" + strings.Repeat("─", iw) + "╮")}
	pad := theme.StEmpty.Render(" ")
	for _, l := range a.drawMdRows(ov.Lines, vw.Top, ov.Images, vw.Cols) {
		out = append(out, bd.Render("│")+pad+l+pad+bd.Render("│"))
	}
	ind := ""
	if vw.Total > vw.Rows {
		ind = fmt.Sprintf(" %d/%d ", end, vw.Total)
	}
	bottom := strings.Repeat("─", iw)
	hint := cells.Visible(tr(ov.Hint))
	if hw, in := ansi.StringWidth(hint), ansi.StringWidth(ind); hw+in+2 <= iw {
		bottom = "─" + hint + strings.Repeat("─", iw-hw-in-1) + ind
	}
	return append(out, bd.Render("╰"+bottom+"╯"))
}

// drawComposer draws a comment editor Overlay as a bordered box ov.View.Cols+4
// cells wide. input is the text field as the widget draws it (its scrolling
// and cursor), which stays until the widget is replaced by our own type.
func (a *App) drawComposer(ov screen.Overlay, input []string) []string {
	iw := ov.View.Cols
	w := iw + 4
	bd := theme.BgFg(theme.CPaletteBg, theme.CHoverBorder)
	in := theme.BgFg(theme.CPaletteBg, theme.CEditorFg)
	line := func(s string) string {
		return bd.Render("│") + in.Render(" ") + theme.FitStyled(s, iw, in) + in.Render(" ") + bd.Render("│")
	}
	title := " " + cells.Visible(tr(ov.Title)) + " "
	top := "╭─" + ansi.Truncate(title, w-4, "…")
	top += strings.Repeat("─", max(0, w-1-ansi.StringWidth(top))) + "╮"
	rows := []string{bd.Render(top)}
	for _, l := range input {
		rows = append(rows, line(l))
	}
	rows = append(rows, bd.Render("├"+cells.Fit(cells.Visible(tr(ov.Hint)), w-2)+"┤"))
	if label := tr(ov.Compose.PreviewLabel); label != "" {
		prev := append([]string{theme.StPanelDim.Render(cells.Fit(label, iw))}, a.drawMdRows(ov.Lines, 0, ov.Images, iw)...)
		for _, p := range prev {
			rows = append(rows, bd.Render("│")+theme.StEmpty.Render(" ")+theme.FitStyled(p, iw, theme.StEmpty)+theme.StEmpty.Render(" ")+bd.Render("│"))
		}
	}
	return append(rows, bd.Render("╰"+strings.Repeat("─", w-2)+"╯"))
}

// composerRows is the text of the comment editor's input as the box shows it:
// the rows the core's text area gives, in the colours of the palette, with the
// placeholder in the first row while there is no text, and the cursor drawn
// reversed on its cell (the terminal's own cursor stays hidden).
func composerRows(ta *core.TextArea) []string {
	st := draw.InputStyleOn(theme.CPaletteBg)
	rows := ta.Rows()
	cx, cy, ok := ta.CursorCell()
	for i := range rows {
		base := st.Text
		if i == 0 && ta.Value() == "" {
			rows[i], base = i18n.T("rv.markdownok"), st.Placeholder
		}
		if ok && i == cy {
			rows[i] = draw.WithCaret(rows[i], cx, base, st.Cursor)
			continue
		}
		rows[i] = base.Render(rows[i])
	}
	return rows
}
