package core

// Layout is what the UI shows of the regions it lays out, as far as the core
// needs to know: whether the sidebar and the terminal panel are open, and
// the shares the user dragged the borders to. The UI owns
// them (a GUI keeps its own) and hands the core a Layout whenever
// one changes. The core asks for a change through the Port (ShowSide, ...) and
// reads the last Layout it was given.
type Layout struct {
	SideShown, TermShown bool
	// ExplorerShare is the file tree's share of the diff mode sidebar in
	// percent (0 = automatic).
	ExplorerShare int
	// ResizeMode is whether the keys move the borders.
	ResizeMode bool
	// TermInPane is whether the terminal is not a panel of the UI but a pane
	// of something outside it (a terminal multiplexer). The core then leaves
	// showing, focusing and hiding it to the UI: it says TermToggle, ShowTerm,
	// TermRun and TermPaste, and keeps neither TermShown nor the terminal focus.
	TermInPane bool
}

// ResizeTarget is a border the user drags or moves with the keys.
type ResizeTarget int

const (
	ResizeNone ResizeTarget = iota
	ResizeSide
	ResizeTerm
	ResizePreview
	ResizeDiff
	ResizeExplorer
)

// GUIFront is what the GUI around the editor (kisui-terminal) shows in place
// of the editor and what it asks the editor to do.
type GUIFront struct {
	treeHidden bool // the file tree is not in the sidebar (SetTreeHidden)
	changes    bool // the GUI shows the CHANGES of the diff mode against HEAD (GUIFront.SetChanges)
	changesPR  bool // the GUI shows those against a pull request too (GUIFront.SetChangesPR)
	// focusExplorer asks the GUI to focus its file explorer (GUIFront.SetFocusExplorer); nil outside a GUI workspace.
	focusExplorer func() error
	// focusChanges asks the GUI to focus its CHANGES list (GUIFront.SetFocusChanges); nil outside a GUI workspace.
	focusChanges func() error
	// changesSpace: the next key follows a Space pressed in the GUI CHANGES list (changes-key).
	changesSpace bool
}

// SetLayout takes the layout the UI gave.
func (a *Core) SetLayout(l Layout) { a.layout = l }

// SideShown reports whether the sidebar is wanted on screen. It is not on
// screen when the file tree is hidden (SetTreeHidden) and there is no CHANGES
// list to show; SideVisible says what is drawn.
func (a *Core) SideShown() bool { return a.layout.SideShown }

// SideVisible reports whether the sidebar is on screen: it is shown and has
// something in it. Without a file tree it has CHANGES in diff mode only (and not when the GUI shows them: GUIFront.SetChanges).
func (a *Core) SideVisible() bool {
	return a.layout.SideShown && (!a.GUI.treeHidden || a.ChangesListShown())
}

// SetChanges says the GUI shows the CHANGES list of the diff mode against
// HEAD in its own sidebar (the shj in the primary terminal of a GUI workspace
// whose kisui replied "changes"). The shj then draws no list of its own for
// that diff mode and tells the GUI the list instead (ChangesReport). The diff
// mode against a pull request keeps the shj's own list unless the GUI also
// shows that one (GUIFront.SetChangesPR).
func (gf *GUIFront) SetChanges(on bool) { gf.changes = on }

// SetChangesPR says the GUI also shows the CHANGES list of the diff mode
// against a pull request (the kisui replied "changesPR"). It has an effect only
// together with GUIFront.SetChanges.
func (gf *GUIFront) SetChangesPR(on bool) { gf.changesPR = on }

// changesFor reports whether the GUI lists the changes of the diff mode
// against base.
func (gf *GUIFront) changesFor(base string) bool {
	return gf.changes && (base == BaseHead || (base == BasePR && gf.changesPR))
}

// ChangesListShown reports whether the shj draws the CHANGES list itself: in
// diff mode, unless the GUI shows the list of its base (HEAD or the PR).
func (a *Core) ChangesListShown() bool {
	return a.Gd.On && !a.GUI.changesFor(a.Gd.Base)
}

// ChangesListInGUI reports whether the GUI shows the CHANGES list now: in diff
// mode, with the GUI listing the changes of its base (HEAD or the PR).
func (a *Core) ChangesListInGUI() bool {
	return a.Gd.On && a.GUI.changesFor(a.Gd.Base)
}

