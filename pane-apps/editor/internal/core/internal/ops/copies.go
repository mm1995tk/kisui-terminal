package ops

import (
	"path/filepath"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// CopiedFor is how long a copy icon shows that what it copies was copied before it goes back.
const CopiedFor = 1500 * time.Millisecond

// Copies is how the editor copies any text: to the register of the modal editing, to the
// user's clipboard, and to the history of yanks.
type Copies struct {
	yanks  *yanks.History
	keys   *editkeys.State  // has the register
	system event.SystemPort // has the clipboard
	status *statusline.State
	root   string // the folder that a path is told from
}

// NewCopies is what copies texts told from the folder root.
func NewCopies(
	yanks *yanks.History, keys *editkeys.State, system event.SystemPort, status *statusline.State, root string,
) Copies {
	return Copies{yanks: yanks, keys: keys, system: system, status: status, root: root}
}

// Text puts s in the register of the modal editing and on the user's clipboard (the
// Port's WriteClipboard).
func (c Copies) Text(s string) {
	c.Keep(nil, s, buffer.Pos{Row: 0, Col: 0})
	c.Only(s)
}

// Only is Text for a text that the history of yanks has already.
func (c Copies) Only(s string) {
	c.keys.Keep(s)
	c.system.WriteClipboard(s)
}

// Keep adds text, which is from at on in t, to the history. t is nil for a
// text that is not from a file.
func (c Copies) Keep(t *desk.Tab, text string, at buffer.Pos) {
	path, line := "", 0
	if t.IsText() && t.Buf.Path != "" {
		path, line = t.Buf.Path, at.Row+1
	}
	c.yanks.Add(yanks.Yank{Text: text, Path: path, Line: line, At: time.Now()})
}

// Yanked is Only for text, which is from at on in t, with its row in the history.
func (c Copies) Yanked(t *desk.Tab, text string, at buffer.Pos) {
	c.Keep(t, text, at)
	c.Only(text)
}

// Selection is Space y: copy the selection of t (or the character under the
// cursor) to the system clipboard.
func (c Copies) Selection(t *desk.Tab) {
	if !t.IsText() {
		return
	}
	s, e := t.Buf.SelectionOrChar()
	c.Yanked(t, t.Buf.TextRange(s, e), s)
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
