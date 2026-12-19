package draw

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// mdSpanKey is the look of a span as the terminal draws it.
type mdSpanKey struct {
	fg, bg                      string
	bold, italic, under, strike bool
}

var mdSpanStyles = map[mdSpanKey]lipgloss.Style{}

// MdLine draws l, w cells wide: the rest of the line after its spans is
// the editor background.
func MdLine(l screen.Line, w int) string {
	var sb strings.Builder
	for _, sp := range l.Spans {
		if sp.Text == "" {
			continue
		}
		fg, bg := core.StyleColor(sp.Style), core.StyleColor(sp.Bg)
		if fg == "" {
			fg = theme.CEditorFg
		}
		if bg == "" {
			bg = theme.CEditorBg
		}
		k := mdSpanKey{fg: fg, bg: bg, bold: sp.Bold, italic: sp.Italic, under: sp.Underline, strike: sp.Strike}
		st, ok := mdSpanStyles[k]
		if !ok {
			st = theme.BgFg(k.bg, k.fg).Bold(k.bold).Italic(k.italic).Underline(k.under).Strikethrough(k.strike)
			mdSpanStyles[k] = st
		}
		sb.WriteString(st.Render(cells.Visible(sp.Text)))
	}
	if pad := w - ansi.StringWidth(sb.String()); pad > 0 {
		sb.WriteString(theme.StEmpty.Render(strings.Repeat(" ", pad)))
	}
	return sb.String()
}