// SetTreeHidden takes the file tree out of the sidebar, or puts it back. It is
// for a shj whose tree is somewhere else (the GUI sidebar, for the shj in the
// primary terminal of a workspace). The sidebar then holds only the CHANGES
// list of diff mode, and nothing moves the keys to the tree.
func (a *Core) SetTreeHidden(on bool) {
	a.GUI.treeHidden = on
	if on && a.Focus == FocusExplorer {
		a.Focus = a.explorerFocus()
	}
}

// SetFocusExplorer sets how Space e asks the GUI to focus the file explorer that
// stands in for the hidden file tree. f returns an error when the GUI cannot
// (a kisui that does not know the request); the keys then go where they would
// without it. Pass nil outside a GUI workspace.
func (gf *GUIFront) SetFocusExplorer(f func() error) { gf.focusExplorer = f }

// SetFocusChanges sets how Space g c (and the "Diff: Go to the changes list"
// command) asks the GUI to focus the CHANGES list it shows (GUIFront.SetChanges).
// f returns an error when the GUI cannot (a kisui that does not know the
// request); nothing moves then. Pass nil outside a GUI workspace.
func (gf *GUIFront) SetFocusChanges(f func() error) { gf.focusChanges = f }

// TreeHidden reports whether the file tree is left out of the sidebar.
func (gf *GUIFront) TreeHidden() bool { return gf.treeHidden }

// explorerFocus is where the keys go when they would go to the file tree: the
// tree itself, or without one, the CHANGES list in diff mode and the editor
// otherwise.
func (a *Core) explorerFocus() Focus {
	switch {
	case !a.GUI.treeHidden:
		return FocusExplorer
	case a.ChangesListShown():
		return FocusChanges
	}
	return FocusEditor
}

// TermShown reports whether the terminal panel is on screen.
func (a *Core) TermShown() bool { return a.layout.TermShown }

// TermInPane reports whether the UI's terminal is a pane outside the UI.
func (a *Core) TermInPane() bool { return a.layout.TermInPane }

// ExplorerShare is the file tree's share of the diff mode sidebar in percent
// (0 = automatic).
func (a *Core) ExplorerShare() int { return a.layout.ExplorerShare }

// InResizeMode reports whether the keys move the borders.
func (a *Core) InResizeMode() bool { return a.layout.ResizeMode }

// SetSide shows or hides the sidebar. The core goes on as if it were done;
// the UI's Layout confirms it.
func (a *Core) SetSide(on bool) { a.layout.SideShown = on; a.port.ShowSide(on) }

// SetTerm shows or hides the terminal panel.
func (a *Core) SetTerm(on bool) { a.layout.TermShown = on; a.port.ShowTerm(on) }

// DragBorder starts a drag of the border r with the pointer.
func (a *Core) DragBorder(r ResizeTarget) { a.port.DragBorder(r) }

// StartResize starts moving the borders with the keys.
func (a *Core) StartResize() []Effect {
	a.layout.ResizeMode = true
	a.Status.Info("resize.hint")
	a.port.StartResize()
	return nil
}

// ResetPanes puts the borders back where they start.
func (a *Core) ResetPanes() {
	a.layout.ExplorerShare = 0
	a.port.ResetPanes()
}

// ResizeExitKey reports whether key leaves the resize mode. The core leaves it
// itself on these keys, as the UI may not push a Layout back (a GUI keeps its
// borders to itself); the UI still gets the key to stop its own drawing.
func ResizeExitKey(key string) bool {
	switch key {
	case "esc", "enter", "q", "alt+r":
		return true
	}
	return false
}

// ToggleTerm shows or hides the terminal panel and moves the focus with it.
func (a *Core) ToggleTerm() []Effect {
	if a.single {
		return nil
	}
	if a.TermInPane() {
		a.port.TermToggle()
		return nil
	}
	if a.TermShown() && a.Focus == FocusTerminal {
		a.SetTerm(false)
		return a.SetFocus(FocusEditor)
	}
	a.SetTerm(true)
	return a.SetFocus(FocusTerminal)
}
