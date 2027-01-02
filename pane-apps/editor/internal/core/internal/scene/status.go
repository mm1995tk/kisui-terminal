package scene

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// StatusLine is the status line: the mode, what is so of the folder and of the current
// text, and the message.
type StatusLine struct {
	Texts Texts
	Keys  *editkeys.State
	Lang  *language.State
	Trust *trust.State
	Pulls *pullreq.State
	Line  *statusline.State // the message

	Focus   regions.Focus
	Asking  bool    // a question is in the place of the message
	Mark    msg.Msg // the keys of the marks while the cursor is on one, empty otherwise
	Version string
}

// Status is the status line as it is now.
func (x StatusLine) Status() shape.Status {
	d := x.Texts.desk
	var mode, pending string
	var st style.Style
	if x.Focus == regions.FocusEditor && d.CurText() != nil {
		mode, st, pending = shape.ModeStatus(x.Keys)
	}
	errs, warns := 0, 0
	if t := d.CurText(); t != nil {
		errs, warns = shape.CountProblems(x.Lang.Diagnostics(t.Buf.Path))
	}
	cursor, position, indent, lang := buffer.Pos{Row: 0, Col: 0}, msg.S(""), msg.S(""), msg.S("")
	if t := d.Side(); t != nil && t.Kind() == desk.TabText {
		cursor, lang = t.Buf.Cur, msg.S(t.Syntax().Language())
		position, indent = shape.CursorStatus(t.Buf)
		if on := x.Lang.Running(t); on != "" {
			lang = lang.Add(" [", on, "]")
		}
	}
	m, bad, keys := x.message()
	return shape.Status{
		Mode: mode, Style: st, Pending: pending, Tour: x.Texts.link.Agent().Tour().Status(), Pane: shape.FocusName(x.Focus),
		Restricted: x.Trust.StatusMark(), Branch: x.Pulls.Branch(), Errors: errs, Warnings: warns, Msg: m, MsgErr: bad, Keys: keys,
		Cursor: cursor, Position: position, Indent: indent, Language: lang, Unsent: x.Pulls.Unsent(d), Version: x.Version,
	}
}

// message is the message of the status line, whether it is an error, and whether it
// is a list of keys.
func (x StatusLine) message() (m msg.Msg, bad, keys bool) {
	d := x.Texts.desk
	switch {
	case x.Asking:
		// the question takes the place of the message (shape.StatusBar)
	case !x.Line.Msg().IsZero():
		return x.Line.Msg(), x.Line.Bad(), false
	case !x.Pulls.Behind(d).IsZero():
		return x.Pulls.Behind(d), false, false
	case !d.Diff().On():
		return x.Mark, false, !x.Mark.IsZero() // diff mode has them in its row of keys (shape.DiffKeys)
	}
	return msg.S(""), false, false
}
