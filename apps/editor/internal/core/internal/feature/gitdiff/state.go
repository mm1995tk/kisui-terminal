package gitdiff

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/diff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prdata"
)

// State is the state of diff mode.
type State struct {
	On      bool
	Base    string       // the left side: BaseHead or BasePR
	Right   string       // the right side: RightWork (also when empty) or RightHead
	Head    string       // the commit HEAD was when the list was read (RightHead shows it)
	Rev     string       // revision of the left side
	Pr      *prdata.Info // the pull request whose base is compared with (BasePR)
	Split   bool
	Left    bool         // the cursor is on the left side (see internal/core/internal/editor/diffleft.go)
	Files   []*diff.File // in the order of the CHANGES tree
	Rows    []TreeRow
	ByAbs   map[string]*diff.File
	Sel     int             // index into Files
	SelDir  string          // path of the selected folder row; "" when a file is selected
	Closed  map[string]bool // folder paths (see TreeRow.Path) that are collapsed
	Scroll  int             // first row of Rows shown
	Loading bool
	Err     msg.Msg
	Gen     int
	Ticks   int
	PrSeq   int // bumped when the mode changes; older PR lookups are dropped

	// files (paths from the repository top) whose working tree differs from
	// the pull request's head commit; StaleAll when that commit is missing
	Stale    map[string]bool
	StaleAll bool
	Drift    HeadDrift // HEAD against its remote; read only while a side is HEAD
}

// NewState is diff mode closed, side by side once it opens.
func NewState() State {
	return State{
		On:       false,
		Base:     "",
		Right:    "",
		Head:     "",
		Rev:      "",
		Pr:       nil,
		Split:    true,
		Left:     false,
		Files:    nil,
		Rows:     nil,
		ByAbs:    nil,
		Sel:      0,
		SelDir:   "",
		Closed:   nil,
		Scroll:   0,
		Loading:  false,
		Err:      msg.Msg{Key: "", Args: nil},
		Gen:      0,
		Ticks:    0,
		PrSeq:    0,
		Stale:    nil,
		StaleAll: false,
		Drift:    noDrift(),
	}
}

// DriftSides tells which sides of diff mode are HEAD while HEAD has drifted
// from its remote (left: the pair's left side, right: its right side) and
// the reason. Neither is set when neither side is HEAD ("PR's base <-
// working tree"), whatever the drift.
func (g *State) DriftSides() (left, right bool, note msg.Msg) {
	if !g.On || !g.Drift.Drifted() {
		return false, false, msg.Msg{Key: "", Args: nil}
	}
	left, right = g.Base == BaseHead, g.RightSide() == RightHead
	if !left && !right {
		return false, false, msg.Msg{Key: "", Args: nil}
	}
	return left, right, g.Drift.Text()
}

// Apply shows the changed files of m, unless the diff mode moved on since it
// was asked for; top is the top of the repository. When the list of a pull
// request could not be read, the mode falls back to HEAD <- working tree so
// that it stays usable, and the error is told.
func (g *State) Apply(m Loaded, top string) []Outcome {
	if m.Gen != g.Gen {
		return nil
	}
	g.Loading = false
	if m.Err != nil {
		g.Err = msg.Of(m.Err)
		if m.Base == BasePR {
			// fall back to HEAD <- working tree so the mode stays usable
			g.Base, g.Right, g.Pr = BaseHead, RightWork, nil
			g.Err = msg.Msg{Key: "", Args: nil}
			return refused(msg.Of(m.Err))
		}
		return nil
	}
	g.Err = msg.Msg{Key: "", Args: nil}
	g.Rev, g.Head = m.Rev, m.Head
	if m.Pr != nil {
		g.Pr = m.Pr
	}
	g.Stale, g.StaleAll, g.Drift = m.Stale, m.StaleAll, m.Drift
	sel, selDir := "", g.SelDir
	if f := g.File(); f != nil {
		sel = f.Path()
	}
	g.Files, g.Rows = ChangeTree(m.Files)
	if !g.HasFolder(selDir) {
		selDir = ""
	}
	g.SelDir = selDir
	g.ByAbs = map[string]*diff.File{}
	for i, f := range g.Files {
		g.ByAbs[filepath.Join(top, f.Path())] = f
		if f.Path() == sel && selDir == "" {
			g.Sel = i
		}
	}
	g.Sel = clamp(g.Sel, 0, max(0, len(g.Files)-1))
	// a selection that fell into a collapsed folder moves to the folder
	if vis := g.Vis(); len(vis) > 0 {
		g.SelectRow(vis[VisPos(vis, g.SelRow())])
	}
	return nil
}

func (g *State) File() *diff.File {
	if g.SelDir != "" || g.Sel < 0 || g.Sel >= len(g.Files) {
		return nil
	}
	return g.Files[g.Sel]
}

// RightSide is the right side of diff mode: RightWork or RightHead.
func (g *State) RightSide() string { return NormRight(g.Right) }

// Sides is the pair diff mode compares now.
func (g *State) Sides() Sides { return Sides{Left: g.Base, Right: g.RightSide()} }

// Fit scrolls the list so that the selected row is in view, in a list
// whose body is body rows high. It is the part of drawing the list that
// changes state, so it runs before drawing (fit).
func (g *State) Fit(body int) {
	vis := g.Vis()
	if p := VisPos(vis, g.SelRow()); len(g.Rows) > 0 {
		if p < g.Scroll {
			g.Scroll = p
		}
		if p >= g.Scroll+body {
			g.Scroll = p - body + 1
		}
	}
	g.Scroll = clamp(g.Scroll, 0, max(0, len(vis)-body))
}

// HeadShown reports whether diff mode shows HEAD on the right, with the list
// of changes read for it.
func (g *State) HeadShown() bool {
	return g.On && g.RightSide() == RightHead && !g.Loading && g.Head != ""
}

// PrShown reports whether diff mode compares with a pull request's base.
func (g *State) PrShown() bool {
	return g.On && g.Base == BasePR && g.Pr != nil
}

// ShownPR is the pull request whose base diff mode compares with, or nil when
// it does not (PrShown).
func (g *State) ShownPR() *prdata.Info {
	if !g.PrShown() {
		return nil
	}
	return g.Pr
}

// IsStale reports whether file p (from the repository top) differs from the
// pull request's head commit, so its line numbers may not match GitHub's.
func (g *State) IsStale(p string) bool {
	return g.StaleAll || g.Stale[p]
}

// BandRows is the rows the band over diff mode takes: 1 while a side that
// is HEAD has drifted from its remote, otherwise 0.
func (g *State) BandRows() int {
	if _, _, note := g.DriftSides(); !note.IsZero() {
		return 1
	}
	return 0
}
