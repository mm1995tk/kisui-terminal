package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// renderCells draws cells on bg, padded with spaces to w cells. The columns
// [s0, s1) are drawn reversed, as selected. A cell of a link is underlined.
func renderCells(cs []core.HoverCell, bg string, w, s0, s1 int) string {
	var sb strings.Builder
	width := 0
	ins := core.SelectedCells(cs, s0, s1)
	for i := 0; i < len(cs); {
		j := i
		var run strings.Builder
		sel := ins[i]
		for j < len(cs) && cs[j].St == cs[i].St && cs[j].Link == cs[i].Link {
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
			fg = theme.CHoverFg
		}
		st := theme.BgFg(bg, fg).Bold(cs[i].St == screen.StyleHoverHead).Underline(cs[i].Link != "")
		if sel {
			st = st.Reverse(true)
		}
		sb.WriteString(st.Render(run.String()))
		i = j
	}
	if width < w {
		sb.WriteString(theme.BgFg(bg, theme.CHoverFg).Render(strings.Repeat(" ", w-width)))
	}
	return sb.String()
}

// hoverIconWidth is the width of the copy icon at the right end of a heading
// of the hover popup: the same icon as the path's in a title row (a Nerd Font
// glyph, or a word without file icons). It does not change when the icon
// shows a copy, so the heading does not move.
func hoverIconWidth(icons bool) int {
	if icons {
		return ansi.StringWidth(draw.GlyphTitleCopy)
	}
	return max(ansi.StringWidth(strings.TrimSpace(tr(msg.T("title.copy")))), ansi.StringWidth(strings.TrimSpace(tr(msg.T("title.copied")))))
}

func hoverIcon(copied, icons bool) string {
	switch {
	case icons && copied:
		return draw.GlyphTitleCopied
	case icons:
		return draw.GlyphTitleCopy
	case copied:
		return strings.TrimSpace(tr(msg.T("title.copied")))
	}
	return strings.TrimSpace(tr(msg.T("title.copy")))
}

// drawHoverHead draws the heading of a section, w cells wide: a filled mark
// and a bright title for the current section, a hollow mark and a dim title
// for the others, the severity of a diagnostic, and the copy icon at the right
// end.
func drawHoverHead(h *screen.HoverHead, w int, icons bool) string {
	dim := core.CurTheme.Dim
	mark, markFg, titleFg := "○ ", dim, dim
	if h.Focus {
		mark, markFg, titleFg = "● ", theme.CHoverBorder, theme.CHoverFg
	}
	iw := hoverIconWidth(icons)
	left := theme.BgFg(theme.CHoverBg, markFg).Render(mark) + theme.BgFg(theme.CHoverBg, titleFg).Bold(h.Focus).Render(tr(h.Title))
	lw := ansi.StringWidth(mark) + ansi.StringWidth(tr(h.Title))
	if sev := tr(h.Severity); sev != "" {
		left += theme.BgFg(theme.CHoverBg, theme.CHoverFg).Render("  ") + theme.BgFg(theme.CHoverBg, core.StyleColor(h.SevStyle)).Render(sev)
		lw += 2 + ansi.StringWidth(sev)
	}
	if lw > w-iw-1 { // too narrow: the title gives way to the icon
		left, lw = ansi.Truncate(left, max(w-iw-1, 0), ""), max(w-iw-1, 0)
	}
	iconFg := dim
	if h.Copied {
		iconFg = theme.CAddSign
	} else if h.Focus {
		iconFg = theme.CHoverFg
	}
	icon := cells.Fit(hoverIcon(h.Copied, icons), iw)
	return left + theme.BgFg(theme.CHoverBg, theme.CHoverFg).Render(strings.Repeat(" ", max(w-lw-iw, 0))) + theme.BgFg(theme.CHoverBg, iconFg).Render(icon)
}

