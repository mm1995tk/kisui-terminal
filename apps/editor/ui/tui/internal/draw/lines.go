package draw

import (
	"charm.land/lipgloss/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
)

// Cmdline draws the ":" / "/" line of width w. input is the text field as
// the widget draws it (its scrolling and cursor).
func Cmdline(c core.InputLine, input string, w int) string {
	return theme.StPanel.Render(i18n.Text(c.Prefix)) + theme.FitStyled(input, w-1, theme.StPanel)
}

// Find draws the find bar of width w, with the text field as the widget
// draws it (see Cmdline).
func Find(c core.InputLine, input string, w int) string {
	label := theme.StFindLabel.Render(i18n.Text(c.Prefix))
	hint := theme.StFind.Render(i18n.Text(c.Hint))
	iw := FindInputCells(w)
	return label + theme.FitStyled(input, iw, theme.StFind) + hint
}

// FindInputCells is the width of the find bar between its label and hint.
func FindInputCells(w int) int {
	return w - lipgloss.Width(theme.StFindLabel.Render(i18n.Text(core.FindLabel()))) - lipgloss.Width(theme.StFind.Render(i18n.T("app.findhint")))
}
