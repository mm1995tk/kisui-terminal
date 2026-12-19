package draw

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// PointBubble draws the bubble of a pointing (shj point, and the stops of
// a tour) as a box w cells wide: the heading on the top border, the text with
// a space on each side, and the keys on the bottom border at its right end.
func PointBubble(ov screen.Overlay, w int) []string {
	w = max(w, 4)
	iw := w - 2 // between the corners
	bd := theme.BgFg(theme.CEditorBg, theme.CPoint)
	title := cells.Visible(i18n.Text(ov.Title))
	top := strings.Repeat("─", iw)
	if n := ansi.StringWidth(title); n+1 <= iw {
		top = "─" + title + strings.Repeat("─", iw-n-1)
	}
	out := make([]string, 0, len(ov.Lines)+2)
	out = append(out, bd.Bold(true).Render("╭"+top+"╮"))
	text := theme.BgFg(theme.CEditorBg, theme.CEditorFg)
	for _, l := range ov.Lines {
		var sb strings.Builder
		for _, sp := range l.Spans {
			sb.WriteString(cells.Visible(sp.Text))
		}
		out = append(out, bd.Render("│")+text.Render(" "+cells.Fit(sb.String(), iw-2)+" ")+bd.Render("│"))
	}
	hint := cells.Visible(i18n.Text(ov.Hint))
	bottom := strings.Repeat("─", iw)
	if n := ansi.StringWidth(hint); n+1 <= iw {
		bottom = strings.Repeat("─", iw-n-1) + hint + "─"
	}
	out = append(out, bd.Render("╰"+bottom+"╯"))
	return out
}
