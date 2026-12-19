package gitdiff

import (
	"sort"

	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// BarRange returns the display rows [lo, hi) that cell i of a bar h cells
// high stands for: the n rows of the whole file spread over the bar, one row
// per cell when they fit.
func BarRange(i, h, n int) (lo, hi int) {
	if h <= 0 || n <= 0 {
		return 0, 0
	}
	if n <= h {
		return min(i, n), min(i+1, n)
	}
	lo, hi = i*n/h, (i+1)*n/h
	if hi <= lo {
		hi = lo + 1
	}
	return min(lo, n), min(hi, n)
}

// BarKinds returns the kind of change in every cell of a bar h cells high
// over total display rows ("" = none). A cell holding several kinds counts
// as a rewrite.
func BarKinds(total, h int, hunks []screen.Hunk) []screen.MarkKind {
	kinds := make([]screen.MarkKind, h)
	for i := range kinds {
		lo, hi := BarRange(i, h, total)
		for j := sort.Search(len(hunks), func(j int) bool { return hunks[j].End > lo }); j < len(hunks) && hunks[j].Start < hi; j++ {
			switch {
			case kinds[i] == "":
				kinds[i] = hunks[j].Kind
			case kinds[i] != hunks[j].Kind:
				kinds[i] = screen.MarkModified
			}
		}
	}
	return kinds
}

// HunksOf is the runs of rows of one kind of change, as the Pane tells them.
func HunksOf(rows []Row) []screen.Hunk {
	var out []screen.Hunk
	for i, r := range rows {
		if r.Hunk == HunkNone {
			continue
		}
		k := HunkMark(r.Hunk)
		if n := len(out); n > 0 && out[n-1].End == i && out[n-1].Kind == k {
			out[n-1].End++
			continue
		}
		out = append(out, screen.Hunk{Start: i, End: i + 1, Kind: k})
	}
	return out
}

func HunkMark(k HunkKind) screen.MarkKind {
	switch k {
	case HunkAdd:
		return screen.MarkAdded
	case HunkDel:
		return screen.MarkDeleted
	case HunkNone, HunkMod:
		// handled after the switch
	}
	return screen.MarkModified
}

// BarTarget is the first row to show when cell i of a bar h cells high, over
// n rows, is clicked: the one that puts the rows the cell stands for in the
// middle of the view. The diff view, plain editor and Markdown preview share it.
func BarTarget(i, h, n int) int {
	lo, _ := BarRange(i, h, n)
	return max(0, lo-h/2)
}
