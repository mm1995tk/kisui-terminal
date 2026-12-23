package core

// The side bar: the file tree, and in the diff mode the list of changes below
// it. These take rows of the side bar and hand them to the one they are over.

// FitSide keeps the file tree's selection on screen, and fits the list of
// changes below it in the diff mode; bodyH is the height of the side bar.
func (a *Core) FitSide(bodyH int) {
	if !a.GUI.treeHidden {
		a.Explorer.EnsureVisible(a.ExplorerH() - 1)
	}
	if a.ChangesListShown() {
		a.Gd.Fit(bodyH - a.ExplorerH() - 1)
	}
}

// WheelSide scrolls the side bar by wheel rows: the file tree, or the changed
// files below it in the diff mode, which row (of the screen's body) is over.
// bodyH is the height of the body.
func (a *Core) WheelSide(row, bodyH, wheel int) {
	if a.ChangesListShown() && row >= a.ExplorerH() {
		a.Gd.Wheel(wheel, bodyH-a.ExplorerH()-1)
	} else {
		a.Explorer.Wheel(wheel, a.ExplorerH()-1)
	}
}

// ClickSide is a left press on row sy of the side bar (double: the second
// press of a double click).
func (a *Core) ClickSide(sy int, double bool) []Effect {
	if a.ChangesListShown() && sy >= a.ExplorerH() {
		if sy > a.ExplorerH() {
			if outs := a.Gd.Click(sy - 1 - a.ExplorerH()); outs != nil {
				return a.diffDid(outs)
			}
		}
		return a.SetFocus(FocusChanges)
	}
	return a.explored(a.Explorer.Click(sy-1, double))
}
