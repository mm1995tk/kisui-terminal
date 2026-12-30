package regions

// Focus is the part of the screen that takes the keys.
type Focus int

const (
	FocusEditor Focus = iota
	FocusExplorer
	FocusTerminal
	FocusChanges // the CHANGES list in diff mode
)
