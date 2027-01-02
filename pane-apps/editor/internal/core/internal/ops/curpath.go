package ops

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
)

// TitleCopied is the copy icon of a title row showing that the path of a file
// was just copied.
type TitleCopied struct {
	path string // the file whose path was copied; "" = none
	seq  int    // bumped on every copy; the timer of an older one is dropped
}

// show shows that the path of the file at path was copied, until the TitleCopiedFade that it
// gives comes back.
func (c *TitleCopied) show(path string) event.TitleCopiedFade {
	c.seq++
	c.path = path
	return event.TitleCopiedFade{Seq: c.seq}
}

// Faded ends it, unless it was copied again since.
func (c *TitleCopied) Faded(m event.TitleCopiedFade) {
	if m.Seq == c.seq {
		c.path = ""
	}
}

// Path is the file whose path was just copied, "" for none.
func (c *TitleCopied) Path() string { return c.path }

// CurPath copies the path of the file of the current tab.
type CurPath struct {
	desk *desk.State
	copy Copies
	icon *TitleCopied
}

// NewCurPath is what copies the path of the current file of d, and shows it at icon.
func NewCurPath(d *desk.State, c Copies, icon *TitleCopied) CurPath {
	return CurPath{desk: d, copy: c, icon: icon}
}

// Path is the file of the current tab, or "" when it has none.
func (x CurPath) Path() string {
	if t := x.desk.Cur(); t != nil {
		return t.Path()
	}
	return ""
}

// CopyRel copies the path of the current file relative to the root, as
// ":copy-rel" does (the copy icon in the title row), and the icon shows for a
// moment that it was copied.
func (x CurPath) CopyRel() []event.Effect {
	p := x.Path()
	x.copy.Path(p, false)
	if p == "" {
		return nil
	}
	return []event.Effect{event.StartTimer{After: CopiedFor, Fire: x.icon.show(p)}}
}

// CopyAbs copies the absolute path of the current file, as ":copy-abs" does.
func (x CurPath) CopyAbs() { x.copy.Path(x.Path(), true) }
