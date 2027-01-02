package draw

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// ScrollBar draws b as a column of h cells: a lighter background over the rows
// on screen, and a mark for each change.
func ScrollBar(b core.Scroll, h int) []string {
	rows := min(h, b.Rows)
	out := make([]string, h)
	for i := range out {
		out[i] = theme.StEmpty.Render(" ")
	}
	for i, k := range core.BarKinds(b.Total, rows, b.Marks) {
		lo, hi := core.BarRange(i, rows, b.Total)
		bg := theme.CEditorBg
		if hi > b.Top && lo < b.Top+rows {
			bg = theme.CBarView
		}
		if fg := stripeColor(k); fg == "" {
			out[i] = plainBar(bg)
		} else if b.Dim {
			out[i] = theme.BgFg(bg, core.CurTheme().Dim).Render("▐")
		} else {
			out[i] = theme.BgFg(bg, fg).Render("▐")
		}
	}
	return out
}

// plainBar is a cell of the bar without a mark, in the color bg. The part over
// the rows on screen is drawn in reverse video. The renderer takes a plain
// space at the end of a line as what an erase leaves there, and then deletes
// characters in the line (DCH) for the terminal to fill its end with bg.
// Terminal.app of macOS leaves bg on more cells than the last one after that. A
// cell in reverse video is never left to an erase.
func plainBar(bg string) string {
	if bg == theme.CEditorBg {
		return theme.StEmpty.Render(" ")
	}
	return theme.BgFg(theme.CEditorFg, bg).Reverse(true).Render(" ")
}

// stripeColor is the color of the mark of a change of kind k, "" for none.
func stripeColor(k core.MarkKind) string {
	switch k {
	case core.MarkAdded:
		return theme.CAddSign
	case core.MarkDeleted:
		return theme.CDelSign
	case core.MarkModified:
		return theme.CModSign
	case core.MarkNone, core.MarkDiag, core.MarkThread, core.MarkNote:
		// not a change
	}
	return ""
}
