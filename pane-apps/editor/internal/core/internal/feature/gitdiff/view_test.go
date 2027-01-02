package gitdiff_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

// comparing is the diff view of a file whose base has the lines old, not built
// yet.
func comparing(old ...string) *gitdiff.View {
	dv := gitdiff.ViewForTest("f", old)
	return &dv
}

// holding is a buffer with the lines ls.
func holding(ls ...string) *buffer.Buffer {
	b := buffer.New()
	b.Insert(strings.Join(ls, "\n"))
	return b
}

// build makes the rows of dv against b, with nothing hanging under its lines.
func build(dv *gitdiff.View, b *buffer.Buffer, split bool) {
	dv.Build(b, split, hang.Rows{Notes: nil, Bubble: hang.Bubble{After: 0, Rows: 0}}, 0)
}

func row(o, n int, k gitdiff.HunkKind) gitdiff.Row {
	return gitdiff.Row{Old: o, New: n, Changed: k != gitdiff.HunkNone, Hunk: k, Note: false, NoteOf: 0, Bubble: false}
}

func TestRowsOfAView(t *testing.T) {
	dv, b := comparing("a", "b", "c", "d", "e", ""), holding("a", "c", "d", "x", "e", "")
	build(dv, b, true)
	// split: a | (b -> -) | c d | (- -> x) | e
	want := []gitdiff.Row{
		row(0, 0, gitdiff.HunkNone), row(1, -1, gitdiff.HunkDel), row(2, 1, gitdiff.HunkNone), row(3, 2, gitdiff.HunkNone),
		row(-1, 3, gitdiff.HunkAdd), row(4, 4, gitdiff.HunkNone), row(5, 5, gitdiff.HunkNone),
	}
	if !slices.Equal(dv.Rows(), want) {
		t.Errorf("split rows = %v, want %v", dv.Rows(), want)
	}
	build(dv, b, false)
	if !slices.Equal(dv.Rows(), want) { // no line is on both sides of a change, so unified is the same
		t.Errorf("unified rows = %v, want %v", dv.Rows(), want)
	}
	if !dv.Changed()[3] || dv.Changed()[0] {
		t.Errorf("changed = %v", dv.Changed())
	}

	build(dv, holding("a", "B", "c", "d", "x", "e", ""), true) // b rewritten, x added
	if dv.Rows()[1].Hunk != gitdiff.HunkMod || dv.Rows()[dv.NewRow(4)].Hunk != gitdiff.HunkAdd {
		t.Errorf("a line rewritten and one added: rows = %v", dv.Rows())
	}
}

func TestInlineSpansFollowEdits(t *testing.T) {
	dv, b := comparing("alpha beta", "c", ""), holding("alpha gamma", "c")
	build(dv, b, true)
	if got := dv.NewSpans()[0]; len(got) != 1 || got[0] != (diff.Span{Start: 6, End: 10}) {
		t.Errorf("new spans = %v", got)
	}
	if got := dv.OldSpans()[0]; len(got) != 1 || got[0] != (diff.Span{Start: 6, End: 9}) {
		t.Errorf("old spans = %v", got)
	}
	// an edit recomputes the spans
	b.Lines[0] = []rune("alpha betaX")
	build(dv, b, true)
	if got := dv.NewSpans()[0]; len(got) != 1 || got[0] != (diff.Span{Start: 10, End: 11}) {
		t.Errorf("after edit: new spans = %v", got)
	}
	if _, ok := dv.OldSpans()[0]; ok {
		t.Errorf("after edit: old spans = %v (insertion only)", dv.OldSpans()[0])
	}
	// an unrelated line is marked as a whole
	b.Lines[0] = []rune("zzzzzzzzzzzzzz")
	build(dv, b, true)
	if len(dv.NewSpans()) != 0 || len(dv.OldSpans()) != 0 {
		t.Errorf("unrelated: %v %v", dv.OldSpans(), dv.NewSpans())
	}
}

