package core

import (
	"iter"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// cells.go is the helpers that fit text to a number of terminal cells.

// displayGraphemes yields the grapheme clusters and widths used by ansi.StringWidth
// for plain terminal text.
func displayGraphemes(plain string) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		for s := plain; len(s) > 0; {
			ch, width := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
			if !yield(ch, width) {
				return
			}
			s = s[len(ch):]
		}
	}
}

// VisibleRune is r as the screen shows it: a control character (C0 other than
// tab, DEL, C1) becomes a visible stand-in of width 1 from the Control Pictures
// block, so that text from a file or another program is drawn as text and the
// terminal does not read it as a control sequence.
func VisibleRune(r rune) rune {
	switch {
	case r < 0x20 && r != '\t':
		return 0x2400 + r // ␀ … ␟
	case r == 0x7f:
		return 0x2421 // ␡
	case r >= 0x80 && r <= 0x9f:
		return 0x2426 // ␦
	}
	return r
}

// Visible is s with every rune passed through VisibleRune. A byte that is not
// valid UTF-8 becomes U+FFFD, so no raw byte reaches the terminal.
func Visible(s string) string {
	return strings.Map(VisibleRune, s)
}

// Fit truncates or pads s (which may contain ANSI codes) to exactly w cells.
func Fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	sw := ansi.StringWidth(s)
	if sw > w {
		s = ansi.Truncate(s, w, "…")
		sw = ansi.StringWidth(s)
	}
	if sw < w {
		s += strings.Repeat(" ", w-sw)
	}
	return s
}

// Overlay draws box lines over base lines starting at (x, y).
func Overlay(base []string, box []string, x, y int) []string {
	for i, bl := range box {
		r := y + i
		if r < 0 || r >= len(base) {
			continue
		}
		line := base[r]
		bw := ansi.StringWidth(bl)
		left := ansi.Truncate(line, x, "")
		right := ansi.TruncateLeft(line, x+bw, "")
		base[r] = left + "\x1b[0m" + bl + "\x1b[0m" + right
	}
	return base
}

// Clamp is v kept within [lo, hi].
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
