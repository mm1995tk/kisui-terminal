package core

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/gitdiff"
)

// The side bar: the file tree, and in the diff mode the list of changes below
// it.

// MinSideSectionH is the least height of a section of the diff mode sidebar:
// a header and two rows.
const MinSideSectionH = 3

// BodyH is the number of rows between the diff mode header and the help and
// status lines.
func (a *Core) BodyH() int {
	if a.Gd.On {
		return max(0, a.ScreenH()-3-a.Gd.BandRows())
	}
	return max(0, a.ScreenH()-1)
}

// ExplorerH is the height of the file tree: the user's share of the sidebar
// (7/10 by default) in diff mode, all of it otherwise. The tree and CHANGES
// each keep at least MinSideSectionH rows. Without a tree
// (SetTreeHidden) it is 0, and CHANGES has the whole sidebar.
func (a *Core) ExplorerH() int {
	if a.GUI.treeHidden {
		return 0
	}
	if a.Gd.On {
		body := a.BodyH()
		if a.ExplorerShare() <= 0 {
			return body * 7 / 10
		}
		return Clamp(body*a.ExplorerShare()/100, MinSideSectionH, max(MinSideSectionH, body-MinSideSectionH))
	}
	return a.BodyH()
}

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

// ToggleSide shows or hides the sidebar.
func (a *Core) ToggleSide() {
	if a.single || (a.GUI.treeHidden && !a.ChangesListShown()) {
		return // nothing to show or hide: the tree is elsewhere and there is no CHANGES list
	}
	a.SetSide(!a.SideShown())
	if !a.SideShown() && (a.Focus == FocusExplorer || a.Focus == FocusChanges) {
		a.Focus = FocusEditor
	}
}

// ChangesOf is the list of changes, h rows high with the title.
func (a *Core) ChangesOf(h int) ChangesList {
	top := a.GitTopDir()
	return a.Gd.Changes(h, a.Review.ViewedCount(a.Gd.Files), func(path string) gitdiff.FileNotes {
		return gitdiff.FileNotes{
			Viewed:  a.Review.Viewed[path],
			Threads: len(a.Review.ThreadsIn(path)),
			Marks:   a.MarkCount(filepath.Join(top, path)),
		}
	})
}
