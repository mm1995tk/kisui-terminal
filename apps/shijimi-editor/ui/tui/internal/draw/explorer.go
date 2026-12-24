package draw

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

// ExplorerRow is a row of the tree as drawn.
type ExplorerRow struct {
	Depth     int
	Name      string
	dir       bool
	expanded  bool
	icon      string
	iconColor string
	open      bool // the file open in the editor
	Selected  bool
	git       string // the letter of its git status
	ignored   bool
}

// ExplorerRows are the rows of the tree in view, h rows high with the title,
// as fit left the scroll. activePath is the file open in the editor. It
// changes nothing.
func ExplorerRows(e *core.Explorer, h int, activePath string) []ExplorerRow {
	var rows []ExplorerRow
	for i := range max(0, h-1) {
		idx := e.Scroll + i
		if idx >= len(e.Flat) {
			break
		}
		n := e.Flat[idx]
		icon, iconColor := "", ""
		if e.Icons {
			ic := core.IconFor(n)
			icon, iconColor = ic.Glyph+" ", ic.Color
		}
		rows = append(rows, ExplorerRow{
			Depth:     n.Depth(),
			Name:      core.VisibleText(n.Name),
			dir:       n.IsDir(),
			expanded:  n.Expanded(),
			open:      n.Path == activePath,
			Selected:  idx == e.Sel,
			git:       e.Git[n.Path],
			ignored:   e.IsIgnored(n),
			icon:      icon,
			iconColor: iconColor,
		})
	}
	return rows
}

// Explorer draws the tree as h lines of w cells.
func Explorer(e *core.Explorer, activePath string, w, h int, focused bool) []string {
	rows := ExplorerRows(e, h, activePath)
	lines := make([]string, 0, h)
	lines = append(lines, theme.StSideTitle.Render(core.FitCells(" EXPLORER: "+strings.ToUpper(e.RootName()), w)))
	for i := range max(0, h-1) {
		if i >= len(rows) {
			lines = append(lines, theme.StSide.Render(core.FitCells("", w)))
			continue
		}
		n := rows[i]
		chevron := "  "
		if n.dir {
			chevron = "▸ "
			if n.expanded {
				chevron = "▾ "
			}
			if e.Icons {
				chevron = "\ueab6 " // codicon chevron-right
				if n.expanded {
					chevron = "\ueab4 " // codicon chevron-down
				}
			}
		}
		// Each nesting level draws a faint guide under its parent's chevron.
		indent := " " + strings.Repeat("│ ", n.Depth)
		st := theme.StSide
		if n.dir {
			st = theme.StSideDir
		}
		if n.open {
			st = theme.StSideActive
		}
		if n.Selected {
			if focused {
				st = theme.StSideSelFocus
			} else {
				st = theme.StSideSel
			}
		}
		letter := n.git
		textSt, tail, avail := st, "", w
		if n.ignored {
			textSt = st.Foreground(lipgloss.Color(core.CurTheme().Dim))
		} else if letter != "" {
			col := gitColor(letter)
			if letter == "•" {
				col = theme.CDirty
			}
			textSt = st.Foreground(lipgloss.Color(col))
			tail = textSt.Render(" " + letter)
			avail = w - 2
		}
		iconSt := textSt
		if n.iconColor != "" && !n.ignored {
			iconSt = st.Foreground(lipgloss.Color(n.iconColor))
		}
		// Segments are styled separately so each keeps the row background.
		guideSt := st.UnsetBold().Foreground(lipgloss.Color(core.CurTheme().Dim))
		head := guideSt.Render(indent) + st.Render(chevron) + iconSt.Render(n.icon)
		lead := indent + chevron + n.icon
		name := ansi.Truncate(n.Name, max(0, avail-ansi.StringWidth(lead)), "…")
		used := ansi.StringWidth(lead) + ansi.StringWidth(name)
		line := head + textSt.Render(name) + textSt.Render(strings.Repeat(" ", max(0, avail-used)))
		lines = append(lines, ansi.Truncate(line, avail, "")+tail)
	}
	return lines
}

func gitColor(letter string) string {
	switch letter {
	case "U", "A":
		return core.CurTheme().GitAdded
	case "D":
		return core.CurTheme().GitDeleted
	case "R":
		return core.CurTheme().GitAdded
	}
	return theme.CDirty
}
