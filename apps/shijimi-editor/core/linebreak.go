package core

import (
	"strings"
	"unicode"

	"github.com/rivo/uniseg"
)

// lineRow is one row of a wrapped line, in units of the line (runes or
// graphemes): [Start, End) is drawn, and [End, Next) are the spaces dropped
// where the row breaks. Next is where the following row starts.
type lineRow struct{ Start, End, Next int }

// wrapUnits wraps one line, given the text and the width in cells of each of
// its units, to rows of at most w cells. Every wrapped text that is read, not
// edited (hover, Markdown preview, the bubble of shj point, the agent panel),
// goes through it, so they break the same way. A text input (TextArea) cuts
// at the width on its own, so that its rows follow the cursor.
//
// Prose breaks where the Unicode line breaking rules (UAX #14) allow: at a
// space between words, and between the characters of Japanese, but not before
// 。 or a small kana, nor inside a word of English. A word wider than the row
// is cut at the width. Code (prose false) is cut at the width, and its spaces
// stay in the rows.
//
// An empty line is one empty row.
func wrapUnits(texts []string, widths []int, w int, prose bool) []lineRow {
	w = max(w, 1)
	if !prose {
		return cutUnits(widths, 0, len(widths), w)
	}
	sum := func(a, b int) int {
		n := 0
		for _, x := range widths[a:b] {
			n += x
		}
		return n
	}
	trimEnd := func(a, b int) int {
		for b > a && texts[b-1] == " " {
			b--
		}
		return b
	}
	var out []lineRow
	start, end, width := 0, 0, 0 // the row being filled is [start, end)
	for _, sg := range lineSegments(texts) {
		body := trimEnd(sg[0], sg[1])
		bw := sum(sg[0], body)
		if end > start && width+bw > w {
			out = append(out, lineRow{start, trimEnd(start, end), sg[0]})
			start, width = sg[0], 0
		}
		if end == start && bw > w { // a word wider than the row
			rows := cutUnits(widths, sg[0], body, w)
			out = append(out, rows[:len(rows)-1]...)
			start = rows[len(rows)-1].Start
			width = sum(start, body)
		} else {
			width += bw
		}
		// the spaces after the segment count only if more follows on the row
		width += sum(body, sg[1])
		end = sg[1]
	}
	return append(out, lineRow{start, trimEnd(start, end), len(texts)})
}

// cutUnits cuts the units [a, b) into rows of at most w cells, wherever the
// width runs out. A unit wider than w takes a row of its own.
func cutUnits(widths []int, a, b, w int) []lineRow {
	var out []lineRow
	for {
		width, cut := 0, b
		for i := a; i < b; i++ {
			if width+widths[i] > w {
				cut = i
				break
			}
			width += widths[i]
		}
		if cut == b {
			return append(out, lineRow{a, b, b})
		}
		if cut == a { // a unit wider than w: still make progress
			cut = a + 1
		}
		out = append(out, lineRow{a, cut, cut})
		if cut == b {
			return out
		}
		a = cut
	}
}

// lineSegments splits a line at the line break opportunities of UAX #14. Each
// segment is [start, end) in units and ends with the spaces that follow it.
// A break that falls inside a unit (a grapheme) moves to the unit's end.
func lineSegments(texts []string) [][2]int {
	var s []byte
	ends := make([]int, len(texts)) // byte offset where each unit ends
	for i, t := range texts {
		s = append(s, t...)
		ends[i] = len(s)
	}
	var segs [][2]int
	rest, state, off, unit := s, -1, 0, 0
	for len(rest) > 0 {
		var seg []byte
		seg, rest, _, state = uniseg.FirstLineSegment(rest, state)
		off += len(seg)
		from := unit
		for unit < len(texts) && ends[unit] <= off {
			unit++
		}
		if unit > from {
			if n := len(segs); n > 0 && leadingDashes(texts[segs[n-1][0]:segs[n-1][1]]) {
				segs[n-1][1] = unit
			} else {
				segs = append(segs, [2]int{from, unit})
			}
		}
	}
	return segs
}

// leadingDashes reports whether a segment is only the dashes (and quotes or
// brackets) that begin a word, as in --help or "-": UAX #14 lets the row break
// after a hyphen, which is right inside a word (well-known) but splits an
// option or a lone dash from what it belongs to.
func leadingDashes(units []string) bool {
	s := strings.Join(units, "")
	if !strings.HasSuffix(s, "-") {
		return false
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// graphemeUnits splits s into its graphemes and their widths, the units of
// wrapUnits.
func graphemeUnits(s string) (texts []string, widths []int) {
	for ch, width := range displayGraphemes(s) {
		texts, widths = append(texts, ch), append(widths, width)
	}
	return texts, widths
}
