package tui

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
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
			out[i] = core.MarkRow(ansi.Cut(out[i], 0, w-1), w-1, s0, s1) + ansi.Cut(out[i], w-1, w)
		}
	}
	return out
}
