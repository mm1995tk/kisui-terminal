package core

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"

// Text buffer: positions and the cell arithmetic the UIs draw with.
type (
	Buffer = buffer.Buffer
	Pos    = buffer.Pos
)

// NewBuffer returns an empty buffer.
func NewBuffer() *Buffer { return buffer.New() }

// VisualCol returns the cell column of col in line.
func VisualCol(line []rune, col int) int { return buffer.VisualCol(line, col) }

// ColFromVisual is the inverse of VisualCol.
func ColFromVisual(line []rune, vis int) int { return buffer.ColFromVisual(line, vis) }

// RuneWidth returns the cells r takes at cell column vis.
func RuneWidth(r rune, vis int) int { return buffer.RuneWidth(r, vis) }

// WordRange returns the range of the word at col in line.
func WordRange(line []rune, col int) (int, int) { return buffer.WordRange(line, col) }

// MatchCols returns the columns of the matches of q in line.
func MatchCols(line, q []rune) []int { return buffer.MatchCols(line, q) }
