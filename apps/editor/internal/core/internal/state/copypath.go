package state

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
)

// titleCopiedFor is how long the copy icon of the title row shows that the
// path was copied before it goes back.
const titleCopiedFor = 1500 * time.Millisecond

// titleCopied is the copy icon of a title row showing that the path of a file
// was just copied.
type titleCopied struct {
	path string // the file whose path was copied; "" = none
	seq  int    // bumped on every copy; the timer of an older one is dropped
}

// show shows that the path of the file at path was copied, until the TitleCopiedFade that it
// gives comes back.
func (tc *titleCopied) show(path string) event.TitleCopiedFade {
	tc.seq++
	tc.path = path
	return event.TitleCopiedFade{Seq: tc.seq}
}

func (tc *titleCopied) faded(m event.TitleCopiedFade) {
	if m.Seq == tc.seq {
		tc.path = ""
	}
}

// CurPath copies the path of the file of the current tab.
type CurPath struct {
	desk *desk.State
	copy ops.Copies
	icon *titleCopied
}

// CurPath is what copies the path of the current file.
func (a *State) CurPath() CurPath { return CurPath{desk: &a.desk, copy: a.Copies(), icon: &a.copied} }

// path is the file of the current tab, or "" when it has none.
func (x CurPath) path() string {
	if t := x.desk.Cur(); t != nil {
		return t.Path()
	}
	return ""
}

// CopyRel copies the path of the current file relative to the root, as
// ":copy-rel" does (the copy icon in the title row), and the icon shows for a
// moment that it was copied.
func (x CurPath) CopyRel() []event.Effect {
	p := x.path()
	x.copy.Path(p, false)
	if p == "" {
		return nil
	}
	return []event.Effect{event.StartTimer{After: titleCopiedFor, Fire: x.icon.show(p)}}
}

// CopyAbs copies the absolute path of the current file, as ":copy-abs" does.
func (x CurPath) CopyAbs() { x.copy.Path(x.path(), true) }
