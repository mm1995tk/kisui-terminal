package draw

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// Proposal draws the proposal p of an edit as a box w cells wide and at most
// maxH rows high: name is the file it changes, as the title shows it, and
// count is how many proposals are waiting with it.
func Proposal(p *core.ProposalView, name string, count, w, maxH int) []string {
	body := max(1, maxH-3)
	title := fmt.Sprintf(i18n.T("idep.title"), cells.Visible(name))
	if count > 1 {
		title += fmt.Sprintf(i18n.T("idep.waiting"), count-1)
	}
	out := []string{theme.StPaletteBox.Render(cells.Fit(title, w))}
	for _, l := range p.Lines[p.Scroll:min(len(p.Lines), p.Scroll+body)] {
		text := cells.Fit(" "+string(l.Kind)+" "+cells.Visible(strings.ReplaceAll(i18n.Text(l.Text), "\t", "    ")), w)
		if l.Kind == '@' {
			text = cells.Fit(" "+cells.Visible(i18n.Text(l.Text)), w)
		}
		switch l.Kind {
		case '+':
			out = append(out, lipgloss.NewStyle().Background(lipgloss.Color(theme.CAddBg)).Render(text))
		case '-':
			out = append(out, lipgloss.NewStyle().Background(lipgloss.Color(theme.CDelBg)).Render(text))
		case '@':
			out = append(out, theme.StPaletteDim.Render(text))
		default:
			out = append(out, theme.StPalette.Render(text))
		}
	}
	if len(p.Lines) > body {
		out = append(out, theme.StPaletteDim.Render(cells.Fit(fmt.Sprintf(i18n.T("ctx.lines"), p.Scroll+1, min(len(p.Lines), p.Scroll+body), len(p.Lines)), w)))
	}
	if ansi.StringWidth(out[0]) > w {
		out[0] = ansi.Truncate(out[0], w, "")
	}
	return out
}
