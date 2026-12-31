package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// SideBar is the side bar: the file tree, and in the diff mode the list of changes below
// it. It is how high the two are, and the pointer on them.
type SideBar struct {
	Regions   *regions.State
	Diff      *gitdiff.State
	Tree      FileTree
	comparing comparing // does what the outcomes of diff mode ask
}

// SideBar is the side bar.
func (a *State) SideBar() SideBar {
	return SideBar{Regions: &a.regions, Diff: a.desk.Diff(), Tree: a.Tree(), comparing: a.comparing()}
}

// heights is the height of the side bar, and of the file tree in it
// (regions.State.SideHeights).
func (s SideBar) heights() (body, tree int) {
	return s.Regions.SideHeights(s.Diff.On(), s.Diff.BandRows())
}

// bodyH is the height of the side bar.
func (s SideBar) bodyH() int {
	body, _ := s.heights()
	return body
}

// treeH is the height of the file tree in it.
func (s SideBar) treeH() int {
	_, tree := s.heights()
	return tree
}

// fit keeps the file tree's selection on screen, and fits the list of
// changes below it in the diff mode; bodyH is the height of the side bar.
func (s SideBar) fit(bodyH int) {
	s.Tree.Files.Tree.EnsureVisible(s.treeH() - 1)
	if s.Diff.On() {
		s.Diff.Fit(bodyH - s.treeH() - 1)
	}
}

// Wheel scrolls the side bar by wheel rows: the file tree, or the changed
// files below it in the diff mode, which row (of the screen's body) is over.
// bodyH is the height of the body.
func (s SideBar) Wheel(row, bodyH, wheel int) {
	if s.Diff.On() && row >= s.treeH() {
		s.Diff.Wheel(wheel, bodyH-s.treeH()-1)
	} else {
		s.Tree.Files.Tree.Wheel(wheel, s.treeH()-1)
	}
}

// Click is a left press on row sy of the side bar (double: the second
// press of a double click).
func (s SideBar) Click(sy int, double bool) []Effect {
	if s.Diff.On() && sy >= s.treeH() {
		if sy > s.treeH() {
			if outs := s.Diff.Click(sy - 1 - s.treeH()); outs != nil {
				return s.comparing.diffDid(outs)
			}
		}
		s.Tree.Files.Stage.Focus(regions.FocusChanges)
		return nil
	}
	return s.Tree.did(s.Tree.Files.Tree.Click(sy-1, double))
}

// PressNode is a left press on node i of all the nodes of the tree id (double:
// the second press of a double click). It is Click for a UI that scrolls the
// trees by itself.
func (s SideBar) PressNode(id string, i int, double bool) []Effect {
	switch id {
	case shape.TreeFiles:
		return s.Tree.did(s.Tree.Files.Tree.ClickNode(i, double))
	case shape.TreeChanges:
		if outs := s.Diff.ClickNode(i); outs != nil {
			return s.comparing.diffDid(outs)
		}
		s.Tree.Files.Stage.Focus(regions.FocusChanges)
	}
	return nil
}
