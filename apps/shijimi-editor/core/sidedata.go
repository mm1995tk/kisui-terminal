package core

import (
	"path/filepath"

	"github.com/mm1995tk/shijimi-editor/core/internal/feature/gitdiff"
)

// sidedata.go is the data the TUI draws its three panels from (the tree, the
// list of changes; docs/design/gui-protocol.md). They are not
// part of the Screen: the TUI makes its own rows of them. The GUI draws the
// tree and the changes from the tree API and git instead. Reading changes
// nothing.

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
