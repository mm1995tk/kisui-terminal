package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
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
	box := drawMenu(core.MenuOverlay(title, items), l.rightW, l.editH)
	if box == nil {
		return rows
	}
	x := l.rightX + l.rightW - ansi.StringWidth(box[0])
	y := l.editY + l.editH - len(box)
	return cells.Overlay(rows, box, x, max(0, y))
}

// drawMenu draws a menu Overlay as a box of cells no wider than maxW and,
// when it can, no taller than maxH, or nil when there is nothing to draw. The
// labels of a column start at the same cell, after the widest key of the
// menu. It takes two columns when they fit without cutting a label, and more
// columns, cutting the labels to fit, when the rows would not fit in maxH: a
// row that is not drawn could not be seen at all, while a cut label still
// shows its key.
func drawMenu(ov screen.Overlay, maxW, maxH int) []string {
	items := ov.Items
	if len(items) == 0 {
		return nil
	}
	keyW, cellW := 0, 0
	for _, it := range items {
		keyW = max(keyW, ansi.StringWidth(tr(it.Detail)))
	}
	for _, it := range items {
		cellW = max(cellW, keyW+1+ansi.StringWidth(menuLabel(it)))
	}
	cols := 2
	if len(items) < 6 || maxW < 60 || 2*cellW+4 > maxW {
		cols = 1 // two columns would cut the labels
	}
	// The heading takes a row; add columns until the rows fit, while a column
	// still has room for its keys and a little of the labels.
	for (len(items)+cols-1)/cols+1 > maxH && cols < len(items) && (maxW-2-cols*2)/(cols+1) >= keyW+4 {
		cols++
	}
	per := (len(items) + cols - 1) / cols
	if fit := (maxW - 2 - (cols-1)*2) / cols; cols*cellW+(cols-1)*2+2 > maxW && cols > 1 {
		cellW = max(keyW+2, fit)
	}
	w := min(cols*cellW+(cols-1)*2+2, maxW)
	if w < 8 {
		return nil
	}
	inner := w - 2
	box := []string{theme.StPaletteBox.Render(cells.Fit(tr(ov.Title), w))}
	for r := range per {
		var sb strings.Builder
		sb.WriteString(theme.StPalette.Render(" "))
		used := 1
		for c := 0; c < cols; c++ {
			i := c*per + r
			if i >= len(items) {
				break
			}
			if c > 0 {
				sb.WriteString(theme.StPalette.Render("  "))
				used += 2
			}
			it := items[i]
			key, label := tr(it.Detail), menuLabel(it)
			if cols > 1 {
				label = ansi.Truncate(label, max(0, cellW-keyW-1), "")
			}
			sb.WriteString(theme.StPaletteHi.Render(key))
			sb.WriteString(theme.StPalette.Render(strings.Repeat(" ", keyW-ansi.StringWidth(key)+1)))
			if it.Group {
				sb.WriteString(theme.StPaletteDim.Render(label))
			} else {
				sb.WriteString(theme.StPalette.Render(label))
			}
			used += keyW + 1 + ansi.StringWidth(label)
			if pad := cellW - keyW - 1 - ansi.StringWidth(label); pad > 0 && c < cols-1 {
				sb.WriteString(theme.StPalette.Render(strings.Repeat(" ", pad)))
				used += pad
			}
		}
		line := sb.String()
		if used > inner+1 {
			line = ansi.Truncate(line, inner+1, "")
			used = inner + 1
		}
		box = append(box, line+theme.StPalette.Render(strings.Repeat(" ", max(0, w-used))))
	}
	return box
}

// groupMark follows the label of a group in a menu: the key opens another
// level instead of running something (the leader guide of kisui-terminal
// shows its groups the same way, dimmed and with " ›").
const groupMark = " ›"

// menuLabel is the text of an item's label in a menu, with groupMark after a
// group's.
func menuLabel(it screen.Item) string {
	if it.Group {
		return tr(it.Label) + groupMark
	}
	return tr(it.Label)
}
