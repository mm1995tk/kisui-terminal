package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
)

// SetSizes takes the sizes the UI gave. A new screen size makes the scroll
// follow the cursor again.
func (a *State) SetSizes(s frame.Sizes) {
	if a.regions.Resize(s) {
		a.follow = true
	}
}

// Sizes is the sizes the core last was given.
func (a *State) Sizes() frame.Sizes { return a.regions.Sizes() }

// Clamp is v kept within [lo, hi].
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
