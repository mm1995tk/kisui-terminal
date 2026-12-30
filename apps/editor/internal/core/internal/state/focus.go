package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"

// SetFocus moves the keys to f (always the editor in single-file mode). After
// the start nothing else moves them, so that the `?` list closes with them.
func (a *State) SetFocus(f regions.Focus) []Effect {
	if a.single {
		f = regions.FocusEditor
	}
	a.regions.SetFocus(f)
	a.out.ui.TermFocus(f == regions.FocusTerminal)
	return nil
}

// FocusIn reports whether region f has the keys: it is the focused one and no
// floating window (palette, project search) is over it.
func (a *State) FocusIn(f regions.Focus) bool { return a.regions.Focus() == f && !a.overlayOpen() }

// overlayOpen reports whether a floating window (palette or project search)
// has the keyboard.
func (a *State) overlayOpen() bool { return a.pal.Open() || a.search.Open() }
