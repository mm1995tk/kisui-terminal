package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"

// Text buffer: positions and the cell arithmetic the UIs draw with.
type (
	Buffer = buffer.Buffer
	Pos    = buffer.Pos
)

// NewBuffer returns an empty buffer.
func NewBuffer() *Buffer { return buffer.New() }

// UsualTabWidth is the cells a tab takes where no setting says otherwise.
const UsualTabWidth = buffer.UsualTabWidth

// VisualCol returns the cell column of col in line, where a tab is tab cells wide.
func VisualCol(line []rune, col, tab int) int { return buffer.VisualCol(line, col, tab) }

// RuneWidth returns the cells r takes at cell column vis, where a tab is tab cells wide.
func RuneWidth(r rune, vis, tab int) int { return buffer.RuneWidth(r, vis, tab) }

// NarrowAmbiguous has the characters of ambiguous width (→, …, ●, ※) measured as
// one cell in every locale; a UI that draws them so calls it before anything is
// measured.
func NarrowAmbiguous() { buffer.NarrowAmbiguous() }
