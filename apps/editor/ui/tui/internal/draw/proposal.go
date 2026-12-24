package draw

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

// Proposal draws the proposal p of an edit as a box w cells wide and at most
// maxH rows high: name is the file it changes, as the title shows it, and
// count is how many proposals are waiting with it.
func Proposal(p *core.Proposal, name string, count, w, maxH int) []string {
	body := max(1, maxH-3)
	title := fmt.Sprintf(i18n.T("idep.title"), core.VisibleText(name))
	if count > 1 {
		title += fmt.Sprintf(i18n.T("idep.waiting"), count-1)
	}
	out := []string{theme.StPaletteBox.Render(core.FitCells(title, w))}
	for _, l := range p.Lines[p.Scroll:min(len(p.Lines), p.Scroll+body)] {
		text := core.FitCells(" "+string(l.Kind)+" "+core.VisibleText(strings.ReplaceAll(i18n.Text(l.Text), "\t", "    ")), w)
		if l.Kind == '@' {
			text = core.FitCells(" "+core.VisibleText(i18n.Text(l.Text)), w)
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
		out = append(out, theme.StPaletteDim.Render(core.FitCells(fmt.Sprintf(i18n.T("ctx.lines"), p.Scroll+1, min(len(p.Lines), p.Scroll+body), len(p.Lines)), w)))
	}
	if ansi.StringWidth(out[0]) > w {
		out[0] = ansi.Truncate(out[0], w, "")
	}
	return out
}
