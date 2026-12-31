package state

import (
	"path/filepath"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Copies is how the editor copies any text: to the register of the modal editing, to the
// user's clipboard, and to the history of yanks.
type Copies struct {
	yanks  *yanks.History
	keys   *editkeys.State  // has the register
	system event.SystemPort // has the clipboard
	status *statusline.State
	root   string // the folder that a path is told from
}

// Copies is what copies a text.
func (a *State) Copies() Copies {
	return Copies{yanks: &a.yanks, keys: &a.editKeys, system: a.out.ui, status: &a.status, root: a.root}
}

// Text puts s in the register of the modal editing and on the user's clipboard (the
// Port's WriteClipboard).
func (c Copies) Text(s string) {
	c.keep(nil, s, buffer.Pos{Row: 0, Col: 0})
	c.only(s)
}

// only is Text for a text that the history of yanks has already.
func (c Copies) only(s string) {
	c.keys.Keep(s)
	c.system.WriteClipboard(s)
}

// keep adds text, which is from at on in t, to the history. t is nil for a
// text that is not from a file.
func (c Copies) keep(t *desk.Tab, text string, at buffer.Pos) {
	path, line := "", 0
	if t.IsText() && t.Buf.Path != "" {
		path, line = t.Buf.Path, at.Row+1
	}
	c.yanks.Add(yanks.Yank{Text: text, Path: path, Line: line, At: time.Now()})
}

// yanked is only for text, which is from at on in t, with its row in the history.
func (c Copies) yanked(t *desk.Tab, text string, at buffer.Pos) {
	c.keep(t, text, at)
	c.only(text)
}

// selection is Space y: copy the selection of t (or the character under the
// cursor) to the system clipboard.
func (c Copies) selection(t *desk.Tab) {
	if !t.IsText() {
		return
	}
	s, e := t.Buf.SelectionOrChar()
	c.yanked(t, t.Buf.TextRange(s, e), s)
	c.status.Info(msg.T(dict.Dict.EditingCopied))
}

// Path copies p to the clipboard (relative to the root unless abs) and
// shows what was copied.
func (c Copies) Path(p string, abs bool) {
	if p == "" {
		c.status.Fail(msg.Err(dict.Dict.NoPathFile))
		return
	}
	if abs {
		if ap, err := filepath.Abs(p); err == nil {
			p = ap
		}
	} else {
		p = paths.RelTo(c.root, p)
	}
	c.Text(p)
	c.status.Info(msg.T1(dict.Dict.PathCopied, p))
}
