package tui

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// drawCompletion draws a completion Overlay as a box of cells.
func drawCompletion(ov screen.Overlay) []string {
	w := 20
	for _, it := range ov.Items {
		w = max(w, ansi.StringWidth(cells.Visible(tr(it.Label)))+10)
	}
	w = min(w, 60)
	out := make([]string, 0, len(ov.Items))
	for i, it := range ov.Items {
		st, dim := stPalette, stPaletteDim
		if i == ov.Active {
			st, dim = stPaletteSel, bgfg(cListSel, core.CurTheme.SubSel)
		}
		label := cells.Fit(" "+cells.Visible(tr(it.Label)), w-9)
		out = append(out, st.Render(label)+dim.Render(cells.Fit(" "+cells.Visible(tr(it.Kind)), 9)))
	}
	return out
}
