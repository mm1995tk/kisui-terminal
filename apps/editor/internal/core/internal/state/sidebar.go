package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// The side bar: the file tree, and in the diff mode the list of changes below
// it.

// sideHeights is the height of the side bar, and of the file tree in it
// (regions.State.SideHeights).
func (a *State) sideHeights() (body, tree int) {
	return a.regions.SideHeights(a.desk.Diff().On(), a.desk.Diff().BandRows())
}

// bodyH is the height of the side bar.
func (a *State) bodyH() int {
	body, _ := a.sideHeights()
	return body
}

// explorerH is the height of the file tree in it.
func (a *State) explorerH() int {
	_, tree := a.sideHeights()
	return tree
}

// fitSide keeps the file tree's selection on screen, and fits the list of
// changes below it in the diff mode; bodyH is the height of the side bar.
func (a *State) fitSide(bodyH int) {
	a.explorer.EnsureVisible(a.explorerH() - 1)
	if a.desk.Diff().On() {
		a.desk.Diff().Fit(bodyH - a.explorerH() - 1)
	}
}

// WheelSide scrolls the side bar by wheel rows: the file tree, or the changed
// files below it in the diff mode, which row (of the screen's body) is over.
// bodyH is the height of the body.
func (a *State) WheelSide(row, bodyH, wheel int) {
	if a.desk.Diff().On() && row >= a.explorerH() {
		a.desk.Diff().Wheel(wheel, bodyH-a.explorerH()-1)
	} else {
		a.explorer.Wheel(wheel, a.explorerH()-1)
	}
}

// ClickSide is a left press on row sy of the side bar (double: the second
// press of a double click).
func (a *State) ClickSide(sy int, double bool) []Effect {
	if a.desk.Diff().On() && sy >= a.explorerH() {
		if sy > a.explorerH() {
			if outs := a.desk.Diff().Click(sy - 1 - a.explorerH()); outs != nil {
				return a.diffDid(outs)
			}
		}
		return a.SetFocus(regions.FocusChanges)
	}
	return a.explored(a.explorer.Click(sy-1, double))
}

// PressNode is a left press on node i of all the nodes of the tree id (double:
// the second press of a double click). It is ClickSide for a UI that scrolls the
// trees by itself.
func (a *State) PressNode(id string, i int, double bool) []Effect {
	switch id {
	case shape.TreeFiles:
		return a.explored(a.explorer.ClickNode(i, double))
	case shape.TreeChanges:
		if outs := a.desk.Diff().ClickNode(i); outs != nil {
			return a.diffDid(outs)
		}
		return a.SetFocus(regions.FocusChanges)
	}
	return nil
}

// ToggleSide shows or hides the sidebar.
func (a *State) ToggleSide() {
	if a.single {
		return
	}
	a.SetSide(!a.regions.Layout().SideShown)
	if !a.regions.Layout().SideShown && (a.regions.Focus() == regions.FocusExplorer || a.regions.Focus() == regions.FocusChanges) {
		a.SetFocus(regions.FocusEditor)
	}
}
