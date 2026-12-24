package tui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
)

// markPreview draws what is selected in v, the Markdown preview of t, over
// rows, which are v drawn w cells wide.
func (a *App) markPreview(t *core.Tab, v core.Text, rows []string, w int) {
	for i, l := range v.Lines {
		if i >= len(rows) || slices.ContainsFunc(v.Images, func(im core.TextImage) bool { return l.No >= im.Row && l.No < im.Row+im.Rows }) {
			continue
		}
		if s0, s1 := a.core.PreviewSelCols(t, w-1, l.No, core.Line{No: l.No, Spans: l.Spans}); s0 < s1 {
			// the selection is drawn reversed, as in the terminal panel
			rows[i] = markRow(ansi.Cut(rows[i], 0, w-1), w-1, s0, s1) + ansi.Cut(rows[i], w-1, w)
		}
	}
}

// markRow draws the columns [s0, s1) of the row reversed, keeping its colors.
func markRow(row string, w, s0, s1 int) string {
	if s0 >= s1 {
		return row
	}
	mid := ansi.Cut(row, s0, s1)
	for _, reset := range []string{"\x1b[m", "\x1b[0m"} {
		mid = strings.ReplaceAll(mid, reset, reset+"\x1b[7m")
	}
	return ansi.Cut(row, 0, s0) + "\x1b[7m" + mid + "\x1b[27m" + ansi.Cut(row, s1, w)
}
