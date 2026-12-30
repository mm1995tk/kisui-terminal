package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
)

// SetSizes takes the sizes the UI gave. A new screen size makes the scroll
// follow the cursor again.
func (a *State) SetSizes(s frame.Sizes) {
	if a.regions.Resize(s) {
		a.desk.Follow()
	}
}
