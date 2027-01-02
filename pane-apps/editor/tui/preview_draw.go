package tui

import (
	"slices"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
)

// markPreview draws what is selected in v, the Markdown preview of t, over
// rows, which are v drawn w cells wide.
func (a *App) markPreview(t *core.Tab, v core.Text, rows []string, w int) {
	for i, l := range v.Lines {
		if i >= len(rows) || slices.ContainsFunc(v.Images, func(im core.TextImage) bool { return l.No >= im.Row && l.No < im.Row+im.Rows }) {
			continue
		}
		if s0, s1 := a.core.Panes().Previews.SelCols(t, w-1, l.No, core.Line{No: l.No, Spans: l.Spans}); s0 < s1 {
			// the selection is drawn reversed, as in the terminal panel
			rows[i] = draw.Reversed(ansi.Cut(rows[i], 0, w-1), s0, s1) + ansi.Cut(rows[i], w-1, w)
		}
	}
}
