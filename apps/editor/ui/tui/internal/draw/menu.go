package draw

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

// Menu draws a menu Overlay as a box of cells no wider than maxW and,
// when it can, no taller than maxH, or nil when there is nothing to draw. The
// labels of a column start at the same cell, after the widest key of the
// menu. It takes two columns when they fit without cutting a label, and more
// columns, cutting the labels to fit, when the rows would not fit in maxH: a
// row that is not drawn could not be seen at all, while a cut label still
// shows its key.
func Menu(ov core.Overlay, maxW, maxH int) []string {
	items := ov.Items
	if len(items) == 0 {
		return nil
	}
	keyW, cellW := 0, 0
	for _, it := range items {
		keyW = max(keyW, ansi.StringWidth(i18n.Text(it.Detail)))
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
	box := []string{theme.StPaletteBox.Render(core.FitCells(i18n.Text(ov.Title), w))}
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
			key, label := i18n.Text(it.Detail), menuLabel(it)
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

// menuLabel is the text of an item's label in a menu, with GroupMark after a
// group's.
func menuLabel(it core.Item) string {
	if it.Group {
		return i18n.Text(it.Label) + GroupMark
	}
	return i18n.Text(it.Label)
}

// GroupMark follows the label of a group in a menu: the key opens another
// level instead of running something (the leader guide of kisui-terminal
// shows its groups the same way, dimmed and with " ›").
const GroupMark = " ›"
