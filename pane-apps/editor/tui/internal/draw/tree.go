package draw

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// Tree draws t, with its title, as h lines of w cells. lit draws the title in
// the colors of a border that is being moved.
func Tree(t core.Tree, w, h int, lit bool) []string {
	lines := make([]string, 0, h)
	if lit {
		lines = append(lines, LitBar(t.Head, w))
	} else {
		lines = append(lines, Bar(t.Head, w))
	}
	for i := range max(0, h-1) {
		switch {
		case i < len(t.Nodes):
			lines = append(lines, node(t, t.Nodes[i], w))
		case i == 0:
			lines = append(lines, theme.StSide.Render(core.FitCells(t.Empty, w)))
		default:
			lines = append(lines, theme.StSide.Render(core.FitCells("", w)))
		}
	}
	return lines
}

// node draws the row of n. Each part is styled apart so that it keeps the
// background of the row.
func node(t core.Tree, n core.TreeNode, w int) string {
	bg, fg := theme.CSideBg, theme.CSideFg
	if n.Current || n.Selected {
		fg = core.CurTheme().Strong
	}
	if n.Selected {
		bg = theme.CListSelUnf
		if t.Focused {
			bg = theme.CListSel
		}
	}
	// a part without a color of its own has the color or
	draw := func(s core.Span, or string) string {
		if c := core.StyleColor(s.Style); c != "" {
			or = c
		}
		return theme.BgFg(bg, or).Bold(s.Bold).Render(s.Text)
	}
	label := fg
	if c := core.StyleColor(n.Label.Style); c != "" {
		label = c
	}
	if n.Mark.Text == "" {
		n.Mark.Text = " "
	}
	step, dim, chevron := "  ", fg, label
	if t.Guides {
		step, dim, chevron = "│ ", core.CurTheme().Dim, fg
	}
	head := draw(n.Mark, fg) +
		theme.BgFg(bg, dim).Render(strings.Repeat(step, n.Depth)) +
		theme.BgFg(bg, chevron).Bold(n.Label.Bold).Render(foldMark(n.Fold, t)) +
		draw(n.Icon, label)
	var tail strings.Builder
	for _, s := range n.Right {
		tail.WriteString(draw(s, fg))
	}
	rest := theme.BgFg(bg, fg)
	avail := max(0, w-ansi.StringWidth(tail.String()))
	n.Label.Text = ansi.Truncate(n.Label.Text, max(0, avail-ansi.StringWidth(head)), "…")
	line := head + draw(n.Label, fg)
	if t.Give == core.GiveCut { // what stands before the name stays
		avail = max(avail, ansi.StringWidth(head))
	}
	return theme.FitStyled(theme.FitStyled(line, avail, rest)+tail.String(), w, rest)
}

// foldMark is the chevron before a name. In a tree with guides a name without
// one leaves its cells blank; in one without, the icon stands there.
func foldMark(f core.Fold, t core.Tree) string {
	switch f {
	case core.FoldOpen:
		if t.Glyphs {
			return "\ueab4 " // codicon chevron-down
		}
		return "▾ "
	case core.FoldClosed:
		if t.Glyphs {
			return "\ueab6 " // codicon chevron-right
		}
		return "▸ "
	case core.FoldNone:
		// handled after the switch
	}
	if t.Guides {
		return "  "
	}
	return ""
}
