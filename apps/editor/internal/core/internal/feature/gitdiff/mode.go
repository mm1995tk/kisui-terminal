package gitdiff

import (
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/diff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The mode: opening it, the pair of sides it compares, and closing it.

// refreshTicks is how many ticks pass between refreshes of the list of
// changes.
const refreshTicks = 3

// Reload reads the list of changes again for the sides compared now. The list
// on screen stays as it is until the result arrives; only Show marks it as
// loading.
func (g *State) Reload() []Outcome {
	g.Gen++
	return []Outcome{Read{Gen: g.Gen, Base: g.Base, Right: g.Right, PR: g.Pr}}
}

// Tick is called at every tick of the watch over the files: the list of changes
// is read again every few ticks, and at once when an open file changed on disk.
func (g *State) Tick(changed bool) []Outcome {
	if !g.On {
		return nil
	}
	g.Ticks++
	if !changed && g.Ticks%refreshTicks != 0 {
		return nil
	}
	return g.Reload()
}

// Open opens diff mode, HEAD <- working tree or the pull request's base <-
// working tree, as base says. It reloads the list when the left side already is
// base, and otherwise goes to that pair.
func (g *State) Open(base string) []Outcome {
	if g.On && g.Base == base {
		return g.Reload()
	}
	if base == BasePR {
		return g.findBranchPR(RightWork, false)
	}
	return g.Show(BaseHead, RightWork, nil)
}

// Toggle opens diff mode against HEAD, or closes it.
func (g *State) Toggle() []Outcome {
	if g.On {
		return g.Close()
	}
	return g.Show(BaseHead, RightWork, nil)
}

// Cycle moves on to the next pair of SideCycle. From HEAD <- working tree it
// looks up the branch's pull request first, and stays where it is when the
// branch has none.
func (g *State) Cycle() []Outcome {
	if !g.On {
		return nil
	}
	i := slices.Index(SideCycle, g.Sides())
	return g.openSides(SideCycle[(i+1)%len(SideCycle)])
}

// openSides opens diff mode with the pair s. A pair with the pull request's
// base keeps the pull request shown, with its review; otherwise it looks up the
// branch's, and only says so when the branch has none.
func (g *State) openSides(s Sides) []Outcome {
	if s.Left != BasePR {
		return g.Show(BaseHead, RightWork, nil)
	}
	if g.PrShown() {
		return g.Show(BasePR, s.Right, g.Pr)
	}
	return g.findBranchPR(s.Right, true)
}

// Show opens the diff mode of right (RightWork or RightHead) against base (or
// the pull request pr).
func (g *State) Show(base, right string, pr *prdata.Info) []Outcome {
	g.PrSeq++
	g.On = true
	g.Base, g.Right, g.Pr = base, right, pr
	g.Stale, g.StaleAll, g.Drift = nil, false, noDrift()
	g.Loading = true // just opened or switched: nothing trustworthy to show yet
	return append([]Outcome{Opened{}}, g.Reload()...)
}

// Close closes diff mode.
func (g *State) Close() []Outcome {
	g.PrSeq++
	g.On = false
	g.Left = false
	return append([]Outcome{Closed{}}, said(msg.T(dict.Dict.DiffClosed))...)
}

// Command is ":gitdiff [on|off|head|pr|pr-head|cycle|split|unified]". head
// (on), pr and pr-head open the pair they name (HEAD <- working tree, the pull
// request's base <- working tree, the pull request's base <- HEAD), or reload
// it when it is already shown; cycle is Cycle.
func (g *State) Command(arg string) []Outcome {
	f := strings.Fields(arg)
	if len(f) == 0 {
		return g.Open(BaseHead)
	}
	switch f[0] {
	case "on", "head":
		return g.Open(BaseHead)
	case "pr", "pr-head":
		right := RightWork
		if f[0] == "pr-head" {
			right = RightHead
		}
		s := Sides{Left: BasePR, Right: right}
		if g.On && g.Sides() == s {
			return g.Reload()
		}
		return g.openSides(s)
	case "cycle":
		return g.Cycle()
	case "off":
		if g.On {
			return g.Close()
		}
		return nil
	case "split":
		g.Split = true
		return []Outcome{Follow{}}
	case "unified":
		g.Split = false
		return []Outcome{Follow{}}
	}
	return refused(msg.T(dict.Dict.DiffUsage))
}

// ToggleSplit switches the diff view between side by side and unified.
func (g *State) ToggleSplit() []Outcome {
	g.Split = !g.Split
	g.Left = false // the unified diff has no left side
	return []Outcome{Follow{}}
}

// Cross moves the cursor to the left side (left) or the right side of the diff
// of the changed file f. ok is false when it cannot: there is a left side only
// in the side by side diff of a file that is in the base.
func (g *State) Cross(f *diff.File, left bool) (outs []Outcome, ok bool) {
	if left && !g.SplitShown(f) {
		return said(msg.T(dict.Dict.DiffNoLeft)), false
	}
	if g.Left != left {
		outs = []Outcome{Crossed{}}
	}
	g.Left = left
	return outs, true
}

// SplitShown reports whether the diff of the changed file f has a pane for the
// base.
func (g *State) SplitShown(f *diff.File) bool { return g.Split && !Single(f) }

// ---- the files ----

// FileAt returns the changed file at path (an absolute one) whose diff is
// shown, or nil when the file is shown as it is.
func (g *State) FileAt(path string) *diff.File {
	if !g.On || path == "" {
		return nil
	}
	f := g.ByAbs[path]
	if f == nil || f.Status == "binary" || f.Status == "deleted" {
		return nil
	}
	return f
}

// Choose opens the changed file f, or says that there is none to open.
func (g *State) Choose(f *diff.File) []Outcome {
	if f.Status == "deleted" {
		return said(msg.T1(dict.Dict.DiffDeleted, f.Path()))
	}
	g.Left = false
	return []Outcome{Chosen{Path: f.Path()}}
}

// Fresh reports whether dv compares against the base of the changed file f as
// diff mode has it now.
func (g *State) Fresh(dv *View, f *diff.File) bool {
	return dv.Rev == g.Rev && dv.Single == Single(f)
}
