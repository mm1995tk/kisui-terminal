package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"

// A message for the user as data, which the UI translates (package msg).
type (
	// Msg is a key of internal/dict with the values to fill in.
	Msg = msg.Msg
	// MsgError is an error whose text is a Msg.
	MsgError = msg.Error
)

// MsgT is the message for key with args. An arg may itself be a Msg or an error.
func MsgT(key string, args ...any) Msg { return msg.T(key, args...) }

// MsgS is s as it is, without translation.
func MsgS(s string) Msg { return msg.S(s) }

// MsgCat joins parts: strings are kept as they are, Msg and error values are
// translated when the message is shown.
func MsgCat(parts ...any) Msg { return msg.Cat(parts...) }

// MsgErr is an error for key and args.
func MsgErr(key string, args ...any) error { return msg.Err(key, args...) }
