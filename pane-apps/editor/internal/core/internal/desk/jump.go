package desk

import (
	"os"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/jumplist"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// cursorLoc returns where the cursor of t is, or nil when t has no file position
// (no tab, an image, an unsaved scratch buffer).
func cursorLoc(t *Tab) *jumplist.Loc {
	if !t.IsText() || t.Buf.Path == "" {
		return nil
	}
	l := jumplist.Loc{Path: t.Buf.Path, Row: t.Buf.Cur.Row, Col: t.Buf.Cur.Col}
	return &l
}

// MarkJump records the position in t before a far jump.
func (s *State) MarkJump(t *Tab) {
	if l := cursorLoc(t); l != nil {
		s.jumps.Push(*l)
	}
}

// MarkJumpFrom is MarkJump when the cursor of t has already gone away from
// from.
func (s *State) MarkJumpFrom(t *Tab, from buffer.Pos) {
	if l := cursorLoc(t); l != nil {
		s.jumps.Push(jumplist.Loc{Path: l.Path, Row: from.Row, Col: from.Col})
	}
}

// Jump goes back (dir -1) or forward (dir +1) in the positions jumped from, reopening
// closed files and skipping those whose file is gone. The cursor is in t, and stays on
// that side of a diff. ok is whether it went anywhere.
func (s *State) Jump(t *Tab, dir int, hang func(*Tab) Hang) (outs []Outcome, ok bool) {
	next := s.jumps.Move(dir, cursorLoc(t))
	for len(next) > 0 {
		o := next[0]
		next = next[1:]
		switch o := o.(type) {
		case jumplist.Show:
			opened, shown := []Outcome(nil), false
			if s.jumpable(o.To) {
				opened, shown = s.OpenHere(o.To.Path)
				outs = append(outs, opened...)
			}
			if !shown {
				next = append(s.jumps.Gone(o), next...)
				continue
			}
			to := s.SameSide(t, hang)
			if !to.IsText() {
				continue
			}
			b := to.Buf
			b.Anchor = nil
			row := min(max(o.To.Row, 0), len(b.Lines)-1)
			b.SetCursor(row, b.VisualCol(buffer.Pos{Row: row, Col: o.To.Col}), false)
			s.jumps.Shown(o)
			s.follow, ok = true, true
		case jumplist.Notice:
			outs = append(outs, info(o.Msg)...)
		}
	}
	return outs, ok
}

// jumpable reports whether the file of l can still be shown.
func (s *State) jumpable(l jumplist.Loc) bool {
	if t := s.Tab(l.Path); t.IsText() {
		return true
	}
	st, err := os.Stat(l.Path)
	return err == nil && !st.IsDir()
}
