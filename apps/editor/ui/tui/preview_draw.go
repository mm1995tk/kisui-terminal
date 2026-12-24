package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/draw"
)

// previewLines draws the Markdown preview of t in an area w x h.
func (a *App) previewLines(t *core.Tab, w, h int) []string {
	if w <= 0 || h <= 0 {
		return make([]string, max(0, h))
	}
	p := a.core.BuildPreviewPane(t, w-1, h)
	out := draw.Preview(p, w, h, a.core.Previews.Image)
	for i, l := range p.Preview.Lines {
		if i >= len(out) || draw.PreviewImageRow(p, l.No) {
			continue
		}
		if s0, s1 := a.core.PreviewSelCols(t, w-1, l.No, l); s0 < s1 {
			// the selection is drawn reversed, as in the terminal panel
			out[i] = markRow(ansi.Cut(out[i], 0, w-1), w-1, s0, s1) + ansi.Cut(out[i], w-1, w)
		}
	}
	return out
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
