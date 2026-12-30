package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// StatusOf is the status line as it is now.
func (a *State) StatusOf() shape.Status {
	var mode, pending string
	var st style.Style
	if a.regions.Focus() == regions.FocusEditor && a.desk.CurText() != nil {
		mode, st, pending = shape.ModeStatus(&a.editKeys)
	}
	errs, warns := 0, 0
	if t := a.desk.CurText(); t != nil {
		errs, warns = shape.CountProblems(a.lang.Diagnostics(t.Buf.Path))
	}
	cursor, position, indent, lang := buffer.Pos{Row: 0, Col: 0}, msg.S(""), msg.S(""), msg.S("")
	if t := a.desk.Side(); t != nil && t.Kind() == desk.TabText {
		cursor, lang = t.Buf.Cur, msg.S(t.Syntax().Language())
		position, indent = shape.CursorStatus(t.Buf)
		if on := a.lang.Running(t); on != "" {
			lang = lang.Add(" [", on, "]")
		}
	}
	m, bad, keys := a.statusMsg()
	return shape.Status{
		Mode: mode, Style: st, Pending: pending, Tour: a.link.Agent().Tour().Status(), Pane: shape.FocusName(a.regions.Focus()),
		Restricted: a.trust.StatusMark(), Branch: a.pulls.Branch(), Errors: errs, Warnings: warns, Msg: m, MsgErr: bad, Keys: keys,
		Cursor: cursor, Position: position, Indent: indent, Language: lang, Unsent: a.pulls.Unsent(&a.desk), Version: a.build().Version,
	}
}

// StatusShown is the status line in words, for a UI with parts of its own for it.
func (a *State) StatusShown() shape.StatusShown { return a.StatusOf().Shown() }

// statusMsg is the message of the status line, whether it is an error, and whether it
// is a list of keys.
func (a *State) statusMsg() (m msg.Msg, bad, keys bool) {
	switch {
	case a.ask.Current() != nil:
		// the question takes the place of the message (shape.StatusBar)
	case !a.status.Msg().IsZero():
		return a.status.Msg(), a.status.Bad(), false
	case !a.pulls.Behind(&a.desk).IsZero():
		return a.pulls.Behind(&a.desk), false, false
	case !a.desk.Diff().On():
		h := a.markHint() // the keys of the marks; diff mode has them in its row of keys (diffHelp)
		return h, false, !h.IsZero()
	}
	return msg.S(""), false, false
}
