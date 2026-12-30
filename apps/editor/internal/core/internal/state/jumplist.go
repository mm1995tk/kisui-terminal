package state

import (
	"os"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/jumplist"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// The jump list (internal/core/internal/feature/jumplist) in the editor: the positions
// it is told, and what the editor does about moving in it.

// cursorLoc returns where the cursor of t is, or nil when t has no file position
// (no tab, an image, an unsaved scratch buffer).
func cursorLoc(t *Tab) *jumplist.Loc {
	if !t.IsText() || t.Buf.Path == "" {
		return nil
	}
	l := jumplist.Loc{Path: t.Buf.Path, Row: t.Buf.Cur.Row, Col: t.Buf.Cur.Col}
	return &l
}

// pushJump records the position in the current file before a far jump.
func (a *State) pushJump() { a.pushJumpIn(a.Cur()) }

// pushJumpIn records the position in t before a far jump.
func (a *State) pushJumpIn(t *Tab) {
	if l := cursorLoc(t); l != nil {
		a.jumps.Push(*l)
	}
}

// pushJumpFrom is pushJumpIn when the cursor of t has already gone away from
// from.
func (a *State) pushJumpFrom(t *Tab, from buffer.Pos) {
	if l := cursorLoc(t); l != nil {
		a.jumps.Push(jumplist.Loc{Path: l.Path, Row: from.Row, Col: from.Col})
	}
}

// jumpMove goes back (dir -1) or forward (dir +1) in the jump list, reopening
// closed files and skipping entries whose file is gone. The cursor is in t.
func (a *State) jumpMove(t *Tab, dir int) []Effect {
	return a.jumped(t, a.jumps.Move(dir, cursorLoc(t)))
}

// jumped does what the outcomes of the jump list ask of the editor, on the side
// of the diff that t is on.
func (a *State) jumped(t *Tab, outcomes []jumplist.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case jumplist.Show:
			if !a.jumpable(o.To) || !a.openFileHere(o.To.Path) {
				effs = append(effs, a.jumped(t, a.jumps.Gone(o))...)
				continue
			}
			shown := a.sameSide(t)
			if !shown.IsText() {
				continue
			}
			b := shown.Buf
			b.Anchor = nil
			row := min(max(o.To.Row, 0), len(b.Lines)-1)
			b.SetCursor(row, buffer.VisualCol(b.Lines[row], o.To.Col), false)
			a.jumps.Shown(o)
			a.follow = true
			effs = append(effs, a.SetFocus(regions.FocusEditor)...)
		case jumplist.Notice:
			a.status.Info(o.Msg)
		}
	}
	return effs
}

// jumpable reports whether the file of l can still be shown.
func (a *State) jumpable(l jumplist.Loc) bool {
	for _, t := range a.tabs.All() {
		if t.Kind() == TabText && t.Buf.Path == l.Path {
			return true
		}
	}
	st, err := os.Stat(l.Path)
	return err == nil && !st.IsDir()
}
