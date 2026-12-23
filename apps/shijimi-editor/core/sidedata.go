package core

// sidedata.go is the data the TUI draws its three panels from (the tree, the
// list of changes; docs/design/gui-protocol.md). They are not
// part of the Screen: the TUI makes its own rows of them. The GUI draws the
// tree and the changes from the tree API and git instead. Reading changes
// nothing.

// ChangesOf is the list of changes, h rows high with the title.
func (a *Core) ChangesOf(h int) ChangesList {
	return a.Gd.Changes(h, a.GitTopDir(), a.MarkCount)
}
