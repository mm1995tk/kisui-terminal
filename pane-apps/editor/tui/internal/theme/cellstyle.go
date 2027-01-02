package theme

import (
	"charm.land/lipgloss/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// CellStyle is the colors of a cell of text: StyleFor turns it into a style,
// built once for each set of colors until the theme changes.
type CellStyle struct {
	Fg, Bg string
	Cursor string // cursor color, "" = none
	Under  string // underline color
}

var cellStyles = map[CellStyle]lipgloss.Style{}

// StyleFor returns the style of k.
func StyleFor(k CellStyle) lipgloss.Style {
	if s, ok := cellStyles[k]; ok {
		return s
	}
	s := BgFg(k.Bg, k.Fg)
	if k.Cursor != "" {
		s = BgFg(k.Cursor, core.CurTheme().CursorFg)
	}
	if k.Under != "" {
		s = s.Underline(true)
	}
	cellStyles[k] = s
	return s
}
