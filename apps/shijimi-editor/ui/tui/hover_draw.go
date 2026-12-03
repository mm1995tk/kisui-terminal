package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// renderCells draws cells on bg, padded with spaces to w cells. The columns
// [s0, s1) are drawn reversed, as selected.
func renderCells(cs []core.HoverCell, bg string, w, s0, s1 int) string {
	var sb strings.Builder
	width := 0
	ins := core.SelectedCells(cs, s0, s1)
	for i := 0; i < len(cs); {
		j := i
		var run strings.Builder
		sel := ins[i]
		for j < len(cs) && cs[j].St == cs[i].St {
			cw := ansi.StringWidth(string(cs[j].R))
			if ins[j] != sel {
				break
			}
			run.WriteRune(cs[j].R)
			width += cw
			j++
		}
		fg := core.StyleColor(cs[i].St)
		if fg == "" {
			fg = cHoverFg
		}
		st := bgfg(bg, fg).Bold(cs[i].St == screen.StyleHoverHead)
		if sel {
			st = st.Reverse(true)
		}
		sb.WriteString(st.Render(run.String()))
		i = j
	}
	if width < w {
		sb.WriteString(bgfg(bg, cHoverFg).Render(strings.Repeat(" ", w-width)))
	}
	return sb.String()
}

// drawHover draws a hover Overlay as a box of cells: border, padding, code
// bands and a scroll indicator on the bottom border. cols, when not nil, says
// for a line (its No) the columns of its text that are selected.
func drawHover(ov screen.Overlay, cols func(no int) (s0, s1 int)) []string {
	vw := screen.Viewport{Cols: 1}
	if ov.View != nil {
		vw = *ov.View
	}
	width := max(vw.Cols, 1)
	end := vw.Top + len(ov.Lines)
	bd := bgfg(cHoverBg, cHoverBorder)
	iw := width + 2
	out := make([]string, 0, len(ov.Lines)+2)
	copyLabel := tr(ov.CopyLabel)
	top := strings.Repeat("─", iw)
	if n := ansi.StringWidth(copyLabel); n+2 <= iw {
		top = strings.Repeat("─", iw-n-1) + copyLabel + "─"
	}
	out = append(out, bd.Render("╭"+top+"╮"))
	for _, l := range ov.Lines {
		bg := cHoverBg
		if l.Band != "" {
			bg = core.StyleColor(l.Band)
		}
		pad := bgfg(bg, cHoverFg).Render(" ")
		var cells []core.HoverCell
		if l.Rule {
			cells = make([]core.HoverCell, width)
			for i := range cells {
				cells[i] = core.HoverCell{R: '─', St: screen.StyleHoverRule}
			}
		}
		for _, sp := range l.Spans {
			for _, r := range sp.Text {
				cells = append(cells, core.HoverCell{R: r, St: sp.Style})
			}
		}
		s0, s1 := 0, 0
		if cols != nil && !l.Rule {
			s0, s1 = cols(l.No)
		}
		out = append(out, bd.Render("│")+pad+renderCells(cells, bg, width, s0, s1)+pad+bd.Render("│"))
	}
	ind := ""
	hint := core.Visible(tr(ov.Hint))
	if vw.Total > vw.Rows {
		ind = fmt.Sprintf(" %d/%d ", end, vw.Total)
		if vw.Top > 0 {
			ind = "↑" + ind
		}
		if end < vw.Total {
			ind += "↓"
		}
	}
	bottom := strings.Repeat("─", iw)
	switch hn, in := ansi.StringWidth(hint), ansi.StringWidth(ind); {
	case in > 0 && hn+in+3 <= iw:
		bottom = "─" + hint + strings.Repeat("─", iw-hn-in-2) + ind + "─"
	case in == 0 && hn+2 <= iw:
		bottom = "─" + hint + strings.Repeat("─", iw-hn-1)
	case in > 0 && in < iw:
		bottom = strings.Repeat("─", iw-in-1) + ind + "─"
	}
	out = append(out, bd.Render("╰"+bottom+"╯"))
	return out
}

// hoverSel is the mouse selection in the hover popup: a press in the popup
// starts it, a drag widens it, and the release copies what it covers (as the
// terminal panel's selection does). It belongs to the text it was made in;
// when the popup shows other text, it is nothing.
type hoverSel struct {
	text     string // the hover text it was made in
	dragging bool
	on       bool // moved from where it began: something is selected and drawn
	a, b     core.HoverPt
}

// hoverSelLive reports whether the selection is of the text the popup shows now.
func (a *App) hoverSelLive() bool { return a.hsel.text != "" && a.hsel.text == a.HoverContent() }

// hoverSelCols is what hoverBox draws as selected: nil when nothing is.
func (a *App) hoverSelCols(v core.HoverView) func(int) (int, int) {
	if !a.hsel.on || !a.hoverSelLive() {
		return nil
	}
	return func(no int) (int, int) { return v.SelCols(no, a.hsel.a, a.hsel.b) }
}
