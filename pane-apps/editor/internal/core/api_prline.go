package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"

// The lines of a pull request's diff that a review thread is on (PrThread.Lines):
// a side of the diff together with the lines, which a UI cannot take apart
// into a bare line number.
type (
	PrSide  = prline.Side
	PrLines = prline.Range
)

// The two sides of the diff of a pull request.
const (
	PrHead = prline.Head // the head commit: the right side
	PrBase = prline.Base // the base: the left side
)

// PrLineRange is lines first to last (1-based) of side; one line when first
// is 0 or equal to last.
func PrLineRange(side PrSide, first, last int) PrLines { return prline.Lines(side, first, last) }
