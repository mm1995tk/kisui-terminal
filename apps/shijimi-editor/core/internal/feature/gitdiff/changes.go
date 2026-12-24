package gitdiff

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"

// ChangesList is the list of changed files of the diff mode in the part that
// is in view (as State.Fit left it).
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

// FileNotes is what the rest of the editor has on a changed file: its review
// in the pull request shown, and the marks agents left on it.
type FileNotes struct {
	Viewed  bool // marked as viewed
	Threads int  // review threads
	Marks   int  // marks of agents (shj mark)
}

// Changes is the list of changes, h rows high with the title. viewed counts
// the files marked as viewed, and notes gives what there is on a file (by its
// path from the top of the repository); what they say of a review counts only
// while a pull request is shown.
func (g *State) Changes(h, viewed int, notes func(path string) FileNotes) ChangesList {
	pr := g.PrShown()
	vis := g.Vis()
	base := "DIFF"
	if g.Base == BasePR && g.RightSide() == RightHead {
		base = "PR←HEAD"
	} else if g.Base == BasePR {
		base = "PR"
	}
	if !pr {
		viewed = 0
	}
	var rows []ChangeRow
	for i := range max(0, h-1) {
		idx := g.Scroll + i
		if idx >= len(vis) {
			break
		}
		rows = append(rows, g.changesRowOf(g.Rows[vis[idx]], pr, notes))
	}
	return ChangesList{
		Files:   len(g.Files),
		PR:      pr,
		Top:     g.Scroll,
		Total:   len(vis),
		Loading: g.Loading,
		Err:     g.Err,
		Viewed:  viewed,
		Base:    base,
		Rows:    rows,
	}
}

// changesRowOf is row of the CHANGES list of g; pr tells whether the PR's
// review state (viewed, stale, threads) is shown.
func (g *State) changesRowOf(row TreeRow, pr bool, notes func(path string) FileNotes) ChangeRow {
	if row.File < 0 {
		return ChangeRow{
			Depth:    row.Depth,
			Name:     row.Name,
			Dir:      true,
			Closed:   g.Closed[row.Path],
			Selected: g.SelDir == row.Path,
			Status:   "",
			Added:    0,
			Deleted:  0,
			Viewed:   false,
			Stale:    false,
			Threads:  0,
			Marks:    0,
		}
	}
	f := g.Files[row.File]
	n := notes(f.Path())
	stale := false
	if pr {
		stale = g.IsStale(f.Path())
	} else {
		n.Viewed, n.Threads = false, 0
	}
	return ChangeRow{
		Depth:    row.Depth,
		Name:     row.Name,
		Dir:      false,
		Closed:   false,
		Selected: row.File == g.Sel && g.SelDir == "",
		Status:   f.Status,
		Added:    f.Added,
		Deleted:  f.Deleted,
		Viewed:   n.Viewed,
		Stale:    stale,
		Threads:  n.Threads,
		Marks:    n.Marks,
	}
}
