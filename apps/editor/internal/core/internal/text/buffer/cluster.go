package buffer

import (
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// A character as a person sees it (a grapheme cluster) can be several runes: a
// letter with its combining marks, a flag, emoji joined with U+200D. The cursor
// moves over it, and Backspace and Delete remove it, as one. A position inside
// one is still valid: a language server or a search may put the cursor there.

// NextCol is the end of the character of line that begins at col or has col
// inside it; col itself at the end of the line.
func NextCol(line []rune, col int) int {
	if col >= len(line) {
		return col
	}
	_, end := clusterAt(line, col)
	return end
}

// PrevCol is the start of the character of line that ends at col or has col
// inside it; col itself at the start of the line.
func PrevCol(line []rune, col int) int {
	if col <= 0 {
		return col
	}
	start, _ := clusterAt(line, col-1)
	return start
}

// startCol is col, or the start of the character of line that col is inside.
func startCol(line []rune, col int) int {
	if col <= 0 || col >= len(line) {
		return col
	}
	start, _ := clusterAt(line, col)
	return start
}

// endCol is col, or the end of the character of line that col is inside.
func endCol(line []rune, col int) int {
	if start := startCol(line, col); start < col {
		return NextCol(line, col)
	}
	return col
}

// clusterAt is the range [start, end) of the character that line[i] is part of.
// It reads the line only from the nearest place before i where a character is
// sure to begin, so that a step in a long line stays cheap.
func clusterAt(line []rune, i int) (start, end int) {
	start = i
	for !surelyBetween(line, start) {
		start--
	}
	if surelyBetween(line, i+1) && start == i {
		return i, i + 1
	}
	for rest := string(line[start:]); ; {
		ch, _ := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
		end = start + max(1, utf8.RuneCountInString(ch))
		if end > i {
			return start, end
		}
		start, rest = end, rest[len(ch):]
	}
}

// surelyBetween reports whether col is between two characters of line, as far as
// the runes on its two sides alone tell.
func surelyBetween(line []rune, col int) bool {
	return col <= 0 || col >= len(line) || standsAlone(line[col-1]) && standsAlone(line[col])
}

// standsAlone reports whether r is never part of one character with another rune
// for which it reports true as well. It knows the common ones only.
func standsAlone(r rune) bool {
	switch {
	case r < 0x300, // Latin
		0x370 <= r && r <= 0x482,   // Greek, Cyrillic
		0x3001 <= r && r <= 0x3029, // the punctuation of Japanese
		0x3041 <= r && r <= 0x3096, // hiragana
		0x309b <= r && r <= 0x30ff, // katakana
		0x3400 <= r && r <= 0x9fff, // kanji
		0xac00 <= r && r <= 0xd7a3, // hangul
		0xff01 <= r && r <= 0xff9d: // full and half width forms
		return true
	}
	return false
}
