// Package msg carries a user-visible message whose language is chosen when it is
// shown: a string of internal/dict with the values to fill into it. The settings
// that name the language are themselves read while messages are made, and the
// language can change while the editor runs, so a message is not text yet.
//
//	msg.T(dict.Dict.NoHover)
//	msg.T1(dict.Dict.Saved, path)
//	msg.Err2(dict.Dict.LSPInitFail, name, err)
//
// The compiler checks the values against the arguments of the string. A value
// may itself be a Msg (an argument of the type fmt.Stringer) or an error.
package msg

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Msg is a message: strings of internal/dict and text that is not translated (a
// file name, a message from another program), one after the other. The zero
// value says nothing.
type Msg struct {
	// parts are strings, dict.Sentence values, and what fmt.Sprint writes: Msg,
	// error. A string is never next to another one after Add.
	parts []any
}

// T is the message of a string of internal/dict without arguments.
func T(s dict.Sentence) Msg { return Msg{parts: []any{s}} }

// T1 is the message of a string of internal/dict with one argument.
func T1[A any](s func(dict.Dict, A) string, a A) Msg {
	return T(func(d dict.Dict) string { return s(d, a) })
}

// T2 is T1 with two arguments.
func T2[A, B any](s func(dict.Dict, A, B) string, a A, b B) Msg {
	return T(func(d dict.Dict) string { return s(d, a, b) })
}

// T3 is T1 with three arguments.
func T3[A, B, C any](s func(dict.Dict, A, B, C) string, a A, b B, c C) Msg {
	return T(func(d dict.Dict) string { return s(d, a, b, c) })
}

// S is s as it is, without translation.
func S(s string) Msg {
	if s == "" {
		return Msg{parts: nil}
	}
	return Msg{parts: []any{s}}
}

// Cat joins parts: strings are kept as they are, Msg and error values become text
// when the message is shown.
func Cat(parts ...any) Msg { return Msg{parts: parts} }

// IsZero reports whether m is empty.
func (m Msg) IsZero() bool { return len(m.parts) == 0 }

// String is m in the language selected now (dict.SetLang).
func (m Msg) String() string {
	var sb strings.Builder
	for _, p := range m.parts {
		switch p := p.(type) {
		case string:
			sb.WriteString(p)
		case dict.Sentence:
			sb.WriteString(p(dict.Current()))
		default:
			fmt.Fprint(&sb, p)
		}
	}
	return sb.String()
}

// Same reports whether m and o say the same.
func (m Msg) Same(o Msg) bool { return m.String() == o.String() }

// Add is m followed by parts. Text added to text is merged, so a message
// grown one chunk at a time (a streamed reply) stays flat.
func (m Msg) Add(parts ...any) Msg {
	out := append([]any(nil), m.parts...)
	add := func(p any) {
		if s, ok := p.(string); ok && len(out) > 0 {
			if prev, ok := out[len(out)-1].(string); ok {
				out[len(out)-1] = prev + s
				return
			}
		}
		out = append(out, p)
	}
	for _, p := range parts {
		if pm, ok := p.(Msg); ok {
			for _, q := range pm.parts {
				add(q)
			}
			continue
		}
		add(p)
	}
	return Msg{parts: out}
}

// Error is an error whose text is a Msg.
type Error struct {
	Msg Msg
	// causes are the errors among the values of Msg, so that errors.Is and
	// errors.As see through it.
	causes []error
}

// Err is an error that says a string of internal/dict without arguments.
func Err(s dict.Sentence) error { return errOf(T(s)) }

// Err1 is an error that says a string of internal/dict with one argument.
func Err1[A any](s func(dict.Dict, A) string, a A) error { return errOf(T1(s, a), a) }

// Err2 is Err1 with two arguments.
func Err2[A, B any](s func(dict.Dict, A, B) string, a A, b B) error { return errOf(T2(s, a, b), a, b) }

// Err3 is Err1 with three arguments.
func Err3[A, B, C any](s func(dict.Dict, A, B, C) string, a A, b B, c C) error {
	return errOf(T3(s, a, b, c), a, b, c)
}

// ErrOf is an error carrying m.
func ErrOf(m Msg) error { return errOf(m, m.parts...) }

func errOf(m Msg, values ...any) error {
	var causes []error
	for _, v := range values {
		if err, ok := v.(error); ok {
			causes = append(causes, err)
		}
	}
	e := Error{Msg: m, causes: causes}
	return &e
}

// Error is the message in the language selected now.
func (e *Error) Error() string { return e.Msg.String() }

// Unwrap lists the errors among the values of the message.
func (e *Error) Unwrap() []error { return e.causes }

// Of is the message of err: the Msg of a *Error, and err's own text otherwise.
func Of(err error) Msg {
	if err == nil {
		return S("")
	}
	if e, ok := err.(*Error); ok {
		return e.Msg
	}
	return Cat(err)
}
