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
// is in view (as gitDiff.Fit left it).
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
	pr := a.Gd.PrShown()
	vis := g.vis()
	base := "DIFF"
	if g.Base == BasePR && g.RightSide() == RightHead {
		base = "PR←HEAD"
	} else if g.Base == BasePR {
		base = "PR"
	}
	viewed := 0
	if pr {
		viewed = g.Rv.viewedCount(g.Files)
	}
	var rows []ChangeRow
	for i := range max(0, h-1) {
		idx := g.scroll + i
		if idx >= len(vis) {
			break
		}
		rows = append(rows, a.changesRowOf(g, g.Rows[vis[idx]], pr))
	}
	return ChangesList{
		Files:   len(g.Files),
		PR:      pr,
		Top:     g.scroll,
		Total:   len(vis),
		Loading: g.Loading,
		Err:     g.err,
		Viewed:  viewed,
		Base:    base,
		Rows:    rows,
	}
}

// changesRowOf is row of the CHANGES list of g; pr tells whether the PR's
// review state (viewed, stale, threads) is shown.
func (a *Core) changesRowOf(g *gitDiff, row changeRow, pr bool) ChangeRow {
	if row.file < 0 {
		return ChangeRow{
			Depth:    row.depth,
			Name:     row.name,
			Dir:      true,
			Closed:   g.closed[row.path],
			Selected: g.selDir == row.path,
			Status:   "",
			Added:    0,
			Deleted:  0,
			Viewed:   false,
			Stale:    false,
			Threads:  0,
			Marks:    0,
		}
	}
	f := g.Files[row.file]
	viewed, stale, threads := false, false, 0
	if pr {
		viewed = g.Rv.Viewed[f.Path()]
		stale = a.Gd.IsStale(f.Path())
		threads = len(g.Rv.threadsIn(f.Path()))
	}
	return ChangeRow{
		Depth:    row.depth,
		Name:     row.name,
		Dir:      false,
		Closed:   false,
		Selected: row.file == g.Sel && g.selDir == "",
		Status:   f.Status,
		Added:    f.Added,
		Deleted:  f.Deleted,
		Viewed:   viewed,
		Stale:    stale,
		Threads:  threads,
		Marks:    a.MarkCount(filepath.Join(a.GitTopDir(), f.Path())),
	}
}
