package termpanel

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

// Render draws the panel w x h cells: its border, its tab bar and the shell
// as Fit last saw it. focused shows the cursor.
func (t *Panel) Render(w, h int, focused bool) []string {
	out := make([]string, 0, h)
	out = append(out, theme.StPanelBord.Render(strings.Repeat("─", w)))

	var bar strings.Builder
	bar.WriteString(theme.StPanelTitle.Render(" "))
	bar.WriteString(theme.StPanelTab.Render("TERMINAL"))
	if tab := t.sh; tab != nil {
		bar.WriteString(theme.StPanelCmd.Render(" " + tab.label() + " "))
	}
	out = append(out, theme.FitStyled(bar.String(), w, theme.StPanel))

	body := h - 2
	if body < 0 {
		return out[:h]
	}
	tab := t.cur()
	if tab == nil || w < 1 || body < 1 {
		for len(out) < h {
			out = append(out, theme.StPanel.Render(core.FitCells("", w)))
		}
		return out[:h]
	}
	sn := &tab.snap // taken in fit
	for y := range body {
		cx := -1
		if focused && sn.CursorVisible && sn.CursorY == y {
			cx = sn.CursorX
		}
		s0, s1 := t.selCols(sn.Top + y)
		out = append(out, renderVTRowSel(sn.Cells[y], w, cx, s0, s1))
	}
	return out[:h]
}
