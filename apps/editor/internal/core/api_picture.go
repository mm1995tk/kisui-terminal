package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"

// ImageView is an image that is shown.
type ImageView = picture.View

// CellSize is the cell size in pixels that images are sized with.
func CellSize() (w, h int) { return picture.CellSize() }

// FitImage is the size an image of sw x sh pixels is shown at in a box of
// w x h cells (picture.Fit).
func FitImage(sw, sh, w, h int) (pw, ph, cols, rows int) { return picture.Fit(sw, sh, w, h) }
