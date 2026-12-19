package core

import (
	"path/filepath"

	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// sidedata.go is the data the TUI draws its three panels from (the tree, the
// list of changes; docs/design/gui-protocol.md). They are not
// part of the Screen: the TUI makes its own rows of them. The GUI draws the
// tree and the changes from the tree API and git instead. Reading changes
// nothing.

// ChangesList is the list of changed files of the diff mode in the part that
// is in view (as FitChanges left it).
type ChangesList struct {
	Files   int  // number of changed files
	PR      bool // the base is a pull request, with its review
	Viewed  int  // PR: files marked as viewed
	Base    string
	Top     int // Rows[0] in the whole list
	Total   int // rows of the whole list; 0: it is loading, failed, or has no changes
	Loading bool
	Err     msg.Msg
	Rows    []ChangeRow
}

// ChangeRow is a directory or a file of the list.
type ChangeRow struct {
	Depth    int
	Name     string
	Dir      bool
	Closed   bool // Dir: its files are hidden
	Selected bool

	Status  string // a file: the Status of its diff.File ("added", "deleted", "renamed", "binary", ...)
	Added   int
	Deleted int
	Viewed  bool // PR: the file is marked as viewed
	Stale   bool // PR: the file changed after the review
	Threads int  // PR: review threads in the file
	Marks   int  // marks agents left on the file (shj mark)
}

// ChangesOf is the list of changes, h rows high with the title.
func (a *Core) ChangesOf(h int) ChangesList {
	g := &a.Gd
	pr := a.PrShown()
	vis := g.vis()
	l := ChangesList{
		Files:   len(g.Files),
		PR:      pr,
		Top:     g.scroll,
		Total:   len(vis),
		Loading: g.Loading,
		Err:     g.err,
		Viewed:  0,
		Base:    "",
		Rows:    nil,
	}
	if g.Base == BasePR && g.RightSide() == RightHead {
		l.Base = "PR←HEAD"
	} else if g.Base == BasePR {
		l.Base = "PR"
	} else {
		l.Base = "DIFF"
	}
	if pr {
		l.Viewed = g.Rv.viewedCount(g.Files)
	}
	for i := range max(0, h-1) {
		idx := g.scroll + i
		if idx >= len(vis) {
			break
		}
		row := g.Rows[vis[idx]]
		r := ChangeRow{
			Depth:    row.depth,
			Name:     row.name,
			Dir:      false,
			Closed:   false,
			Selected: false,
			Status:   "",
			Added:    0,
			Deleted:  0,
			Viewed:   false,
			Stale:    false,
			Threads:  0,
			Marks:    0,
		}
		if row.file < 0 {
			r.Dir, r.Closed = true, g.closed[row.path]
			r.Selected = g.selDir == row.path
			l.Rows = append(l.Rows, r)
			continue
		}
		f := g.Files[row.file]
		r.Selected = row.file == g.Sel && g.selDir == ""
		r.Status = f.Status
		r.Added, r.Deleted = f.Added, f.Deleted
		r.Marks = a.MarkCount(filepath.Join(a.GitTopDir(), f.Path()))
		if pr {
			r.Viewed = g.Rv.Viewed[f.Path()]
			r.Stale = a.IsStale(f.Path())
			r.Threads = len(g.Rv.threadsIn(f.Path()))
		}
		l.Rows = append(l.Rows, r)
	}
	return l
}
