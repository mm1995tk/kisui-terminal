package core

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// A message for the user, whose language is chosen when it is shown (package msg).
type (
	// Msg is a string of internal/dict with the values to fill in.
	Msg = msg.Msg
	// MsgError is an error whose text is a Msg.
	MsgError = msg.Error
)

// MsgS is s as it is, without translation.
func MsgS(s string) Msg { return msg.S(s) }

// MsgCat joins parts: strings are kept as they are, Msg and error values become
// text when the message is shown.
func MsgCat(parts ...any) Msg { return msg.Cat(parts...) }

// MsgT is the message of a string of internal/dict without arguments.
func MsgT(s dict.Sentence) Msg { return msg.T(s) }

// MsgT1 is the message of a string of internal/dict with one argument.
func MsgT1[A any](s func(dict.Dict, A) string, a A) Msg { return msg.T1(s, a) }

// MsgErr is an error that says a string of internal/dict without arguments.
func MsgErr(s dict.Sentence) error { return msg.Err(s) }

// MsgErr1 is an error that says a string of internal/dict with one argument.
func MsgErr1[A any](s func(dict.Dict, A) string, a A) error { return msg.Err1(s, a) }

// MsgErr2 is MsgErr1 with two arguments.
func MsgErr2[A, B any](s func(dict.Dict, A, B) string, a A, b B) error { return msg.Err2(s, a, b) }
