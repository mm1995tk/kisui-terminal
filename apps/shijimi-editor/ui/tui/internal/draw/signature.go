package draw

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// Signature draws a signature Overlay as a box of cells, cut to maxW.
func Signature(ov screen.Overlay, maxW int) []string {
	var sb strings.Builder
	sb.WriteString(theme.StPalette.Render(" "))
	for _, sp := range ov.Lines[0].Spans {
		st := theme.StPalette
		if sp.Style == screen.StylePaletteHi {
			st = theme.StPaletteHi
		}
		sb.WriteString(st.Render(cells.Visible(sp.Text)))
	}
	sb.WriteString(theme.StPalette.Render(" "))
	line := sb.String()
	if ansi.StringWidth(line) > maxW {
		line = cells.Fit(line, maxW)
	}
	return []string{line}
}
