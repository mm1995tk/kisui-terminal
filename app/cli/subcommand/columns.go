package subcommand

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// AlignColumns writes rows as lines whose columns line up by the width on the
// screen (a CJK character takes two columns; text/tabwriter counts one per
// character). gaps[i] is the number of spaces after column i at its widest; a
// column without one gets two. Spaces at the end of a line are dropped.
func AlignColumns(rows [][]string, gaps ...int) string {
	var widths []int
	for _, r := range rows {
		for i, c := range r {
			if i >= len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], ansi.StringWidth(c))
		}
	}
	var b strings.Builder
	for _, r := range rows {
		var line strings.Builder
		for i, c := range r {
			line.WriteString(c)
			if i < len(r)-1 {
				gap := 2
				if i < len(gaps) {
					gap = gaps[i]
				}
				line.WriteString(strings.Repeat(" ", widths[i]-ansi.StringWidth(c)+gap))
			}
		}
		b.WriteString(strings.TrimRight(line.String(), " "))
		b.WriteString("\n")
	}
	return b.String()
}
