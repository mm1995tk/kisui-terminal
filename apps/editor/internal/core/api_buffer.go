package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"

// Text buffer: positions and the cell arithmetic the UIs draw with.
type (
	Buffer = buffer.Buffer
	Pos    = buffer.Pos
)

// NewBuffer returns an empty buffer.
func NewBuffer() *Buffer { return buffer.New() }

// VisualCol returns the cell column of col in line.
func VisualCol(line []rune, col int) int { return buffer.VisualCol(line, col) }

// RuneWidth returns the cells r takes at cell column vis.
func RuneWidth(r rune, vis int) int { return buffer.RuneWidth(r, vis) }

// NarrowAmbiguous has the characters of ambiguous width (→, …, ●, ※) measured as
// one cell in every locale; a UI that draws them so calls it before anything is
// measured.
func NarrowAmbiguous() { buffer.NarrowAmbiguous() }