// drawHoverKeys draws the line of keys at the bottom of the popup, w cells
// wide: each "name: key" with the name dim, and where the view is among the
// lines at the right end when it scrolls.
func drawHoverKeys(hint string, ind string, w int) string {
	dim := core.CurTheme.Dim
	if iw := ansi.StringWidth(ind); iw > 0 && iw+1 < w {
		hint = ansi.Truncate(hint, w-iw-1, "")
	} else {
		ind = ""
		hint = ansi.Truncate(hint, w, "")
	}
	var sb strings.Builder
	used := 0
	for i, part := range strings.Split(hint, "  ") {
		if i > 0 {
			sb.WriteString(theme.BgFg(theme.CHoverBg, theme.CHoverFg).Render("  "))
			used += 2
		}
		name, key, ok := strings.Cut(part, ": ")
		if !ok {
			sb.WriteString(theme.BgFg(theme.CHoverBg, dim).Render(part))
		} else {
			sb.WriteString(theme.BgFg(theme.CHoverBg, dim).Render(name + ": "))
			sb.WriteString(theme.BgFg(theme.CHoverBg, theme.CHoverFg).Render(key))
		}
		used += ansi.StringWidth(part)
	}
	sb.WriteString(theme.BgFg(theme.CHoverBg, theme.CHoverFg).Render(strings.Repeat(" ", max(w-used-ansi.StringWidth(ind), 0))))
	sb.WriteString(theme.BgFg(theme.CHoverBg, dim).Render(ind))
	return sb.String()
}

// drawHover draws a hover Overlay as a box of cells: the border, the sections
// (a heading, the lines, and a rule between two), and the keys under a rule
// at the bottom. cols, when not nil, says for a line (its No) the columns of
// its text that are selected. icons says whether the copy icon is a glyph.
// Every row is as wide as the box, so the right border is straight.
func drawHover(ov screen.Overlay, cols func(no int) (s0, s1 int), icons bool) []string {
	vw := screen.Viewport{
		Cols:  1,
		Top:   0,
		Rows:  0,
		Left:  0,
		Total: 0,
	}
	if ov.View != nil {
		vw = *ov.View
	}
	width := max(vw.Cols, 1)
	end := vw.Top + len(ov.Lines)
	bd := theme.BgFg(theme.CHoverBg, theme.CHoverBorder)
	iw := width + 2
	pad := theme.BgFg(theme.CHoverBg, theme.CHoverFg).Render(" ")
	side := func(inner string) string { return bd.Render("│") + pad + inner + pad + bd.Render("│") }
	rule := bd.Render("├" + strings.Repeat("─", iw) + "┤")
	out := make([]string, 0, len(ov.Lines)+4)
	out = append(out, bd.Render("╭"+strings.Repeat("─", iw)+"╮"))
	for _, l := range ov.Lines {
		switch {
		case l.Rule:
			out = append(out, rule)
			continue
		case l.Head != nil:
			out = append(out, side(drawHoverHead(l.Head, width, icons)))
			continue
		}
		var cells []core.HoverCell
		for _, sp := range l.Spans {
			for _, r := range sp.Text {
				cells = append(cells, core.HoverCell{R: r, St: sp.Style, Link: sp.Link})
			}
		}
		s0, s1 := 0, 0
		if cols != nil && l.No >= 0 {
			s0, s1 = cols(l.No)
		}
		out = append(out, side(renderCells(cells, theme.CHoverBg, width, s0, s1)))
	}
	ind := ""
	if vw.Total > vw.Rows {
		ind = fmt.Sprintf("%d/%d", end, vw.Total)
		if vw.Top > 0 {
			ind = "↑ " + ind
		}
		if end < vw.Total {
			ind += " ↓"
		}
	}
	out = append(out, rule, side(drawHoverKeys(cells.Visible(tr(ov.Hint)), ind, width)))
	out = append(out, bd.Render("╰"+strings.Repeat("─", iw)+"╯"))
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
func (a *App) hoverSelLive() bool { return a.hsel.text != "" && a.hsel.text == a.core.Hover.Text }

// hoverSelCols is what hoverBox draws as selected: nil when nothing is.
func (a *App) hoverSelCols(v core.HoverView) func(int) (int, int) {
	if !a.hsel.on || !a.hoverSelLive() {
		return nil
	}
	return func(no int) (int, int) { return v.SelCols(no, a.hsel.a, a.hsel.b) }
}