func TestInlineBudgetBoundsOneBuild(t *testing.T) {
	var was, now []string
	for i := range 5000 {
		s := fmt.Sprintf("%03d %s", i, strings.Repeat("abcdefghij", 10))
		was, now = append(was, s), append(now, s+"X")
	}
	dv, b := comparing(was...), holding(now...)
	build(dv, b, true)
	first := len(dv.NewSpans())
	if first == 0 || first >= 5000 {
		t.Errorf("first build compared %d of 5000 pairs", first)
	}
	// later builds go on from the pairs already compared
	build(dv, b, true)
	if n := len(dv.NewSpans()); n <= first {
		t.Errorf("second build: %d after %d", n, first)
	}
}

func TestBarRange(t *testing.T) {
	// rows that fit: one per cell
	if lo, hi := gitdiff.BarRange(2, 10, 5); lo != 2 || hi != 3 {
		t.Errorf("fit: %d %d", lo, hi)
	}
	if lo, hi := gitdiff.BarRange(7, 10, 5); lo != 5 || hi != 5 {
		t.Errorf("past the end: %d %d", lo, hi)
	}
	// 100 rows on 10 cells: 10 each, covering every row once
	next := 0
	for i := range 10 {
		lo, hi := gitdiff.BarRange(i, 10, 100)
		if lo != next || hi-lo != 10 {
			t.Errorf("cell %d: %d %d", i, lo, hi)
		}
		next = hi
	}
}

func TestChangeBarKinds(t *testing.T) {
	var rows []gitdiff.Row
	for _, k := range []gitdiff.HunkKind{gitdiff.HunkNone, gitdiff.HunkAdd, gitdiff.HunkNone, gitdiff.HunkDel, gitdiff.HunkMod, gitdiff.HunkNone, gitdiff.HunkAdd, gitdiff.HunkDel} {
		rows = append(rows, row(0, 0, k))
	}
	if got := gitdiff.BarKinds(len(rows), 8, gitdiff.HunksOf(rows)); got[1] != style.MarkAdded || got[3] != style.MarkDeleted || got[4] != style.MarkModified || got[0] != "" {
		t.Errorf("1:1 = %v", got)
	}
	// 2 rows per cell: an add and a delete together count as a rewrite
	if got := gitdiff.BarKinds(len(rows), 4, gitdiff.HunksOf(rows)); got[0] != style.MarkAdded || got[1] != style.MarkDeleted || got[2] != style.MarkModified || got[3] != style.MarkModified {
		t.Errorf("2:1 = %v", got)
	}
}

// twenty is the lines linea … linet of a file, and the empty one after its last
// newline.
func twenty() []string {
	var ls []string
	for i := range 20 {
		ls = append(ls, "line"+string(rune('a'+i)))
	}
	return append(ls, "")
}

// changedPull is the view of a file a pull request changes: the base is twenty,
// and the head has two lines more after line 4 and line 10 of the base
// changed, so that the lines after line 4 have another number on each side:
// base line 10 is head line 12.
func changedPull(split bool) *gitdiff.View {
	was, now := twenty(), twenty()
	now[9] = "changed"
	dv := comparing(was...)
	build(dv, holding(slices.Insert(now, 4, "new1", "new2")...), split)
	return dv
}

