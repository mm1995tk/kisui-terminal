package stage

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
)

// DiffSides is the diff of a text, and the side of it that the cursor is on.
type DiffSides struct {
	files Files
	hang  func(t *desk.Tab) desk.Hang
}

// NewDiffSides is the diff of the texts that f shows. hang is what hangs under the lines of
// a tab.
func NewDiffSides(f Files, hang func(t *desk.Tab) desk.Hang) DiffSides {
	return DiffSides{files: f, hang: hang}
}

// DiffFor is the up-to-date diff view of t, or nil outside diff mode
// (desk.State.DiffFor).
func (x DiffSides) DiffFor(t *desk.Tab) *desk.DiffView {
	if x.files.desk.DiffFileOf(t) == nil {
		return nil // what hangs under its lines need not be made out
	}
	return x.files.desk.DiffFor(t, x.hang(t))
}

// SetDiffSide moves the cursor to the left side (left) or the right side of
// the diff of the current file, and reports whether it can: there is a left
// side only in the side by side diff of a file that is in the base.
func (x DiffSides) SetDiffSide(left bool) bool {
	t := x.files.desk.CurText()
	f := x.files.desk.DiffFileOf(t)
	if f == nil {
		return false
	}
	turned, why := x.files.desk.Diff().Cross(f, left)
	if !why.IsZero() {
		x.files.status.Info(why)
		return false
	}
	if turned {
		x.files.leftText()
		x.files.desk.Follow()
	}
	x.DiffFor(t)
	return true
}

// FocusDiffSide is SetDiffSide for the keys: it puts the focus on the editor
// too.
func (x DiffSides) FocusDiffSide(left bool) {
	if x.SetDiffSide(left) {
		x.files.stage.Focus(regions.FocusEditor)
	}
}
