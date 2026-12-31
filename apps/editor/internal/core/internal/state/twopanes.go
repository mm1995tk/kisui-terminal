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
	Desk  *desk.State
	Files stage.Files
	Stage stage.Stage
	Sides DiffSides
	Pal   *Palette // asks for the file of a pane that has none
	Root  string
	Cols  int // the columns there are for the two
}

// TwoPanes is what moves the cursor between the panes and the sides of the diff.
func (a *State) TwoPanes() TwoPanes {
	return TwoPanes{
		Desk: &a.desk, Files: a.files(), Stage: a.stage(), Sides: a.DiffSides(), Pal: a.pal, Root: a.root,
		Cols: a.regions.Sizes().EditorCols,
	}
}

// Split splits the editor area. The file stays in the left pane, and the
// right pane, which gets the focus, shows the last file (ga) or, with none,
// asks for a file.
func (x TwoPanes) Split() []Effect {
	outs, ok := x.Desk.Split(x.Cols)
	x.Files.Did(outs)
	switch {
	case !ok:
		return nil
	case x.Desk.CurTab() == nil:
		return x.Pal.Show(x.Root, "")
	}
	x.Stage.Focus(regions.FocusEditor)
	return nil
}

// Focus moves the focus to the pane on side (0 = left, 1 = right). Diff mode has
// the two sides of the diff in place of the panes.
func (x TwoPanes) Focus(side int) {
	if x.onDiff() {
		x.Sides.FocusDiffSide(side == 0)
		return
	}
	x.Files.ToPane(side)
}

// FocusOther moves the focus to the other pane.
func (x TwoPanes) FocusOther() {
	if x.onDiff() {
		x.Sides.FocusDiffSide(!x.Desk.Diff().Left())
		return
	}
	x.Focus(x.Desk.OtherSide())
}

// onDiff reports whether the two sides of the diff are in place of the panes.
func (x TwoPanes) onDiff() bool { return x.Desk.Diff().On() && !x.Stage.Single }

// ---- the diff of a tab ----

// DiffSides is the diff of a text, and the side of it that the cursor is on.
type DiffSides struct {
	Desk   *desk.State
	Texts  scene.Texts // what hangs under the lines
	Stage  stage.Stage
	Keys   *editkeys.State // the modal editing, and the popups of what is typed, end with the side
	Popups *lspui.State
	Status *statusline.State
}

// DiffSides is the diff of a text with the cursor on one of its sides.
func (a *State) DiffSides() DiffSides {
	return DiffSides{Desk: &a.desk, Texts: a.texts(), Stage: a.stage(), Keys: &a.editKeys, Popups: a.lang.Popups(), Status: &a.status}
}

// DiffFor is the up-to-date diff view of t, or nil outside diff mode
// (desk.State.DiffFor).
func (x DiffSides) DiffFor(t *desk.Tab) *desk.DiffView {
	if x.Desk.DiffFileOf(t) == nil {
		return nil // what hangs under its lines need not be made out
	}
	return x.Desk.DiffFor(t, x.Texts.Hang(t))
}

// SetDiffSide moves the cursor to the left side (left) or the right side of
// the diff of the current file, and reports whether it can: there is a left
// side only in the side by side diff of a file that is in the base.
func (x DiffSides) SetDiffSide(left bool) bool {
	t := x.Desk.CurText()
	f := x.Desk.DiffFileOf(t)
	if f == nil {
		return false
	}
	turned, why := x.Desk.Diff().Cross(f, left)
	if !why.IsZero() {
		x.Status.Info(why)
		return false
	}
	if turned {
		stage.LeftText(x.Keys, x.Popups)
		x.Desk.Follow()
	}
	x.DiffFor(t)
	return true
}

// FocusDiffSide is SetDiffSide for the keys: it puts the focus on the editor
// too.
func (x DiffSides) FocusDiffSide(left bool) {
	if x.SetDiffSide(left) {
		x.Stage.Focus(regions.FocusEditor)
	}
}
