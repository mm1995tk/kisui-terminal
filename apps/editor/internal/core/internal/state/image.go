package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"

// UpdateCellSize records the cell size in pixels the UI's terminal reports;
// zeros (not reported) keep the previous value.
func UpdateCellSize(w, h int) { picture.SetCellSize(w, h) }

// LimitImageCells sets the largest number of rows or columns an image may span.
// A UI whose pictures have such a limit (the TUI's terminal graphics) sets it
// before it draws; until then there is none.
func LimitImageCells(n int) { picture.LimitCells(n) }
