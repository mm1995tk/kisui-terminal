// Package statusline is the message of the status line: what the editor last said,
// and whether it is an error.
package statusline

import (
	"fmt"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// State is the message shown. A message and whether it is an error change together,
// so that an old error does not color the next message.
type State struct {
	msg msg.Msg
	bad bool
	of  *buffer.Doc // the text it is about, nil for none
}

// Msg is the message shown, empty for none.
func (s *State) Msg() msg.Msg { return s.msg }

// Bad reports whether the message is an error.
func (s *State) Bad() bool { return s.bad }

// Say shows m, as an error when bad.
func (s *State) Say(m msg.Msg, bad bool) { s.msg, s.bad, s.of = m, bad, nil }

// About shows m, which is about text: it goes when the cursor is in another
// (Settle).
func (s *State) About(text *buffer.Doc, m msg.Msg) { s.msg, s.bad, s.of = m, false, text }

// Settle takes the message away when it is about another text than in, the one the
// cursor is in (nil: in none).
func (s *State) Settle(in *buffer.Doc) {
	if s.of != nil && s.of != in {
		s.Clear()
	}
}

// Info shows m.
func (s *State) Info(m msg.Msg) { s.Say(m, false) }

// Fail shows err as an error.
func (s *State) Fail(err error) { s.Say(msg.Of(err), true) }

// Clear takes the message away.
func (s *State) Clear() { s.Say(msg.S(""), false) }

// WarnConfig tells which keys of the configuration files were ignored because this
// version does not read them (they may be for a newer version), ws
// (settings.Config.Warnings). The editor runs as usual.
func (s *State) WarnConfig(ws []settings.Problem) {
	if len(ws) > 0 {
		s.Say(msg.T1[fmt.Stringer](dict.Dict.ConfigWarningIgnored, settings.Summary(ws)), true)
	}
}
