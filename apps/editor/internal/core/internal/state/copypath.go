package state

import (
	"path/filepath"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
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

// TitleCopiedFade puts the copy icon of copy seq back when it is still the
// one shown.
type TitleCopiedFade struct{ seq int }

func (TitleCopiedFade) isEvent() {}

// CopyActivePath copies the path of the current file relative to the root, as
// ":copy-rel" does (the copy icon in the title row), and the icon shows for a
// moment that it was copied.
func (a *State) CopyActivePath() []Effect {
	p := a.activePath()
	a.copyPath(p, false)
	if p == "" {
		return nil
	}
	a.copied.seq++
	a.copied.path = p
	return []Effect{StartTimer{After: titleCopiedFor, Fire: TitleCopiedFade{seq: a.copied.seq}}}
}

func (tc *titleCopied) faded(m TitleCopiedFade) {
	if m.seq == tc.seq {
		tc.path = ""
	}
}

// justCopied reports whether the path of the file at p was just copied.
func (tc *titleCopied) justCopied(p string) bool {
	return p != "" && tc.path == p
}

// activePath is the file of the current tab, or "" when it has none.
func (a *State) activePath() string {
	if t := a.Cur(); t != nil {
		return t.Path()
	}
	return ""
}

// copyPath copies p to the clipboard (relative to the root unless abs) and
// shows what was copied.
func (a *State) copyPath(p string, abs bool) {
	if p == "" {
		a.status.Fail(msg.Err(dict.Dict.NoPathFile))
		return
	}
	if abs {
		if ap, err := filepath.Abs(p); err == nil {
			p = ap
		}
	} else {
		p = a.Rel(p)
	}
	a.CopyText(p)
	a.status.Info(msg.T1(dict.Dict.PathCopied, p))
}

// CopyText puts s in the register of the modal editing and on the user's clipboard (the
// Port's WriteClipboard).
func (a *State) CopyText(s string) {
	a.keepYank(nil, s, buffer.Pos{Row: 0, Col: 0})
	a.copyOnly(s)
}

// copyOnly is CopyText for a text that the history of yanks has already.
func (a *State) copyOnly(s string) {
	a.editKeys.Register = s
	a.out.ui.WriteClipboard(s)
}
