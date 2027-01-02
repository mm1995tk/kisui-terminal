package theme

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// HexRGB reads a color written as #rrggbb.
func HexRGB(h string) [3]int {
	v, _ := strconv.ParseUint(strings.TrimPrefix(h, "#"), 16, 32)
	return [3]int{int(v >> 16 & 255), int(v >> 8 & 255), int(v & 255)}
}

// FitStyled fits s into w cells and paints the padding with st, also the cell that
// is left when the edge cuts a wide character.
func FitStyled(s string, w int, st interface{ Render(...string) string }) string {
	if ansi.StringWidth(s) > w {
		s = ansi.Truncate(s, w, "")
	}
	return s + st.Render(fmt.Sprintf("%*s", max(0, w-ansi.StringWidth(s)), ""))
}
