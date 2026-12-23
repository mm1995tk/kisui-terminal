package core

import (
	"slices"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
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
func cursorBlock(b *buffer.Buffer, colors [][]string, at buffer.Pos) *guideBlock {
	if at.Row < 0 || at.Row >= len(b.Lines) {
		return nil
	}
	s := bracketScan{b: b, colors: colors, quoted: map[string]bool{}}
	from := at
	if s.at(at) > 0 {
		from.Col++ // the pair the cursor is on
	}
	for {
		open, ok := s.openBefore(from)
		if !ok {
			return nil
		}
		end, ok := s.closeAfter(open)
		if !ok {
			return nil
		}
		if end.Row > open.Row {
			col, _ := leadingWidth(b.Lines[open.Row])
			block := guideBlock{open: open.Row, close: end.Row, col: col}
			return &block
		}
		from = open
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
		st := syntaxStyleOf(c)
		q = st == style.StyleSyntaxString || st == style.StyleSyntaxComment
		s.quoted[c] = q
	}
	if q {
		return 0
	}
	return kind
}

// openBefore is the nearest opening bracket before p that is not closed
// before p.
func (s bracketScan) openBefore(p buffer.Pos) (buffer.Pos, bool) {
	depth := 0
	for row := p.Row; row >= 0; row-- {
		line := s.b.Lines[row]
		if row == p.Row {
			line = line[:min(len(line), p.Col)]
		}
		for col, r := range slices.Backward(line) {
			if kindOf(r) == 0 { // most characters: every frame scans the lines
				continue
			}
			q := buffer.Pos{Row: row, Col: col}
			depth -= s.at(q)
			if depth < 0 {
				return q, true
			}
		}
	}
	return buffer.Pos{Row: 0, Col: 0}, false
}

// closeAfter is the bracket that closes the one at open.
func (s bracketScan) closeAfter(open buffer.Pos) (buffer.Pos, bool) {
	depth := 0
	for row := open.Row; row < len(s.b.Lines); row++ {
		for col, r := range s.b.Lines[row] {
			if kindOf(r) == 0 || row == open.Row && col < open.Col {
				continue
			}
			q := buffer.Pos{Row: row, Col: col}
			k := s.at(q)
			depth += k
			if k < 0 && depth == 0 {
				return q, true
			}
		}
	}
	return buffer.Pos{Row: 0, Col: 0}, false
}
