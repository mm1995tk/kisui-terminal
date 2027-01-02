package gitdiff

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

// State is the state of diff mode.
type State struct {
	on      bool
	base    string       // the left side: BaseHead or BasePR
	right   string       // the right side: RightWork (also when empty) or RightHead
	head    string       // the commit HEAD was when the list was read (RightHead shows it)
	rev     string       // revision of the left side
	pr      *prdata.Info // the pull request whose base is compared with (BasePR)
	split   bool
	left    bool         // the cursor is on the left side (see internal/core/internal/desk/diff.go)
	files   []*diff.File // in the order of the CHANGES tree
	rows    []TreeRow
	byAbs   map[string]*diff.File
	sel     int             // index into Files
	selDir  string          // path of the selected folder row; "" when a file is selected
	closed  map[string]bool // folder paths (see TreeRow.Path) that are collapsed
	scroll  int             // first row of Rows shown
	loading bool
	err     msg.Msg
	gen     int
	ticks   int
	prSeq   int // bumped when the mode changes; older PR lookups are dropped

	// files (paths from the repository top) whose working tree differs from
	// the pull request's head commit; StaleAll when that commit is missing
	stale    map[string]bool
	staleAll bool
	drift    HeadDrift // HEAD against its remote; read only while a side is HEAD
}

// NewState is diff mode closed, side by side once it opens.
func NewState() State {
	return State{
		on:       false,
		base:     "",
		right:    "",
		head:     "",
		rev:      "",
		pr:       nil,
		split:    true,
		left:     false,
		files:    nil,
		rows:     nil,
		byAbs:    nil,
		sel:      0,
		selDir:   "",
		closed:   nil,
		scroll:   0,
		loading:  false,
		err:      msg.S(""),
		gen:      0,
		ticks:    0,
		prSeq:    0,
		stale:    nil,
		staleAll: false,
		drift:    noDrift(),
	}
}

// On reports whether diff mode is open.
func (g *State) On() bool { return g.on }

// Base is the left side: BaseHead or BasePR.
func (g *State) Base() string { return g.base }

// Head is the commit HEAD was when the list was read, which RightHead shows.
func (g *State) Head() string { return g.head }

// Rev is the revision of the left side.
func (g *State) Rev() string { return g.rev }

// Pr is the pull request whose base is compared with, or was last.
func (g *State) Pr() *prdata.Info { return g.pr }

// Split reports whether diffs are shown side by side.
func (g *State) Split() bool { return g.split }

// Left reports whether the cursor is on the left side of the diff.
func (g *State) Left() bool { return g.left }

// Files is the changed files, in the order of the CHANGES tree.
func (g *State) Files() []*diff.File { return g.files }

// Rows is the rows of the CHANGES tree.
func (g *State) Rows() []TreeRow { return g.rows }

// ByAbs is the changed files by their absolute path.
func (g *State) ByAbs() map[string]*diff.File { return g.byAbs }

// Scroll is the first row of the CHANGES tree in view.
func (g *State) Scroll() int { return g.scroll }

// Gen tells one reading of the list from the next.
func (g *State) Gen() int { return g.gen }

// PrSeq tells what is looked up of a pull request for the mode as it is now from what
// was looked up before it changed.
func (g *State) PrSeq() int { return g.prSeq }

// DriftSides tells which sides of diff mode are HEAD while HEAD has drifted
// from its remote (left: the pair's left side, right: its right side) and
// the reason. Neither is set when neither side is HEAD ("PR's base <-
// working tree"), whatever the drift.
func (g *State) DriftSides() (left, right bool, note msg.Msg) {
	if !g.on || !g.drift.Drifted() {
		return false, false, msg.S("")
	}
	left, right = g.base == BaseHead, g.RightSide() == RightHead
	if !left && !right {
		return false, false, msg.S("")
	}
	return left, right, g.drift.Text()
}

// Apply shows the changed files of m, unless the diff mode moved on since it
// was asked for; top is the top of the repository. When the list of a pull
// request could not be read, the mode falls back to HEAD <- working tree so
// that it stays usable, and the error is told.
func (g *State) Apply(m Loaded, top string) []Outcome {
	if m.Gen != g.gen {
		return nil
	}
	g.loading = false
	if m.Err != nil {
		g.err = msg.Of(m.Err)
		if m.Base == BasePR {
			// fall back to HEAD <- working tree so the mode stays usable
			g.base, g.right, g.pr = BaseHead, RightWork, nil
			g.err = msg.S("")
			return refused(msg.Of(m.Err))
		}
		return nil
	}
	g.err = msg.S("")
	g.rev, g.head = m.Rev, m.Head
	if m.Pr != nil {
		g.pr = m.Pr
	}
	g.stale, g.staleAll, g.drift = m.Stale, m.StaleAll, m.Drift
	sel, selDir := "", g.selDir
	if f := g.File(); f != nil {
		sel = f.Path()
	}
	g.files, g.rows = ChangeTree(m.Files)
	if !g.HasFolder(selDir) {
		selDir = ""
	}
	g.selDir = selDir
	g.byAbs = map[string]*diff.File{}
	for i, f := range g.files {
		g.byAbs[filepath.Join(top, f.Path())] = f
		if f.Path() == sel && selDir == "" {
			g.sel = i
		}
	}
	g.sel = clamp(g.sel, 0, max(0, len(g.files)-1))
	// a selection that fell into a collapsed folder moves to the folder
	if vis := g.Vis(); len(vis) > 0 {
		g.SelectRow(vis[VisPos(vis, g.SelRow())])
	}
	return nil
}

func (g *State) File() *diff.File {
	if g.selDir != "" || g.sel < 0 || g.sel >= len(g.files) {
		return nil
	}
	return g.files[g.sel]
}

// RightSide is the right side of diff mode: RightWork or RightHead.
func (g *State) RightSide() string { return NormRight(g.right) }

// Sides is the pair diff mode compares now.
func (g *State) Sides() Sides { return Sides{Left: g.base, Right: g.RightSide()} }

// Fit scrolls the list so that the selected row is in view, in a list
// whose body is body rows high. It is the part of drawing the list that
// changes state, so it runs before drawing (fit).
func (g *State) Fit(body int) {
	vis := g.Vis()
	if p := VisPos(vis, g.SelRow()); len(g.rows) > 0 {
		if p < g.scroll {
			g.scroll = p
		}
		if p >= g.scroll+body {
			g.scroll = p - body + 1
		}
	}
	g.scroll = clamp(g.scroll, 0, max(0, len(vis)-body))
}

// HeadShown reports whether diff mode shows HEAD on the right, with the list
// of changes read for it.
func (g *State) HeadShown() bool {
	return g.on && g.RightSide() == RightHead && !g.loading && g.head != ""
}

// PrShown reports whether diff mode compares with a pull request's base.
func (g *State) PrShown() bool {
	return g.on && g.base == BasePR && g.pr != nil
}

// ShownPR is the pull request whose base diff mode compares with, or nil when
// it does not (PrShown).
func (g *State) ShownPR() *prdata.Info {
	if !g.PrShown() {
		return nil
	}
	return g.pr
}

// IsStale reports whether file p (from the repository top) differs from the
// pull request's head commit, so its line numbers may not match GitHub's.
func (g *State) IsStale(p string) bool {
	return g.staleAll || g.stale[p]
}

// BandRows is the rows the band over diff mode takes: 1 while a side that
// is HEAD has drifted from its remote, otherwise 0.
func (g *State) BandRows() int {
	if _, _, note := g.DriftSides(); !note.IsZero() {
		return 1
	}
	return 0
}
