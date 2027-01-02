package shape_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// diffOf is the diff of the text cur with the base old, side by side or not.
func diffOf(old, cur string, split bool) shape.Diff {
	src := plainSource(cur)
	dv := gitdiff.ViewForTest("a.go", strings.Split(old, "\n"))
	dv.Build(src.Buf, split, src.Under, 0)
	mode := gitdiff.NewState()
	return shape.Diff{View: &dv, File: src, Base: nil, Mode: &mode, OnBase: false, Marked: nil}
}

// paneRows is the lines of p, "number text" each: "-" where the side has no line, and
// with the kind of the change at the end.
func paneRows(p shape.Pane) string {
	var out []string
	for _, l := range p.Lines {
		if l.Blank {
			out = append(out, "-")
			continue
		}
		var row strings.Builder
		fmt.Fprintf(&row, "%d", l.No)
		for _, sp := range l.Spans {
			row.WriteString(sp.Text)
		}
		for _, m := range l.Marks {
			fmt.Fprintf(&row, " %s", m.Kind)
		}
		out = append(out, row.String())
	}
	return strings.Join(out, "|")
}

var diffRoom = frame.DiffGeom{Top: 1, H: 10, LeftW: 40, RightW: 40, RightX: 0, BarX: 0}

// Side by side each side keeps a blank row for the lines that only the other has; in one
// pane the deleted lines are between the others.
func TestDiffPanes(t *testing.T) {
	const old, cur = "a\nb\nc", "a\nc\nd"
	d := diffOf(old, cur, true)
	panes := d.Panes(diffRoom, d.InView(diffRoom))
	if len(panes) != 2 {
		t.Fatalf("split: %d panes", len(panes))
	}
	if panes[0].ID != shape.BasePaneID("") || !panes[0].Title.ReadOnly || panes[0].Diff.Side != gitdiff.SideOld {
		t.Errorf("the pane of the base = %+v", panes[0])
	}
	if got, want := paneRows(panes[0]), "0a|1b deleted|2c|-"; got != want {
		t.Errorf("base: %s, want %s", got, want)
	}
	if got, want := paneRows(panes[1]), "0a|-|1c|2d added"; got != want {
		t.Errorf("file: %s, want %s", got, want)
	}

	d = diffOf(old, cur, false)
	panes = d.Panes(diffRoom, d.InView(diffRoom))
	if len(panes) != 1 || panes[0].Diff.Side != gitdiff.SideUnified {
		t.Fatalf("unified: %+v", panes)
	}
	if got, want := paneRows(panes[0]), "0a|1b deleted|1c|2d added"; got != want {
		t.Errorf("unified: %s, want %s", got, want)
	}
}

// The side of the base has the focus and the active frame while the cursor is on it, and
// the marks of the review are on the side they are asked for.
func TestDiffShownFocus(t *testing.T) {
	d := diffOf("a\nb", "a\nc", true)
	d.Marked = func(row int, left bool) bool { return left && row == 1 }
	base := plainSource("a\nb")
	d.Base, d.OnBase = &base, true
	room := frame.PaneRoom{
		Width: 81, Cols: 80, Rows: 10, PreviewCols: 0, Diff: diffRoom,
		Hold: frame.RowRange{From: 0, To: 0}, HoldPreview: frame.RowRange{From: 0, To: 0},
	}
	shown := d.Shown(shape.Look{Focused: true, Cursor: style.StyleCursor, Relative: false}, room, false).(view.Split)
	left, right := shown.First.(view.Text), shown.Second.(view.Text)
	if shown.Active != 0 || !left.Edit.Focused || right.Edit.Focused {
		t.Errorf("active %d, focused: left %v right %v", shown.Active, left.Edit.Focused, right.Edit.Focused)
	}
	if !left.Lines[1].HasMark(style.MarkThread) || right.Lines[1].HasMark(style.MarkThread) {
		t.Errorf("the mark of the thread: left %+v right %+v", left.Lines[1], right.Lines[1])
	}
	if left.Bar != nil || right.Bar == nil {
		t.Errorf("scroll bars: left %v right %v", left.Bar, right.Bar)
	}
}
