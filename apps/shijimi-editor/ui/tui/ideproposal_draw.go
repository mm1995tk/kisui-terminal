package tui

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

func renderProposalBox(p *core.ProposalView, a *App, w, maxH int) []string {
	body := max(1, maxH-3)
	title := fmt.Sprintf(i18n.T("idep.title"), cells.Visible(a.core.Rel(p.NewPath)))
	if a.core.IDE.ProposalCount() > 1 {
		title += fmt.Sprintf(i18n.T("idep.waiting"), a.core.IDE.ProposalCount()-1)
	}
	out := []string{theme.StPaletteBox.Render(cells.Fit(title, w))}
	for _, l := range p.Lines[p.Scroll:min(len(p.Lines), p.Scroll+body)] {
		text := cells.Fit(" "+string(l.Kind)+" "+cells.Visible(strings.ReplaceAll(tr(l.Text), "\t", "    ")), w)
		if l.Kind == '@' {
			text = cells.Fit(" "+cells.Visible(tr(l.Text)), w)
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
	return out
}

func (a *App) renderProposal(rows []string) []string {
	w := core.ProposalWidth(a.w)
	box := renderProposalBox(a.core.IDE.PropView(), a, w, a.core.ProposalH())
	if ansi.StringWidth(box[0]) > w {
		box[0] = ansi.Truncate(box[0], w, "")
	}
	return cells.Overlay(rows, box, (a.w-w)/2, 1)
}
