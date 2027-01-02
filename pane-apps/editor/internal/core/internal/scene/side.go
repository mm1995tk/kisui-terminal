package scene

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// Side is the side bar: the file tree, and in the diff mode the list of changes below it.
type Side struct {
	Desk  *desk.State
	Tree  *explorer.Tree
	Pulls *pullreq.State   // the files that were viewed, and their threads
	Link  *agentlink.State // the marks of the files

	Root     string
	TreeRows int // the height of the file tree

	OnTree, OnChanges bool // which of them has the keys
}

// Changes is the list of changes, h rows high with the title.
func (x Side) Changes(h int) gitdiff.ChangesList {
	return x.changesFrom(x.Desk.Diff().Scroll(), max(0, h-1))
}

// changesFrom is the list of changes: rows of it from first on.
func (x Side) changesFrom(first, rows int) gitdiff.ChangesList {
	top, d, review := x.Desk.Top(), x.Desk.Diff(), x.Pulls.Review()
	return d.Changes(first, rows, review.ViewedCount(d.Files()), func(path string) gitdiff.FileNotes {
		return gitdiff.FileNotes{
			Viewed:  review.IsViewed(path),
			Threads: len(review.ThreadsIn(path)),
			Marks:   x.Link.MarkCount(filepath.Join(top, path)),
		}
	})
}

// Cursor is the selected row of the list that has the keys when on has the focus, counted
// from the top of the side bar, which is h rows high, and how many levels down its name is.
// ok is false when it is out of view, and when neither list has them. A floating window over
// the side bar does not take the cursor away, as it does OnTree and OnChanges.
func (x Side) Cursor(on regions.Focus, h int) (row, depth int, ok bool) {
	switch on {
	case regions.FocusExplorer:
		e := x.Tree
		if e.Sel() >= e.Scroll() && e.Sel() < min(len(e.Flat()), e.Scroll()+x.TreeRows-1) {
			return 1 + e.Sel() - e.Scroll(), e.Flat()[e.Sel()].Depth(), true // the first row is its title
		}
	case regions.FocusChanges:
		if !x.Desk.Diff().On() {
			break
		}
		for i, r := range x.Changes(h - x.TreeRows).Rows {
			if r.Selected {
				return x.TreeRows + 1 + i, r.Depth, true
			}
		}
	case regions.FocusEditor, regions.FocusTerminal:
		// not in the side bar
	}
	return 0, 0, false
}

// View is the side bar in the room r.
func (x Side) View(r frame.Room) view.View {
	files := x.files(r.Whole)
	if !x.Desk.Diff().On() {
		return files
	}
	changes := x.Changes(r.SideRows - x.TreeRows)
	if r.Whole {
		changes = x.changesFrom(0, len(x.Desk.Diff().Vis()))
	}
	return view.Split{
		Head:   view.NoBar(),
		Border: view.BorderTree,
		First:  files,
		Second: shape.Changes(changes, x.OnChanges),
		Active: 0,
	}
}

// files is the file tree: the rows of it in view, or all of them (whole).
func (x Side) files(whole bool) view.View {
	top, rows := x.Tree.Scroll(), max(0, x.TreeRows-1)
	if whole {
		top, rows = 0, len(x.Tree.Flat())
	}
	open := ""
	if t := x.Desk.Cur(); t != nil {
		open = t.Path()
	}
	return shape.Files(x.Tree, x.Root, open, top, rows, x.OnTree)
}
