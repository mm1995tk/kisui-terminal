package state

// Focus is the part of the screen that takes the keys.
type Focus int

const (
	FocusEditor Focus = iota
	FocusExplorer
	FocusTerminal
	FocusChanges // the CHANGES list in diff mode
)

// SetFocus moves the keys to f (always the editor in single-file mode). After
// the start nothing else moves them, so that the `?` list closes with them.
func (a *State) SetFocus(f Focus) []Effect {
	if a.single {
		f = FocusEditor
	}
	if f != a.focus {
		a.keyHelp = AreaNone // the list belongs to the place that had the focus
	}
	a.focus = f
	a.out.ui.TermFocus(f == FocusTerminal)
	return nil
}

// FocusIn reports whether region f has the keys: it is the focused one and no
// floating window (palette, project search) is over it.
func (a *State) FocusIn(f Focus) bool { return a.focus == f && !a.overlayOpen() }

// overlayOpen reports whether a floating window (palette or project search)
// has the keyboard.
func (a *State) overlayOpen() bool { return a.pal.Open() || a.search.Open() }
