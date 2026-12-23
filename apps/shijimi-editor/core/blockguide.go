package core

import (
	"math"
	"slices"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/theme"
)

// guideBlock is the block of the cursor: the lines between those of a pair of
// brackets, whose guide at column col is drawn brighter (PaneLine.Bright).
type guideBlock struct {
	open, close int // the rows of the brackets
	col         int // the column of the guide: the indent of the row that opens
}

// has reports whether row is between the brackets. A nil block has no rows.
func (g *guideBlock) has(row int) bool {
	return g != nil && row > g.open && row < g.close
}

// brighten marks the guide of the block on ln, if ln has one there.
func (g *guideBlock) brighten(ln *PaneLine) {
	if slices.Contains(ln.Guides, g.col) {
		ln.Bright = []int{g.col}
	}
}

// cursorBlock finds the innermost pair of (), [] or {} around at that spans
// lines; a cursor on one of the two brackets is in their pair. Brackets that
// colors (the highlighter's, may be nil) shows as part of a string or a
// comment do not count. The three kinds share one depth: in code that parses
// they nest, so the pair found is the same as with a depth for each.
//
// The pairs around at are taken from the inside out, one bracket from each
// side at a time, and each scan goes on from where it stopped the time
// before: every character is read at most once, however deeply the pairs on
// one line nest.
func cursorBlock(b *buffer.Buffer, colors [][]string, at buffer.Pos) *guideBlock {
	if at.Row < 0 || at.Row >= len(b.Lines) {
		return nil
	}
	s := bracketScan{b: b, colors: colors, quoted: map[string]bool{}}
	from := at
	if s.at(at) > 0 {
		from.Col++ // the pair the cursor is on
	}
	opens := backScan{s: s, row: from.Row, col: from.Col}
	closes := forwardScan{s: s, row: from.Row, col: from.Col}
	for {
		open, ok := opens.next()
		if !ok {
			return nil
		}
		end, ok := closes.next()
		if !ok {
			return nil
		}
		if end.Row > open.Row {
			col, _ := leadingWidth(b.Lines[open.Row])
			block := guideBlock{open: open.Row, close: end.Row, col: col}
			return &block
		}
	}
}

// bracketScan walks over the brackets of b that are code.
type bracketScan struct {
	b      *buffer.Buffer
	colors [][]string
	quoted map[string]bool // color -> whether it is that of a string or a comment
}

// kindOf is 1 for an opening bracket, -1 for a closing one, 0 for others.
func kindOf(r rune) int {
	switch r {
	case '(', '[', '{':
		return 1
	case ')', ']', '}':
		return -1
	}
	return 0
}

// at is the kindOf the character at p, 0 when it is not code.
func (s bracketScan) at(p buffer.Pos) int {
	line := s.b.Lines[p.Row]
	if p.Col < 0 || p.Col >= len(line) {
		return 0
	}
	kind := kindOf(line[p.Col])
	if kind == 0 || p.Row >= len(s.colors) || p.Col >= len(s.colors[p.Row]) {
		return kind
	}
	c := s.colors[p.Row][p.Col]
	q, ok := s.quoted[c]
	if !ok {
		st := theme.SyntaxStyle(c)
		q = st == style.StyleSyntaxString || st == style.StyleSyntaxComment
		s.quoted[c] = q
	}
	if q {
		return 0
	}
	return kind
}

// backScan walks back from a position, giving the opening brackets that are
// not closed before it, the innermost first.
type backScan struct {
	s        bracketScan
	row, col int // the next character read is the one before col on row
}

// next is the next opening bracket that is not closed before the position the
// scan started from.
func (w *backScan) next() (buffer.Pos, bool) {
	depth := 0
	for w.row >= 0 {
		line := w.s.b.Lines[w.row]
		w.col = min(w.col, len(line))
		for w.col > 0 {
			w.col--
			if kindOf(line[w.col]) == 0 { // most characters: every frame scans the lines
				continue
			}
			q := buffer.Pos{Row: w.row, Col: w.col}
			depth -= w.s.at(q)
			if depth < 0 {
				return q, true
			}
		}
		w.row--
		w.col = math.MaxInt
	}
	return buffer.Pos{Row: 0, Col: 0}, false
}

// forwardScan walks on from a position, giving the closing brackets of the
// pairs around it, the innermost first.
type forwardScan struct {
	s        bracketScan
	row, col int // the next character read is the one at col on row
}

// next is the closing bracket of the next pair around the position the scan
// started from: the first one after the last it gave that closes a bracket
// opened before the position.
func (w *forwardScan) next() (buffer.Pos, bool) {
	depth := 0
	for w.row < len(w.s.b.Lines) {
		line := w.s.b.Lines[w.row]
		for w.col < len(line) {
			col := w.col
			w.col++
			if kindOf(line[col]) == 0 {
				continue
			}
			q := buffer.Pos{Row: w.row, Col: col}
			k := w.s.at(q)
			if k < 0 && depth == 0 {
				return q, true
			}
			depth += k
		}
		w.row++
		w.col = 0
	}
	return buffer.Pos{Row: 0, Col: 0}, false
}
