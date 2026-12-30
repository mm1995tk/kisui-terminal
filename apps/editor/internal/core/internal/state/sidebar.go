package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// The side bar: the file tree, and in the diff mode the list of changes below
// it.

// MinSideSectionH is the least height of a section of the diff mode sidebar:
// a header and two rows.
const MinSideSectionH = 3

// bodyH is the number of rows between the diff mode header and the help and
// status lines.
func (a *State) bodyH() int {
	if a.desk.Diff().On() {
		return max(0, a.regions.Sizes().ScreenH-3-a.desk.Diff().BandRows())
	}
	return max(0, a.regions.Sizes().ScreenH-1)
}

// explorerH is the height of the file tree: the user's share of the sidebar
// (7/10 by default) in diff mode, all of it otherwise. The tree and CHANGES
// each keep at least MinSideSectionH rows.
func (a *State) explorerH() int {
	if a.desk.Diff().On() {
		body := a.bodyH()
		if a.regions.Layout().ExplorerShare <= 0 {
			return body * 7 / 10
		}
		return frame.Clamp(body*a.regions.Layout().ExplorerShare/100, MinSideSectionH, max(MinSideSectionH, body-MinSideSectionH))
	}
	return a.bodyH()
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

// changesOf is the list of changes, h rows high with the title.
func (a *State) changesOf(h int) gitdiff.ChangesList {
	return a.changesFrom(a.desk.Diff().Scroll(), max(0, h-1))
}

// allChanges is the list of changes with all its rows.
func (a *State) allChanges() gitdiff.ChangesList { return a.changesFrom(0, len(a.desk.Diff().Vis())) }

// changesFrom is the list of changes: rows of it from top on.
func (a *State) changesFrom(first, rows int) gitdiff.ChangesList {
	top := a.desk.Top()
	return a.desk.Diff().Changes(first, rows, a.review().ViewedCount(a.desk.Diff().Files()), func(path string) gitdiff.FileNotes {
		return gitdiff.FileNotes{
			Viewed:  a.review().IsViewed(path),
			Threads: len(a.review().ThreadsIn(path)),
			Marks:   a.link.MarkCount(filepath.Join(top, path)),
		}
	})
}

// sideView is the side bar in the room r: the file tree, and in the diff mode
// the list of changes below it. nil while it is not on screen.
func (a *State) sideView(r frame.Room) view.View {
	if !a.regions.Layout().SideShown {
		return nil
	}
	h, treeH := r.SideRows, a.explorerH()
	fileTop, fileRows, changes := a.explorer.Scroll(), max(0, treeH-1), a.changesOf
	if r.Whole {
		fileTop, fileRows, changes = 0, len(a.explorer.Flat()), func(int) gitdiff.ChangesList { return a.allChanges() }
	}
	open := ""
	if t := a.desk.Cur(); t != nil {
		open = t.Path()
	}
	files := shape.Files(a.explorer, a.root, open, fileTop, fileRows, a.focusIn(regions.FocusExplorer))
	if !a.desk.Diff().On() {
		return files
	}
	return view.Split{
		Head:   view.NoBar(),
		Border: view.BorderTree,
		First:  files,
		Second: shape.Changes(changes(h-treeH), a.focusIn(regions.FocusChanges)),
		Active: 0,
	}
}
