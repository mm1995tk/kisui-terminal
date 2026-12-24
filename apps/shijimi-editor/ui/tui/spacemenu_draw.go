package tui

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/draw"
)

// renderSpaceMenu draws the guide of the Space tree over the bottom-right
// corner of the editor area while a level of it is waiting for a key.
func (a *App) renderSpaceMenu(rows []string, l layout) []string {
	title, items, ok := a.core.SpaceMenu()
	if !ok {
		return rows
	}
	return draw.MenuOver(rows, core.MenuOverlay(title, items), l.editArea())
}

// renderKeyHelp draws the `?` list of the place that has the keys over the
// same corner as the guide of the Space tree.
func (a *App) renderKeyHelp(rows []string, l layout) []string {
	title, items, ok := a.core.KeyHelp()
	if !ok {
		return rows
	}
	return draw.MenuOver(rows, core.MenuOverlay(title, items), l.editArea())
}
