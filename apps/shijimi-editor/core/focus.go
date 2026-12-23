package core

// Focus is the part of the screen that takes the keys.
type Focus int

const (
	FocusEditor Focus = iota
	FocusExplorer
	FocusTerminal
	FocusChanges // the CHANGES list in diff mode
)

// SetFocus moves the keys to f (always the editor in single-file mode).
func (a *Core) SetFocus(f Focus) []Effect {
	if a.single {
		f = FocusEditor
	}
	if f == FocusExplorer {
		f = a.explorerFocus()
	}
	if f != a.Focus {
		a.keyHelp = AreaNone // the list belongs to the place that had the focus
	}
	a.Focus = f
	a.port.TermFocus(f == FocusTerminal)
	return nil
}

// FocusIn reports whether region f has the keys: it is the focused one and no
// floating window (palette, project search) is over it.
func (a *Core) FocusIn(f Focus) bool { return a.Focus == f && !a.overlayOpen() }

// overlayOpen reports whether a floating window (palette or project search)
// has the keyboard.
func (a *Core) overlayOpen() bool { return a.Pal.Open || a.Search.Open }
