package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
)

type (
	// Sides is a pair of sides diff mode compares.
	Sides = gitdiff.Sides
	// HeadDrift is how the local HEAD stands against its remote.
	HeadDrift = gitdiff.HeadDrift
	// ChangesList is the list of changes.
	ChangesList = gitdiff.ChangesList
	// ChangeRow is a row of ChangesList.
	ChangeRow = gitdiff.ChangeRow
	// DiffSide is the side of the diff a text shows.
	DiffSide = gitdiff.DiffSide
	// Hunk is a run of rows of one kind of change.
	Hunk = gitdiff.Hunk
)

// The sides of a diff a text shows (Text.Side).
const (
	SideOld     = gitdiff.SideOld
	SideNew     = gitdiff.SideNew
	SideUnified = gitdiff.SideUnified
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
func BarKinds(total, h int, hunks []gitdiff.Hunk) []style.MarkKind {
	return gitdiff.BarKinds(total, h, hunks)
}

// BarTarget is the first row to show when cell i of a bar h cells high, over
// n rows, is clicked (gitdiff.BarTarget).
func BarTarget(i, h, n int) int { return gitdiff.BarTarget(i, h, n) }

// DiffSingle reports whether f is shown in one pane: a file that is not in
// the base (HEAD or a pull request's base) has nothing to put on the left.
func DiffSingle(f *DiffFile) bool { return gitdiff.Single(f) }