func TestRowLines(t *testing.T) {
	head := func(n int) prline.Range { return prline.Line(prline.Head, n) }
	base := func(n int) prline.Range { return prline.Line(prline.Base, n) }
	dv := changedPull(true)
	// side by side: each pane shows the lines of its own side
	for _, c := range []struct {
		row   int
		left  bool
		lines []prline.Range
	}{
		{row: dv.NewRow(8), left: false, lines: []prline.Range{head(9)}}, // lineg: head line 9, base line 7
		{row: dv.NewRow(8), left: true, lines: []prline.Range{base(7)}},
		{row: dv.OldRow(9), left: true, lines: []prline.Range{base(10)}}, // linej, changed
		{row: dv.OldRow(9), left: false, lines: []prline.Range{head(12)}},
		{row: dv.NewRow(4), left: false, lines: []prline.Range{head(5)}}, // new1: the base has no line there
		{row: dv.NewRow(4), left: true, lines: nil},
		{row: -1, left: false, lines: nil},
		{row: len(dv.Rows()), left: true, lines: nil},
	} {
		if got := dv.RowLines(c.row, c.left); !slices.Equal(got, c.lines) {
			t.Errorf("side by side, row %d, left=%v: %v, want %v", c.row, c.left, got, c.lines)
		}
	}
	// one pane: a deleted line is of the base, an added one of the head,
	// and an unchanged line is a line of both
	dv = changedPull(false)
	for _, c := range []struct {
		row   int
		left  bool
		lines []prline.Range
	}{
		{row: dv.OldRow(9), left: false, lines: []prline.Range{base(10)}},
		{row: dv.NewRow(11), left: false, lines: []prline.Range{head(12)}},
		{row: dv.NewRow(8), left: false, lines: []prline.Range{head(9), base(7)}},
		{row: dv.NewRow(8), left: true, lines: nil}, // there is no pane of the base
	} {
		if got := dv.RowLines(c.row, c.left); !slices.Equal(got, c.lines) {
			t.Errorf("unified, row %d, left=%v: %v, want %v", c.row, c.left, got, c.lines)
		}
	}
	if dv.OldRow(9) == dv.NewRow(11) {
		t.Error("the deleted and the added line share a row in a unified diff")
	}
}

// A hunk holds lines of both sides, each counted in its own numbers.
func TestInHunkOfTheBase(t *testing.T) {
	dv := changedPull(true)
	// base: lines 2-7 around the added lines (after line 4), 7-13 around line 10
	for line, want := range map[int]bool{1: false, 2: true, 4: true, 7: true, 10: true, 13: true, 14: false, 20: false} {
		if got := dv.InHunk(prline.Line(prline.Base, line)); got != want {
			t.Errorf("base line %d in a hunk = %v, want %v", line, got, want)
		}
	}
	// head: lines 2-9 around lines 5-6, 9-15 around line 12
	for line, want := range map[int]bool{1: false, 2: true, 9: true, 15: true, 16: false} {
		if got := dv.InHunk(prline.Line(prline.Head, line)); got != want {
			t.Errorf("head line %d in a hunk = %v, want %v", line, got, want)
		}
	}
	if dv.InHunk(prline.Lines(prline.Base, 13, 14)) || !dv.InHunk(prline.Lines(prline.Base, 9, 11)) || dv.InHunk(prline.None(prline.Base)) {
		t.Error("a run of lines is in a hunk when its two ends are")
	}
}

// The three lines on each side of a change are in its hunk, also around lines
// that only the base has.
func TestInHunkOfTheHead(t *testing.T) {
	changed := twenty()
	changed[9] = "changed"
	for _, c := range []struct {
		name string
		was  []string
		now  []string
		want map[int]bool // by row of the head, 0-based
	}{
		{
			name: "line 10 changed", was: twenty(), now: changed,
			want: map[int]bool{5: false, 6: true, 9: true, 12: true, 13: false},
		},
		{
			// the deletion sits between rows 3 and 4 of the head
			name: "line 5 deleted",
			was:  []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"},
			now:  []string{"1", "2", "3", "4", "6", "7", "8", "9", "10"},
			want: map[int]bool{0: false, 1: true, 3: true, 6: true, 7: false},
		},
	} {
		for _, split := range []bool{true, false} {
			dv := comparing(c.was...)
			build(dv, holding(c.now...), split)
			for row, want := range c.want {
				if got := dv.InHunk(prline.Line(prline.Head, row+1)); got != want {
					t.Errorf("%s, split %v: row %d in a hunk = %v", c.name, split, row, got)
				}
			}
		}
	}
}
