package gitdiff

import (
	"sort"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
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
func BarKinds(total, h int, hunks []Hunk) []style.MarkKind {
	kinds := make([]style.MarkKind, h)
	for i := range kinds {
		lo, hi := BarRange(i, h, total)
		for j := sort.Search(len(hunks), func(j int) bool { return hunks[j].End > lo }); j < len(hunks) && hunks[j].Start < hi; j++ {
			switch {
			case kinds[i] == "":
				kinds[i] = hunks[j].Kind
			case kinds[i] != hunks[j].Kind:
				kinds[i] = style.MarkModified
			}
		}
	}
	return kinds
}

// HunksOf is the runs of rows of one kind of change, as the Pane tells them.
func HunksOf(rows []Row) []Hunk {
	var out []Hunk
	for i, r := range rows {
		if r.Hunk == HunkNone {
			continue
		}
		k := HunkMark(r.Hunk)
		if n := len(out); n > 0 && out[n-1].End == i && out[n-1].Kind == k {
			out[n-1].End++
			continue
		}
		out = append(out, Hunk{Start: i, End: i + 1, Kind: k})
	}
	return out
}

func HunkMark(k HunkKind) style.MarkKind {
	switch k {
	case HunkAdd:
		return style.MarkAdded
	case HunkDel:
		return style.MarkDeleted
	case HunkNone, HunkMod:
		// handled after the switch
	}
	return style.MarkModified
}

// BarTarget is the first row to show when cell i of a bar h cells high, over
// n rows, is clicked: the one that puts the rows the cell stands for in the
// middle of the view. The diff view, plain editor and Markdown preview share it.
func BarTarget(i, h, n int) int {
	lo, _ := BarRange(i, h, n)
	return max(0, lo-h/2)
}

// BarClick scrolls the view, laid out by g, of the buffer b to the part
// of the file that the bar cell at row y stands for.
func (dv *View) BarClick(b *buffer.Buffer, g frame.DiffGeom, y int) {
	if y < g.Top || y >= g.Top+g.H {
		return
	}
	dv.SetTop(b, BarTarget(y-g.Top, g.H, len(dv.rows)), g.H) // g.H is the rows of the diff; the top may lie in a deletion
}
