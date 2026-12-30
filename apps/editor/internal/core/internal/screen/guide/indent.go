// Package guide works out the indent guides of a text: the columns they are
// drawn at, and the block of the cursor, whose guide is brighter.
package guide

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"

// UnitWidth is the screen width of one indent level (at least 1).
func UnitWidth(b *buffer.Buffer) int {
	w := 0
	for _, r := range b.IndentUnit() {
		w += buffer.RuneWidth(r, w)
	}
	return max(1, w)
}

// leadingWidth is the screen width of the whitespace at the start of line,
// and whether the line has nothing but whitespace.
func leadingWidth(line []rune) (w int, blank bool) {
	for _, r := range line {
		switch r {
		case ' ':
			w++
		case '\t':
			w += buffer.RuneWidth(r, w)
		default:
			return w, false
		}
	}
	return w, true
}

// Width is how many columns of row, one of the n lines that line
// gives, get indent guides: the width of its leading whitespace, or for a
// blank line the deeper of the nearest non-blank lines above and below.
func Width(n int, line func(int) []rune, row int) int {
	w, blank := leadingWidth(line(row))
	if !blank {
		return w
	}
	deepest := 0
	for r := row - 1; r >= 0; r-- {
		if lw, bl := leadingWidth(line(r)); !bl {
			deepest = lw
			break
		}
	}
	for r := row + 1; r < n; r++ {
		if lw, bl := leadingWidth(line(r)); !bl {
			deepest = max(deepest, lw)
			break
		}
	}
	return deepest
}

// Cols are the columns of the indent guides of a line whose guides
// reach indent columns, unit apart.
func Cols(indent, unit int) []int {
	var cols []int
	for v := 0; v < indent; v += unit {
		cols = append(cols, v)
	}
	return cols
}
