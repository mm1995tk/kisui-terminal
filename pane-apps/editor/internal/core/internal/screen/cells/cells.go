// Package cells fits text to terminal cells: it measures, cuts and pads it,
// wraps it to rows, and makes its control characters visible. core and the
// UIs both use it, so text is measured the same on both sides.
package cells

import (
	"iter"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Graphemes yields the grapheme clusters and widths used by ansi.StringWidth
// for plain terminal text.
func Graphemes(plain string) iter.Seq2[string, int] {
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

// Overlay draws box lines over base lines starting at (x, y). A wide character
// that an edge of the box cuts in half is drawn as a space in its own colors,
// so that the box starts at x on every line and the text right of the box
// stays where it was (dropping it, or keeping it whole, would move the box or
// that text by one cell).
func Overlay(base []string, box []string, x, y int) []string {
	for i, bl := range box {
		r := y + i
		if r < 0 || r >= len(base) {
			continue
		}
		line := base[r]
		lw := ansi.StringWidth(line)
		bw := ansi.StringWidth(bl)
		left := ansi.Truncate(line, x, "")
		if gap := x - ansi.StringWidth(left); gap > 0 {
			if lw > x {
				// a wide character starting at x-1 was cut: a space in its colors
				left += "\x1b[0m" + leadingEscapes(ansi.TruncateLeft(line, x-1, ""))
			}
			left += strings.Repeat(" ", gap)
		}
		right := ""
		if end := x + bw; lw > end {
			right = ansi.TruncateLeft(line, end, "")
			if ansi.StringWidth(right) > lw-end {
				// a wide character starting at end-1 was kept whole: put a
				// space in its colors in place of the half under the box
				right = leadingEscapes(right) + " " + ansi.TruncateLeft(line, end+1, "")
			}
		}
		base[r] = left + "\x1b[0m" + bl + "\x1b[0m" + right
	}
	return base
}

// leadingEscapes is the escape sequences at the start of s, before its first
// printed character.
func leadingEscapes(s string) string {
	var p ansi.Parser
	state := byte(0)
	n := 0
	for n < len(s) && s[n] == '\x1b' {
		_, _, l, st := ansi.DecodeSequence(s[n:], state, &p)
		if l == 0 {
			break
		}
		n += l
		state = st
	}
	return s[:n]
}

// FirstLine is s up to its first line break.
func FirstLine(s string) string {
	if before, _, ok := strings.Cut(s, "\n"); ok {
		return before
	}
	return s
}
