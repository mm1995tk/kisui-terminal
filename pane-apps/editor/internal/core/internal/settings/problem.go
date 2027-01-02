package settings

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/support/config"
)

// Problem is one mistake in a configuration file: where it is and why it is
// wrong. The reason is a msg.Msg, so that it is in the language that the UI
// selects from the settings that did read, after Load.
type Problem struct {
	File   string // path of the file
	Line   int    // line in File; 0 when unknown
	Key    string // the setting, such as "editor.auto-save.after-delay.timeout"; empty for the file as a whole
	Reason msg.Msg
	// Warning marks a problem that does not stop shijimi-editor: a key this
	// version does not read. Load reports it in Config.Warnings, not in Error.
	Warning bool
}

var _ error = *new(Problem)

// Msg is "file:line: key: reason" (the line and the key are left out when
// unknown).
func (p Problem) Msg() msg.Msg {
	parts := []any{p.File}
	if p.Line > 0 {
		parts = append(parts, fmt.Sprintf(":%d", p.Line))
	}
	parts = append(parts, ": ")
	if p.Key != "" {
		parts = append(parts, p.Key, ": ")
	}
	return msg.Cat(append(parts, p.Reason)...)
}

// Error is the text of Msg.
func (p Problem) Error() string { return p.Msg().String() }

// Error is what Load returns when a configuration file has mistakes: all of
// them, one per line in Msg.
type Error struct {
	Problems []Problem
}

// Msg lists the problems, one per line.
func (e *Error) Msg() msg.Msg {
	var parts []any
	for i, p := range e.Problems {
		if i > 0 {
			parts = append(parts, "\n")
		}
		parts = append(parts, p.Msg())
	}
	return msg.Cat(parts...)
}

// Error is the text of Msg.
func (e *Error) Error() string { return e.Msg().String() }

// Summary is the first problem and how many more there are, on one line, for
// the status line.
func (e *Error) Summary() msg.Msg { return Summary(e.Problems) }

// Summary is the first of ps and how many more there are, on one line. ps must
// not be empty.
func Summary(ps []Problem) msg.Msg {
	m := ps[0].Msg()
	if n := len(ps) - 1; n > 0 {
		m = msg.Cat(m, msg.T1(dict.Dict.ConfigErrorMore, n))
	}
	return m
}

// mistake is a mistake that a check of the settings finds, with its own message.
type mistake struct{ reason msg.Msg }

func (m mistake) Error() string { return m.reason.String() }

// userOnly is the mistake of a project's file that has a key which is read only
// from the user's own directory.
func userOnly() error { return mistake{reason: msg.T(dict.Dict.ConfigErrorUserOnly)} }

// problemsOf are the mistakes and the unknown keys found in the file at path.
func problemsOf(path string, found []config.Problem) []Problem {
	out := make([]Problem, len(found))
	for i, p := range found {
		out[i] = Problem{
			File:    path,
			Line:    p.Line,
			Key:     p.Key(),
			Reason:  reason(p.Err),
			Warning: p.Err == (config.UnknownKey{}),
		}
	}
	return out
}

// unread is the problem of a file that could not be read.
func unread(path string, err error) Problem {
	line, why := 0, msg.T1(dict.Dict.ConfigErrorRead, err.Error())
	if e, ok := errors.AsType[config.SyntaxError](err); ok {
		line, why = e.Line, msg.T1(dict.Dict.ConfigErrorSyntax, e.Text)
	}
	return Problem{File: path, Line: line, Key: "", Reason: why, Warning: false}
}

// reason is what a mistake is called.
func reason(err error) msg.Msg {
	switch e := err.(type) {
	case mistake:
		return e.reason
	case config.UnknownKey:
		return msg.T(dict.Dict.ConfigWarningUnknown)
	case config.Missing:
		return msg.T1(dict.Dict.ConfigErrorRequired, e.Key)
	case config.NotOneOf:
		return msg.T1(dict.Dict.ConfigErrorOneOf, strings.Join(e.Values, ", "))
	case config.WrongType:
		got := msg.S(fmt.Sprintf("%T", e.Got))
		if k := config.KindOf(e.Got); k != config.KindOther {
			got = msg.T(kindName(k))
		}
		return msg.T2[fmt.Stringer, fmt.Stringer](dict.Dict.ConfigErrorType, msg.T(kindName(e.Want)), got)
	}
	return msg.S(err.Error())
}

// kindName is the name of a kind of value in a message.
func kindName(k config.Kind) dict.Sentence {
	switch k {
	case config.KindString:
		return dict.Dict.ConfigTypeString
	case config.KindBool:
		return dict.Dict.ConfigTypeBool
	case config.KindInt:
		return dict.Dict.ConfigTypeInt
	case config.KindFloat:
		return dict.Dict.ConfigTypeFloat
	case config.KindDateTime:
		return dict.Dict.ConfigTypeDateTime
	case config.KindNull:
		return dict.Dict.ConfigTypeNull
	case config.KindArray:
		return dict.Dict.ConfigTypeArray
	case config.KindStrings:
		return dict.Dict.ConfigTypeStrings
	case config.KindStringMap:
		return dict.Dict.ConfigTypeStringMap
	case config.KindTable:
		return dict.Dict.ConfigTypeTable
	case config.KindTables:
		return dict.Dict.ConfigTypeTables
	case config.KindStringOrTable:
		return dict.Dict.ConfigTypeStringOrTable
	case config.KindOther:
		// the decoder gives none; reason writes its Go type
	}
	return dict.Dict.ConfigTypeNull
}
