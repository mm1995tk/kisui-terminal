// Package match is what a search looks for and where it is: one condition for the
// search in a file and for that in the whole project, so that both find the same.
package match

import (
	"regexp"
	"unicode"
	"unicode/utf8"
)

// Cond is what a search looks for, in the lines of a text one by one.
type Cond struct {
	Text  string
	Case  bool // upper and lower case are told apart
	Word  bool // whole words only
	Regex bool // Text is a regular expression
}

// Compile is c as a regular expression, but for Word (Bounded).
func (c Cond) Compile() (*regexp.Regexp, error) {
	pat := c.Text
	if !c.Regex {
		pat = regexp.QuoteMeta(pat)
	}
	if !c.Case {
		pat = "(?i)" + pat
	}
	return regexp.Compile(pat)
}

// wordRune reports whether r is part of a word (Unicode-aware, unlike \b).
func wordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// Bounded reports whether line[start:end] is not glued to a word character
// on either side.
func Bounded(line string, start, end int) bool {
	if r, n := utf8.DecodeLastRuneInString(line[:start]); n > 0 && wordRune(r) {
		return false
	}
	if r, n := utf8.DecodeRuneInString(line[end:]); n > 0 && wordRune(r) {
		return false
	}
	return true
}

// Columns gives the places in a line, in bytes, as runes. The places only go on, so that
// all those of a line are found in one pass over it, however long it is and however many
// there are.
type Columns struct {
	line    string
	at, col int // the last place given, and its runes
}

// NewColumns is the Columns of line.
func NewColumns(line string) Columns { return Columns{line: line, at: 0, col: 0} }

// Of is the rune that the byte at is at. It is not before the at of the last call.
func (c *Columns) Of(at int) int {
	c.col += utf8.RuneCountInString(c.line[c.at:at])
	c.at = at
	return c.col
}

// finder finds a condition in a line. A text that is not a regular expression is
// looked for rune by rune, which finds the same as its regular expression and is
// quick enough to look through a large file at each key.
type finder struct {
	cond  Cond
	plain []rune         // the text, folded unless the case is told apart
	re    *regexp.Regexp // of a regular expression
}

func newFinder(c Cond) (finder, error) {
	if c.Regex {
		re, err := c.Compile()
		return finder{cond: c, plain: nil, re: re}, err
	}
	plain := []rune(c.Text)
	if !c.Case {
		for i, r := range plain {
			plain[i] = fold(r)
		}
	}
	return finder{cond: c, plain: plain, re: nil}, nil
}

// fold is one rune for all that a regular expression takes for r when it does not
// tell the case apart: the least of them.
func fold(r rune) rune {
	if r < utf8.RuneSelf && r != 'k' && r != 's' { // K and ſ are a k and an s too
		if 'a' <= r && r <= 'z' {
			return r - 'a' + 'A'
		}
		return r
	}
	least := r
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		least = min(least, f)
	}
	return least
}

// in gives found the ranges [start, end) of line, in runes, that match. One of no
// width is left out.
func (f finder) in(line []rune, found func(start, end int)) {
	if f.re != nil {
		s := string(line)
		cols := NewColumns(s)
		for _, at := range f.re.FindAllStringIndex(s, -1) {
			if at[0] < at[1] && (!f.cond.Word || Bounded(s, at[0], at[1])) {
				start := cols.Of(at[0])
				found(start, cols.Of(at[1]))
			}
		}
		return
	}
	n := len(f.plain)
	if n == 0 {
		return
	}
	for i := 0; i+n <= len(line); i++ {
		if !f.at(line[i : i+n]) {
			continue
		}
		if !f.cond.Word || (i == 0 || !wordRune(line[i-1])) && (i+n == len(line) || !wordRune(line[i+n])) {
			found(i, i+n)
		}
		i += n - 1
	}
}

// at reports whether part is the text.
func (f finder) at(part []rune) bool {
	for i, r := range part {
		if r != f.plain[i] && (f.cond.Case || fold(r) != f.plain[i]) {
			return false
		}
	}
	return true
}
