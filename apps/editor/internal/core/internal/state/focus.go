package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// stage is which region has the keys and which are shown.
func (a *State) stage() stage.Stage {
	return stage.Stage{Regions: &a.regions, UI: a.out.ui, Single: a.single}
}

// SetFocus moves the keys to f (always the editor in single-file mode).
func (a *State) SetFocus(f regions.Focus) []Effect {
	a.stage().Focus(f)
	return nil
}

// focusIn reports whether region f has the keys: it is the focused one and no
// floating window (palette, project search) is over it.
func (a *State) focusIn(f regions.Focus) bool { return a.regions.Focus() == f && !a.overlayOpen() }

// overlayOpen reports whether a floating window (palette or project search)
// has the keyboard.
func (a *State) overlayOpen() bool { return a.pal.Open() || a.search.Open() }
