package core

import (
	"os"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/jumplist"
)

// The jump list (core/internal/feature/jumplist) in the editor: the positions
// it is told, and what the editor does about moving in it.

// curLoc returns where the cursor is now, or nil when the active tab has
// no file position (no tab, an image, an unsaved scratch buffer).
func (a *Core) curLoc() *jumplist.Loc {
	t := a.CurText()
	if t == nil || t.Buf.Path == "" {
		return nil
	}
	l := jumplist.Loc{Path: t.Buf.Path, Row: t.Buf.Cur.Row, Col: t.Buf.Cur.Col}
	return &l
}

// pushJump records the current position before a far jump.
func (a *Core) pushJump() {
	if l := a.curLoc(); l != nil {
		a.jumps.Push(*l)
	}
}

// pushJumpFrom is pushJump when the cursor of the current file has already gone
// away from from.
func (a *Core) pushJumpFrom(from buffer.Pos) {
	if l := a.curLoc(); l != nil {
		a.jumps.Push(jumplist.Loc{Path: l.Path, Row: from.Row, Col: from.Col})
	}
}

// jumpMove goes back (dir -1) or forward (dir +1) in the jump list, reopening
// closed files and skipping entries whose file is gone.
func (a *Core) jumpMove(dir int) []Effect { return a.jumped(a.jumps.Move(dir, a.curLoc())) }

// jumped does what the outcomes of the jump list ask of the editor.
func (a *Core) jumped(outcomes []jumplist.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case jumplist.Show:
			if !a.jumpable(o.To) || !a.openFileHere(o.To.Path) {
				effs = append(effs, a.jumped(a.jumps.Gone(o))...)
				continue
			}
			t := a.CurText()
			if t == nil {
				continue
			}
			b := t.Buf
			b.Anchor = nil
			row := min(max(o.To.Row, 0), len(b.Lines)-1)
			b.SetCursor(row, buffer.VisualCol(b.Lines[row], o.To.Col), false)
			a.jumps.Shown(o)
			a.Follow = true
			effs = append(effs, a.SetFocus(FocusEditor)...)
		case jumplist.Notice:
			a.Status.InfoText(o.Msg)
		}
	}
	return effs
}

// jumpable reports whether the file of l can still be shown.
func (a *Core) jumpable(l jumplist.Loc) bool {
	for _, t := range a.Tabs.All() {
		if t.Kind() == TabText && t.Buf.Path == l.Path {
			return true
		}
	}
	st, err := os.Stat(l.Path)
	return err == nil && !st.IsDir()
}
