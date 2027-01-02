package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"

type (
	// Room is the room a UI has for the parts of the screen, in cells.
	Room = frame.Room
	// PaneRoom is the room a UI has for one pane of the editor, in cells.
	PaneRoom = frame.PaneRoom
	// RowRange is the display rows [From, To) of a text.
	RowRange = frame.RowRange
	// DiffGeom is where the parts of a diff view sit on screen, in cells.
	DiffGeom = frame.DiffGeom
	// Sizes is how big the screen and the editor's panes are, in cells.
	Sizes = frame.Sizes
	// Layout is what the UI shows of the regions it lays out.
	Layout = frame.Layout
	// ResizeTarget is a border the user drags or moves with the keys.
	ResizeTarget = frame.ResizeTarget
)

const (
	ResizeNone     = frame.ResizeNone
	ResizeExplorer = frame.ResizeExplorer
	ResizeSide     = frame.ResizeSide
	ResizeTerm     = frame.ResizeTerm
	ResizeDiff     = frame.ResizeDiff
	ResizePreview  = frame.ResizePreview
)

// Clamp is v kept within [lo, hi].
func Clamp(v, lo, hi int) int { return frame.Clamp(v, lo, hi) }
