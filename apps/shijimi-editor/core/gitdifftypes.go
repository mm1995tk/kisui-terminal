package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/gitdiff"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// Diff mode's state and its diff views live in gitdiff, which ui/ cannot
// import; core holds them with what needs the rest of the editor (the tabs)
// and names for the UIs the types and values they draw with.

// gitDiff is the state of diff mode (Core.Gd).
type gitDiff struct{ gitdiff.State }

// DiffView caches the comparison of one tab's buffer with its base.
type DiffView struct {
	gitdiff.View

	// Left is the base as a read-only tab, the one the keys act on while the
	// cursor is on the left side. It is made when that side first takes the
	// cursor (diffleft.go).
	Left *Tab
}

type (
	// Sides is a pair of sides diff mode compares.
	Sides = gitdiff.Sides
	// HeadDrift is how the local HEAD stands against its remote.
	HeadDrift = gitdiff.HeadDrift
)

// The sides of diff mode (gitdiff.State.Base and Right).
const (
	BaseHead  = gitdiff.BaseHead
	BasePR    = gitdiff.BasePR
	RightWork = gitdiff.RightWork
	RightHead = gitdiff.RightHead
)

// BarRange returns the display rows [lo, hi) that cell i of a bar h cells
// high stands for (gitdiff.BarRange).
func BarRange(i, h, n int) (lo, hi int) { return gitdiff.BarRange(i, h, n) }

// BarKinds returns the kind of change in every cell of a bar h cells high
// over total display rows (gitdiff.BarKinds).
func BarKinds(total, h int, hunks []screen.Hunk) []screen.MarkKind {
	return gitdiff.BarKinds(total, h, hunks)
}

// BarTarget is the first row to show when cell i of a bar h cells high, over
// n rows, is clicked (gitdiff.BarTarget).
func BarTarget(i, h, n int) int { return gitdiff.BarTarget(i, h, n) }
