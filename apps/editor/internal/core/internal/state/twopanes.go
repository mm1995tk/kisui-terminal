package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// TwoPanes moves the cursor between the two panes, and between the two sides of the diff,
// which diff mode has in place of the panes.
type TwoPanes struct {
	Files stage.Files
	Texts scene.Texts
	Pal   *Palette // asks for the file of a pane that has none
}

// TwoPanes is what moves the cursor between the panes and the sides of the diff.
func (a *State) TwoPanes() TwoPanes {
	return TwoPanes{Files: a.files(), Texts: a.texts(), Pal: a.pal}
}

// Split splits the editor area. The file stays in the left pane, and the
// right pane, which gets the focus, shows the last file (ga) or, with none,
// asks for a file.
func (x TwoPanes) Split() []Effect {
	outs, ok := x.Files.Desk.Split(x.Texts.Sizes.EditorCols)
	x.Files.Did(outs)
	switch {
	case !ok:
		return nil
	case x.Files.Desk.CurTab() == nil:
		return x.Pal.Show(x.Files.Root, "")
	}
	x.Files.Stage.Focus(regions.FocusEditor)
	return nil
}

// Focus moves the focus to the pane on side (0 = left, 1 = right). Diff mode has
// the two sides of the diff in place of the panes.
func (x TwoPanes) Focus(side int) {
	if x.onDiff() {
		x.FocusDiffSide(side == 0)
		return
	}
	x.Files.ToPane(side)
}

// FocusOther moves the focus to the other pane.
func (x TwoPanes) FocusOther() {
	if x.onDiff() {
		x.FocusDiffSide(!x.Files.Desk.Diff().Left())
		return
	}
	x.Focus(x.Files.Desk.OtherSide())
}

// onDiff reports whether the two sides of the diff are in place of the panes.
func (x TwoPanes) onDiff() bool { return x.Files.Desk.Diff().On() && !x.Files.Stage.Single }

// ---- the diff of a tab ----

// DiffFor is the up-to-date diff view of t, or nil outside diff mode
// (desk.State.DiffFor).
func (x TwoPanes) DiffFor(t *desk.Tab) *desk.DiffView {
	if x.Files.Desk.DiffFileOf(t) == nil {
		return nil // what hangs under its lines need not be made out
	}
	return x.Files.Desk.DiffFor(t, x.Texts.Hang(t))
}

// SetDiffSide moves the cursor to the left side (left) or the right side of
// the diff of the current file, and reports whether it can: there is a left
// side only in the side by side diff of a file that is in the base.
func (x TwoPanes) SetDiffSide(left bool) bool {
	t := x.Files.Desk.CurText()
	f := x.Files.Desk.DiffFileOf(t)
	if f == nil {
		return false
	}
	turned, why := x.Files.Desk.Diff().Cross(f, left)
	if !why.IsZero() {
		x.Files.Status.Info(why)
		return false
	}
	if turned {
		x.Files.LeftText()
		x.Files.Desk.Follow()
	}
	x.DiffFor(t)
	return true
}

// FocusDiffSide is SetDiffSide for the keys: it puts the focus on the editor
// too.
func (x TwoPanes) FocusDiffSide(left bool) {
	if x.SetDiffSide(left) {
		x.Files.Stage.Focus(regions.FocusEditor)
	}
}
