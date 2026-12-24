package draw

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

// JoinPanes puts the two panes side by side with a line between them.
func JoinPanes(left, right []string, leftW, rightW int) []string {
	n := max(len(left), len(right))
	out := make([]string, n)
	sep := theme.StSeparator.Render("│")
	pad := func(s string, w int) string {
		if n := ansi.StringWidth(s); n < w {
			return s + theme.StEmpty.Render(strings.Repeat(" ", w-n))
		}
		return s
	}
	for i := range out {
		var l, r string
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		out[i] = pad(l, leftW) + sep + pad(r, rightW)
	}
	return out
}
