package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"

type (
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
