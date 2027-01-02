package gitdiff_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// The room of the bubble does not make the change above it look longer in the
// change bar, and does not break a change it lies in.
func TestBubbleRoomInTheChangeBar(t *testing.T) {
	b := buffer.New()
	b.Insert("a\nB\nC\nd")
	for _, c := range []struct {
		name  string
		after int
		rows  int // the rows of the one change
	}{
		{name: "above the change", after: 0, rows: 2},
		{name: "in the change", after: 1, rows: 5},
		{name: "under the last line of the change", after: 2, rows: 2},
		{name: "under the last line of the file", after: 3, rows: 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			dv := comparing("a", "b", "c", "d")
			dv.Build(b, true, hang.Rows{Notes: nil, Bubble: hang.Bubble{After: c.after, Rows: 3}}, 0)
			n := 0
			for _, r := range dv.Rows() {
				if r.Hunk != gitdiff.HunkNone {
					n++
				}
			}
			if n != c.rows || len(dv.Hunks()) != 1 {
				t.Errorf("%d rows in %d changes, want %d in 1", n, len(dv.Hunks()), c.rows)
			}
		})
	}
}
