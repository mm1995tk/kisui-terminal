package state_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
)

// longDeletionDiff is diff mode (split or unified) on a.txt, whose working
// tree deletes lines 20 to 59 of the 100 lines of HEAD: display rows 20 to 59
// exist only on the base side. It returns the core after the first frame,
// the tab and its diff view, and the rows of text the view shows.
func longDeletionDiff(t *testing.T, split bool) (*editor, *desk.Tab, *desk.DiffView, int) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	file := filepath.Join(dir, "a.txt")
	var head, work []string
	for i := range 100 {
		l := fmt.Sprintf("line %d", i)
		head = append(head, l)
		if i < 20 || i >= 60 {
			work = append(work, l)
		}
	}
	if err := os.WriteFile(file, []byte(strings.Join(head, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	if err := os.WriteFile(file, []byte(strings.Join(work, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newCoreAt(dir, file)
	resized(a, 100, 30)
	inside(a).Desk.Diff().Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Split = split
	readChanges(a, gitdiff.BaseHead, gitdiff.RightWork, nil)
	inside(a).Files.Open(file)
	resized(a, 100, 30) // the rows to edit again, now that the diff's heading takes one
	tb := a.Facts().Cur.Text()
	dv := a.DiffSides().DiffFor(tb)
	if dv == nil {
		t.Fatal("no diff view")
	}
	h := max(0, inside(a).Regions.Sizes().EditRows)
	if h <= 0 || len(dv.Rows()) < 100 {
		t.Fatalf("split %v: %d rows to show, %d display rows", split, h, len(dv.Rows()))
	}
	fit(a, tb, 80, inside(a).Regions.Sizes().EditRows) // the frame after opening the file
	return a, tb, dv, h
}

// The wheel scrolls the diff view one display row at a time over a long
// deletion too: the rows that exist only on the base side are not skipped in
// one step, in either direction.
func TestWheelDiffScrollsThroughDeletionRowByRow(t *testing.T) {
	for _, split := range []bool{true, false} {
		a, tb, dv, h := longDeletionDiff(t, split)
		last := len(dv.Rows()) - h
		for want := 1; want <= last; want++ {
			a.Scroll().Wheel(1)
			fit(a, tb, 80, inside(a).Regions.Sizes().EditRows)
			if got := dv.Start(tb.Buf.ScrollRow); got != want {
				t.Fatalf("split %v: wheel down to row %d, the view starts at %d", split, want, got)
			}
		}
		a.Scroll().Wheel(1)
		if got := dv.Start(tb.Buf.ScrollRow); got != last {
			t.Errorf("split %v: wheel down past the end starts at %d, want %d", split, got, last)
		}
		for want := last - 1; want >= 0; want-- {
			a.Scroll().Wheel(-1)
			fit(a, tb, 80, inside(a).Regions.Sizes().EditRows)
			if got := dv.Start(tb.Buf.ScrollRow); got != want {
				t.Fatalf("split %v: wheel up to row %d, the view starts at %d", split, want, got)
			}
		}
	}
}

// A click on the change bar where it stands for the deletion shows the rows
// of the deletion, not the line after it.
func TestDiffBarClickStopsInDeletion(t *testing.T) {
	a, tb, dv, h := longDeletionDiff(t, true)
	g := frame.DiffGeom{
		Top:    2,
		H:      h,
		LeftW:  0,
		RightX: 0,
		RightW: 0,
		BarX:   0,
	}
	for y := g.Top; y < g.Top+g.H; y++ {
		want := min(gitdiff.BarTarget(y-g.Top, g.H, len(dv.Rows())), len(dv.Rows())-h)
		dv.BarClick(tb.Buf, g, y)
		fit(a, tb, 80, inside(a).Regions.Sizes().EditRows)
		if got := dv.Start(tb.Buf.ScrollRow); got != want {
			t.Errorf("bar cell %d: the view starts at %d, want %d", y-g.Top, got, want)
		}
	}
}

// A scroll that moves the buffer's scroll alone (Ctrl+Alt+D, Ctrl+Alt+U) after
// the wheel stopped inside the deletion does not keep the rows the wheel went
// into it: back on the same line, the view starts at that line.
func TestDiffScrollForgetsRowsInDeletion(t *testing.T) {
	a, tb, dv, _ := longDeletionDiff(t, true)
	a.Scroll().Wheel(25) // row 25, six rows into the deletion below line 19
	fit(a, tb, 80, inside(a).Regions.Sizes().EditRows)
	if got := dv.Start(tb.Buf.ScrollRow); got != 25 {
		t.Fatalf("the wheel put the view at %d, want 25", got)
	}
	a.Update(ctrlAltD)
	fit(a, tb, 80, inside(a).Regions.Sizes().EditRows)
	a.Update(ctrlAltU)
	fit(a, tb, 80, inside(a).Regions.Sizes().EditRows)
	if tb.Buf.ScrollRow != 19 {
		t.Fatalf("Ctrl+Alt+D and Ctrl+Alt+U did not come back to line 19 (%d)", tb.Buf.ScrollRow)
	}
	if got := dv.Start(tb.Buf.ScrollRow); got != 19 {
		t.Errorf("back on line 19 the view starts at %d, want 19", got)
	}
}
