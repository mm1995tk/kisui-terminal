package gitdiff_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
)

// longDeletion is the diff, side by side, of a file of 40 lines whose lines
// 10-29 are deleted.
func longDeletion() (*gitdiff.View, []string) {
	var old, cur []string
	for i := range 40 {
		l := fmt.Sprintf("line%d", i)
		old = append(old, l)
		if i < 10 || i >= 30 {
			cur = append(cur, l)
		}
	}
	return comparing(old...), cur
}

func TestRowsOfTheTwoSides(t *testing.T) {
	dv, cur := longDeletion()
	build(dv, holding(cur...), true)
	for _, c := range []struct{ line, newRow, oldRow int }{
		{line: 0, newRow: 0, oldRow: 0},
		{line: 9, newRow: 9, oldRow: 9},
		{line: 10, newRow: 30, oldRow: 10}, // the line after the deletion
		{line: 19, newRow: 39, oldRow: 19},
		{line: 99, newRow: 39, oldRow: 39}, // past the end: the last line
	} {
		if n, o := dv.NewRow(c.line), dv.OldRow(c.line); n != c.newRow || o != c.oldRow {
			t.Errorf("line %d is on rows %d and %d, want %d and %d", c.line, n, o, c.newRow, c.oldRow)
		}
	}

	empty := comparing()
	b := holding("a", "b")
	build(empty, b, true)
	if got := empty.OldRow(3); got != 0 {
		t.Errorf("a line of an empty base is on row %d", got)
	}
	b.ScrollRow = 1
	empty.FollowOld(b, 0, 5)
	empty.SetLeftTop(b, 0, 5)
	if b.ScrollRow != 1 {
		t.Errorf("an empty base scrolled the view to %d", b.ScrollRow)
	}
}

// Wherever the cursor goes on either side, the view follows it with the rows
// that only the base has counted, and stays inside the file.
func TestFollowEitherSide(t *testing.T) {
	const h = 8
	dv, cur := longDeletion()
	b := holding(cur...)
	build(dv, b, true)
	last := len(dv.Rows()) - h
	shown := func(what string, line, row int) {
		t.Helper()
		top := dv.Start(b.ScrollRow)
		if row < top || row >= top+h || top > last {
			t.Errorf("%s line %d, on row %d, is not in the view from row %d", what, line, row, top)
		}
	}
	b.ScrollRow = 0
	for i := range dv.Old() {
		dv.FollowOld(b, i, h)
		shown("down: base", i, dv.OldRow(i))
	}
	for i := range slices.Backward(dv.Old()) {
		dv.FollowOld(b, i, h)
		shown("up: base", i, dv.OldRow(i))
	}
	for i := range cur {
		b.Cur.Row = i
		dv.FollowNew(b, h)
		top := dv.Start(b.ScrollRow)
		if row := dv.NewRow(i); row < top || row >= top+h {
			t.Errorf("line %d, on row %d, is not in the view from row %d", i, row, top)
		}
	}
}

// The first row of the view can be a line inside a deletion, where the buffer has
// no line: the base scrolled there keeps its place.
func TestLeftTopRoundTrip(t *testing.T) {
	dv, cur := longDeletion()
	b := holding(cur...)
	build(dv, b, true)
	for line := range 33 { // 40 rows in a view of 8 stop at row 32
		dv.SetLeftTop(b, line, 8)
		if got := dv.LeftTop(b.ScrollRow); got != line {
			t.Errorf("the base scrolled to line %d starts at line %d", line, got)
		}
	}
	dv.SetLeftTop(b, 20, 8)
	dv.StartNear(b, 20) // the scroll by lines of the buffer goes past the deletion
	if got := dv.Start(b.ScrollRow); got != 30 {
		t.Errorf("the view starts at row %d, want 30", got)
	}
}
