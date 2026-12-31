package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/comparing"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/filetree"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// SideBar is the side bar: the file tree, and in the diff mode the list of changes below
// it. It is how high the two are and how far they are scrolled; a press on them is SidePointer.
type SideBar struct {
	regions *regions.State
	diff    *gitdiff.State
	tree    *explorer.Tree
}

// SideBar is the side bar.
func (a *State) SideBar() SideBar {
	return SideBar{regions: &a.regions, diff: a.desk.Diff(), tree: a.explorer}
}

// heights is the height of the side bar, and of the file tree in it
// (regions.State.SideHeights).
func (s SideBar) heights() (body, tree int) {
	return s.regions.SideHeights(s.diff.On(), s.diff.BandRows())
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
	s.tree.EnsureVisible(s.treeH() - 1)
	if s.diff.On() {
		s.diff.Fit(bodyH - s.treeH() - 1)
	}
}

// Wheel scrolls the side bar by wheel rows: the file tree, or the changed
// files below it in the diff mode, which row (of the screen's body) is over.
// bodyH is the height of the body.
func (s SideBar) Wheel(row, bodyH, wheel int) {
	if s.diff.On() && row >= s.treeH() {
		s.diff.Wheel(wheel, bodyH-s.treeH()-1)
	} else {
		s.tree.Wheel(wheel, s.treeH()-1)
	}
}

// SidePointer is a press on the side bar: it chooses a node of the file tree or of the list
// of changes, which opens a file.
type SidePointer struct {
	bar       SideBar
	tree      filetree.FileTree
	comparing comparing.Followup // does what the outcomes of diff mode ask
	stage     stage.Stage
}

// SidePointer is what a press on the side bar does.
func (a *State) SidePointer() SidePointer {
	return SidePointer{bar: a.SideBar(), tree: a.Tree(), comparing: a.comparing(), stage: a.stage()}
}

// Click is a left press on row sy of the side bar (double: the second
// press of a double click).
func (s SidePointer) Click(sy int, double bool) []event.Effect {
	if h := s.bar.treeH(); s.bar.diff.On() && sy >= h {
		if sy > h {
			if outs := s.bar.diff.Click(sy - 1 - h); outs != nil {
				return s.comparing.DiffDid(outs)
			}
		}
		s.stage.Focus(regions.FocusChanges)
		return nil
	}
	return s.tree.Did(s.bar.tree.Click(sy-1, double))
}

// PressNode is a left press on node i of all the nodes of the tree id (double:
// the second press of a double click). It is Click for a UI that scrolls the
// trees by itself.
func (s SidePointer) PressNode(id string, i int, double bool) []event.Effect {
	switch id {
	case shape.TreeFiles:
		return s.tree.Did(s.bar.tree.ClickNode(i, double))
	case shape.TreeChanges:
		if outs := s.bar.diff.ClickNode(i); outs != nil {
			return s.comparing.DiffDid(outs)
		}
		s.stage.Focus(regions.FocusChanges)
	}
	return nil
}
