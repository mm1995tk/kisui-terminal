package pointing

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
)

// SideBar is the side bar: the file tree, and in the diff mode the list of changes below
// it. It is how high the two are and how far they are scrolled; a press on them is SidePointer.
type SideBar struct {
	regions *regions.State
	diff    *gitdiff.State
	tree    *explorer.Tree
}

// NewSideBar is the side bar with tree and, in the diff mode, the changes of diff.
func NewSideBar(regions *regions.State, diff *gitdiff.State, tree *explorer.Tree) SideBar {
	return SideBar{regions: regions, diff: diff, tree: tree}
}

// heights is the height of the side bar, and of the file tree in it
// (regions.State.SideHeights).
func (s SideBar) heights() (body, tree int) {
	return s.regions.SideHeights(s.diff.On(), s.diff.BandRows())
}

// BodyH is the height of the side bar.
func (s SideBar) BodyH() int {
	body, _ := s.heights()
	return body
}

// TreeH is the height of the file tree in it.
func (s SideBar) TreeH() int {
	_, tree := s.heights()
	return tree
}

// Fit keeps the file tree's selection on screen, and fits the list of
// changes below it in the diff mode; bodyH is the height of the side bar.
func (s SideBar) Fit(bodyH int) {
	s.tree.EnsureVisible(s.TreeH() - 1)
	if s.diff.On() {
		s.diff.Fit(bodyH - s.TreeH() - 1)
	}
}

// Wheel scrolls the side bar by wheel rows: the file tree, or the changed
// files below it in the diff mode, which row (of the screen's body) is over.
// bodyH is the height of the body.
func (s SideBar) Wheel(row, bodyH, wheel int) {
	if s.diff.On() && row >= s.TreeH() {
		s.diff.Wheel(wheel, bodyH-s.TreeH()-1)
	} else {
		s.tree.Wheel(wheel, s.TreeH()-1)
	}
}

// SidePointer is a press on the side bar: it chooses a node of the file tree or of the list
// of changes, which opens a file.
type SidePointer struct {
	bar     SideBar
	treeDid func([]explorer.Outcome) []event.Effect // does what the outcomes of the file tree ask
	diffDid func([]gitdiff.Outcome) []event.Effect  // and those of diff mode
	stage   stage.Stage
}

// NewSidePointer is what a press on bar does. treeDid does what the outcomes of the file tree
// ask, and diffDid those of diff mode.
func NewSidePointer(
	bar SideBar, treeDid func([]explorer.Outcome) []event.Effect, diffDid func([]gitdiff.Outcome) []event.Effect, stage stage.Stage,
) SidePointer {
	return SidePointer{bar: bar, treeDid: treeDid, diffDid: diffDid, stage: stage}
}

// Click is a left press on row sy of the side bar (double: the second
// press of a double click).
func (s SidePointer) Click(sy int, double bool) []event.Effect {
	if h := s.bar.TreeH(); s.bar.diff.On() && sy >= h {
		if sy > h {
			if outs := s.bar.diff.Click(sy - 1 - h); outs != nil {
				return s.diffDid(outs)
			}
		}
		s.stage.Focus(regions.FocusChanges)
		return nil
	}
	return s.treeDid(s.bar.tree.Click(sy-1, double))
}

// PressNode is a left press on node i of all the nodes of the tree id (double:
// the second press of a double click). It is Click for a UI that scrolls the
// trees by itself.
func (s SidePointer) PressNode(id string, i int, double bool) []event.Effect {
	switch id {
	case shape.TreeFiles:
		return s.treeDid(s.bar.tree.ClickNode(i, double))
	case shape.TreeChanges:
		if outs := s.bar.diff.ClickNode(i); outs != nil {
			return s.diffDid(outs)
		}
		s.stage.Focus(regions.FocusChanges)
	}
	return nil
}
