package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// TwoPanes moves the cursor between the two panes, and between the two sides of the diff,
// which diff mode has in place of the panes.
type TwoPanes struct {
	desk  *desk.State
	files stage.Files
	stage stage.Stage
	sides stage.DiffSides
	pal   *ops.Palette // asks for the file of a pane that has none
	root  string
	cols  int // the columns there are for the two
}

// TwoPanes is what moves the cursor between the panes and the sides of the diff.
func (a *State) TwoPanes() TwoPanes {
	return TwoPanes{
		desk: &a.desk, files: a.files(), stage: a.stage(), sides: a.DiffSides(), pal: a.pal, root: a.root,
		cols: a.regions.Sizes().EditorCols,
	}
}

// Split splits the editor area. The file stays in the left pane, and the
// right pane, which gets the focus, shows the last file (ga) or, with none,
// asks for a file.
func (x TwoPanes) Split() []event.Effect {
	outs, ok := x.desk.Split(x.cols)
	x.files.Did(outs)
	switch {
	case !ok:
		return nil
	case x.desk.CurTab() == nil:
		return x.pal.Show(x.root, "")
	}
	x.stage.Focus(regions.FocusEditor)
	return nil
}

// Focus moves the focus to the pane on side (0 = left, 1 = right). Diff mode has
// the two sides of the diff in place of the panes.
func (x TwoPanes) Focus(side int) {
	if x.onDiff() {
		x.sides.FocusDiffSide(side == 0)
		return
	}
	x.files.ToPane(side)
}

// FocusOther moves the focus to the other pane.
func (x TwoPanes) FocusOther() {
	if x.onDiff() {
		x.sides.FocusDiffSide(!x.desk.Diff().Left())
		return
	}
	x.Focus(x.desk.OtherSide())
}

// onDiff reports whether the two sides of the diff are in place of the panes.
func (x TwoPanes) onDiff() bool { return x.desk.Diff().On() && !x.stage.Single }
