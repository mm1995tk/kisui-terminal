package core

import (
	"os"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// maxJumps caps the jump list.
const maxJumps = 100

// jumpList is where Ctrl+O and Ctrl+I go: the positions jumped from, and where
// in them the user is (len(list) = at the newest).
type jumpList struct {
	list []jumpLoc
	idx  int
}

// jumpLoc is a file and cursor position in the jump list.
type jumpLoc struct {
	path     string
	row, col int
}

// curLoc returns where the cursor is now; ok is false when the active tab has
// no file position (no tab, an image, an unsaved scratch buffer).
func (a *Core) curLoc() (jumpLoc, bool) {
	t := a.CurText()
	if t == nil || t.Buf.Path == "" {
		return jumpLoc{path: "", row: 0, col: 0}, false
	}
	return jumpLoc{path: t.Buf.Path, row: t.Buf.Cur.Row, col: t.Buf.Cur.Col}, true
}

// pushJump records the current position before a far jump. Going somewhere
// new drops the "forward" part of the list; a position equal to the last one
// is not added twice.
func (a *Core) pushJump() {
	l, ok := a.curLoc()
	if !ok {
		return
	}
	a.jumps.list = a.jumps.list[:min(a.jumps.idx, len(a.jumps.list))]
	if n := len(a.jumps.list); n == 0 || a.jumps.list[n-1] != l {
		a.jumps.list = append(a.jumps.list, l)
	}
	if len(a.jumps.list) > maxJumps {
		a.jumps.list = a.jumps.list[len(a.jumps.list)-maxJumps:]
	}
	a.jumps.idx = len(a.jumps.list)
}

// jumpable reports whether the file of l can still be shown.
func (a *Core) jumpable(l jumpLoc) bool {
	for _, t := range a.Tabs {
		if t.Kind() == TabText && t.Buf.Path == l.path {
			return true
		}
	}
	st, err := os.Stat(l.path)
	return err == nil && !st.IsDir()
}

// jumpMove goes back (dir -1) or forward (dir +1) in the jump list, reopening
// closed files and skipping entries whose file is gone.
func (a *Core) jumpMove(dir int) []Effect {
	i := a.jumps.idx
	if dir < 0 && i >= len(a.jumps.list) {
		// Leaving the newest position: remember it so that "forward" returns.
		if _, ok := a.curLoc(); ok {
			a.pushJump()
			i = len(a.jumps.list) - 1
		} else {
			i = len(a.jumps.list)
		}
	}
	for {
		i += dir
		if i < 0 || i >= len(a.jumps.list) {
			if dir < 0 {
				a.Status.InfoText(msg.T("jump.noback"))
			} else {
				a.Status.InfoText(msg.T("jump.noforward"))
			}
			return nil
		}
		l := a.jumps.list[i]
		if !a.jumpable(l) || !a.openFileHere(l.path) {
			a.jumps.list = append(a.jumps.list[:i], a.jumps.list[i+1:]...)
			if dir > 0 {
				i--
			}
			continue
		}
		t := a.CurText()
		if t == nil {
			return nil
		}
		b := t.Buf
		b.Anchor = nil
		row := min(max(l.row, 0), len(b.Lines)-1)
		b.SetCursor(row, buffer.VisualCol(b.Lines[row], l.col), false)
		a.jumps.idx = i
		a.Follow = true
		return a.SetFocus(FocusEditor)
	}
}
