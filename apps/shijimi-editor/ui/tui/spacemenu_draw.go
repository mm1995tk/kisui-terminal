package tui

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

// renderSpaceMenu draws the guide of the Space tree over the bottom-right
// corner of the editor area while a level of it is waiting for a key.
func (a *App) renderSpaceMenu(rows []string, l layout) []string {
	title, items, ok := a.core.SpaceMenu()
	if !ok {
		return rows
	}
	return a.renderMenu(rows, l, title, items)
}

// renderKeyHelp draws the `?` list of the place that has the keys over the
// same corner as the guide of the Space tree.
func (a *App) renderKeyHelp(rows []string, l layout) []string {
	title, items, ok := a.core.KeyHelp()
	if !ok {
		return rows
	}
	return a.renderMenu(rows, l, title, items)
}

// renderMenu draws a menu of key items titled title.
func (a *App) renderMenu(rows []string, l layout, title msg.Msg, items []core.KeyItem) []string {
	box := draw.Menu(core.MenuOverlay(title, items), l.rightW, l.editH)
	if box == nil {
		return rows
	}
	x := l.rightX + l.rightW - ansi.StringWidth(box[0])
	y := l.editY + l.editH - len(box)
	return cells.Overlay(rows, box, x, max(0, y))
}
