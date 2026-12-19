package draw

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// Completion draws a completion Overlay as a box of cells.
func Completion(ov screen.Overlay) []string {
	w := 20
	for _, it := range ov.Items {
		w = max(w, ansi.StringWidth(cells.Visible(i18n.Text(it.Label)))+10)
	}
	w = min(w, 60)
	out := make([]string, 0, len(ov.Items))
	for i, it := range ov.Items {
		st, dim := theme.StPalette, theme.StPaletteDim
		if i == ov.Active {
			st, dim = theme.StPaletteSel, theme.BgFg(theme.CListSel, core.CurTheme.SubSel)
		}
		label := cells.Fit(" "+cells.Visible(i18n.Text(it.Label)), w-9)
		out = append(out, st.Render(label)+dim.Render(cells.Fit(" "+cells.Visible(i18n.Text(it.Kind)), 9)))
	}
	return out
}
