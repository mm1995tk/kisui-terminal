package gitdiff

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

// Parts is what PartsForTest gives.
type Parts struct {
	On      *bool
	Base    *string
	Right   *string
	Rev     *string
	Pr      **prdata.Info
	Split   *bool
	Left    *bool
	Files   *[]*diff.File
	Rows    *[]TreeRow
	Sel     *int
	Scroll  *int
	Loading *bool
	Err     *msg.Msg
	Stale   *map[string]bool
	Drift   *HeadDrift
	PrSeq   *int
}

// PartsForTest is the parts of g that only the operations of State change: a test of
// another package puts diff mode into a state with them.
func PartsForTest(g *State) Parts {
	return Parts{
		On:      &g.on,
		Base:    &g.base,
		Right:   &g.right,
		Rev:     &g.rev,
		Pr:      &g.pr,
		Split:   &g.split,
		Left:    &g.left,
		Files:   &g.files,
		Rows:    &g.rows,
		Sel:     &g.sel,
		Scroll:  &g.scroll,
		Loading: &g.loading,
		Err:     &g.err,
		Stale:   &g.stale,
		Drift:   &g.drift,
		PrSeq:   &g.prSeq,
	}
}

// ViewForTest is the view of the file at path whose base has the lines old, without git
// being asked for them. It is not built yet.
func ViewForTest(path string, old []string) View {
	f := diff.File{OldPath: "", NewPath: path, Status: "added", Hunks: nil, Added: 0, Deleted: 0} // git is not asked for the base of an added file
	dv := NewView(&f, "", "")
	dv.single, dv.old = false, old
	return dv
}
