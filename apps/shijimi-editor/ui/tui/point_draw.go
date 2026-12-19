package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// drawPointBubble draws the bubble of a pointing (shj point, and the stops of
// a tour) as a box w cells wide: the heading on the top border, the text with
// a space on each side, and the keys on the bottom border at its right end.
func drawPointBubble(ov screen.Overlay, w int) []string {
	w = max(w, 4)
	iw := w - 2 // between the corners
	bd := theme.BgFg(theme.CEditorBg, theme.CPoint)
	title := cells.Visible(tr(ov.Title))
	top := strings.Repeat("─", iw)
	if n := ansi.StringWidth(title); n+1 <= iw {
		top = "─" + title + strings.Repeat("─", iw-n-1)
	}
	out := make([]string, 0, len(ov.Lines)+2)
	out = append(out, bd.Bold(true).Render("╭"+top+"╮"))
	text := theme.BgFg(theme.CEditorBg, theme.CEditorFg)
	for _, l := range ov.Lines {
		var sb strings.Builder
		for _, sp := range l.Spans {
			sb.WriteString(cells.Visible(sp.Text))
		}
		out = append(out, bd.Render("│")+text.Render(" "+cells.Fit(sb.String(), iw-2)+" ")+bd.Render("│"))
	}
	hint := cells.Visible(tr(ov.Hint))
	bottom := strings.Repeat("─", iw)
	if n := ansi.StringWidth(hint); n+1 <= iw {
		bottom = strings.Repeat("─", iw-n-1) + hint + "─"
	}
	out = append(out, bd.Render("╰"+bottom+"╯"))
	return out
}

// pointBox is the bubble of the pointing where it is drawn: right under the
// lines it points at in the focused pane, or above them when there is no room
// below, as wide as the text of the pane (the changed side of a diff). ok is
// false when there is none to draw: no bubble, another file, or the lines
// scrolled out of view.
func (a *App) pointBox(l layout) (box []string, x, y int, ok bool) {
	t := a.core.CurText()
	if t == nil || a.core.FullPreview(t) {
		return nil, 0, 0, false
	}
	start, end, ok := a.core.Point.Bubble(t)
	if !ok {
		return nil, 0, 0, false
	}
	b := t.Buf
	x, w, top, h := l.rightX, a.editW(t, l), l.editY, l.editH
	ys, ye := top+a.core.TextRowOf(t, start), top+a.core.TextRowOf(t, end)
	if dv := a.core.DiffOf(t); dv != nil {
		if len(dv.NewIdx) == 0 {
			return nil, 0, 0, false
		}
		g := a.dvGeom(l)
		x, w, top, h = g.RightX, g.RightW, g.Top, g.H
		first := dv.Start(b.ScrollRow)
		row := func(line int) int { return top + dv.NewIdx[min(line, len(dv.NewIdx)-1)] - first }
		ys, ye = row(start), row(end)
	}
	if a.core.HasNoteRow(t, end) {
		ye++ // under the note row of the last line, which it would hide
	}
	if w < 8 || h < 3 || ye < top || ys >= top+h {
		return nil, 0, 0, false
	}
	below, above := top+h-(ye+1), ys-top
	box = drawPointBubble(a.core.Point.Overlay(w, max(below, above, 3)-2), w)
	y = ye + 1
	if y+len(box) > top+h && ys-len(box) >= top {
		y = ys - len(box)
	}
	y = max(top, min(y, top+h-len(box)))
	return box, x, y, true
}
