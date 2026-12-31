package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// TwoPanes moves the cursor between the two panes, and between the two sides of the diff,
// which diff mode has in place of the panes.
type TwoPanes struct {
	desk  *desk.State
	files stage.Files
	stage stage.Stage
	sides DiffSides
	pal   *Palette // asks for the file of a pane that has none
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
func (x TwoPanes) Split() []Effect {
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

// ---- the diff of a tab ----

// DiffSides is the diff of a text, and the side of it that the cursor is on.
type DiffSides struct {
	desk   *desk.State
	texts  scene.Texts // what hangs under the lines
	stage  stage.Stage
	keys   *editkeys.State // the modal editing, and the popups of what is typed, end with the side
	popups *lspui.State
	status *statusline.State
}

// DiffSides is the diff of a text with the cursor on one of its sides.
func (a *State) DiffSides() DiffSides {
	return DiffSides{desk: &a.desk, texts: a.texts(), stage: a.stage(), keys: &a.editKeys, popups: a.lang.Popups(), status: &a.status}
}

// DiffFor is the up-to-date diff view of t, or nil outside diff mode
// (desk.State.DiffFor).
func (x DiffSides) DiffFor(t *desk.Tab) *desk.DiffView {
	if x.desk.DiffFileOf(t) == nil {
		return nil // what hangs under its lines need not be made out
	}
	return x.desk.DiffFor(t, x.texts.Hang(t))
}

// SetDiffSide moves the cursor to the left side (left) or the right side of
// the diff of the current file, and reports whether it can: there is a left
// side only in the side by side diff of a file that is in the base.
func (x DiffSides) SetDiffSide(left bool) bool {
	t := x.desk.CurText()
	f := x.desk.DiffFileOf(t)
	if f == nil {
		return false
	}
	turned, why := x.desk.Diff().Cross(f, left)
	if !why.IsZero() {
		x.status.Info(why)
		return false
	}
	if turned {
		stage.LeftText(x.keys, x.popups)
		x.desk.Follow()
	}
	x.DiffFor(t)
	return true
}

// FocusDiffSide is SetDiffSide for the keys: it puts the focus on the editor
// too.
func (x DiffSides) FocusDiffSide(left bool) {
	if x.SetDiffSide(left) {
		x.stage.Focus(regions.FocusEditor)
	}
}
