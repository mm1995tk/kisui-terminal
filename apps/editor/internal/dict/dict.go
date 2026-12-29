// Package dict holds every user-visible string of shijimi-editor, both languages
// side by side, in the file of its subject (app.go, diff.go, ...). Code asks for a
// string by key with T; the language is chosen once, from `ui-language` in
// config.toml, with SetLang.
package dict

import (
	"errors"
	"fmt"
	"maps"
	"strings"
	"sync/atomic"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

// Supported language codes.
const (
	English  = "en"
	Japanese = "ja"
)

// Default is the language used when `ui-language` is unset or unknown.
const Default = English

// text is one string in every language. golangci-lint (exhaustruct_v5) stops at a
// literal that leaves a language out.
type text struct {
	ja, en string
}

// same is a string that is the same in every language, such as the name of an
// operation (opnames.go).
func same(s string) text { return text{ja: s, en: s} }

// in is t in the language of code.
func (t text) in(code string) string {
	if code == Japanese {
		return t.ja
	}
	return t.en
}

// table is the strings of one subject by key.
type table map[string]text

// subjects is the tables of the files of this package. No key is in two of them
// (TestKeysAreInOneTable).
var subjects = []table{
	app,
	spaceMenu,
	areaKeys,
	palette,
	editing,
	explorer,
	search,
	preview,
	lsp,
	diff,
	review,
	hosts,
	agent,
	trust,
	config,
	cli,
}

// sentences is all of subjects in one table.
var sentences = merged(subjects)

func merged(from []table) table {
	all := table{}
	for _, t := range from {
		maps.Copy(all, t)
	}
	return all
}

// current is the code of the language of this process.
var current atomic.Pointer[string]

func init() { SetLang(Default) }

// SetLang selects the UI language by its code ("en" or "ja"). An empty or
// unknown code selects the default, English.
func SetLang(code string) {
	if !Valid(code) {
		code = Default
	}
	current.Store(&code)
}

// Valid reports whether code names a supported language.
func Valid(code string) bool {
	return code == English || code == Japanese
}

// Lang returns the code of the language selected now.
func Lang() string { return *current.Load() }

// T returns the string for key in the selected language, and the key itself when
// there is none, so a gap never blanks the screen.
func T(key string) string {
	if t, ok := sentences[key]; ok {
		return t.in(Lang())
	}
	return key
}

// Text turns m into text in the selected language: the string for m.Key with
// its Args filled in. An arg that is a Msg or an error is translated first. A Msg
// with no key is its Args joined.
func Text(m core.Msg) string {
	if m.Key == "" {
		var sb strings.Builder
		for _, a := range m.Args {
			sb.WriteString(argText(a))
		}
		return sb.String()
	}
	args := make([]any, len(m.Args))
	for i, a := range m.Args {
		args[i] = argValue(a)
	}
	return fmt.Sprintf(T(m.Key), args...)
}

// ErrText is the text of err: Text for an error made by msg, and for the
// mistakes of a configuration file (a *core.ConfigError), and its own text
// otherwise.
func ErrText(err error) string {
	if err == nil {
		return ""
	}
	if e, ok := err.(*core.MsgError); ok {
		return Text(e.Msg)
	}
	if e, ok := errors.AsType[*core.ConfigError](err); ok {
		return Text(e.Msg())
	}
	return err.Error()
}

func argValue(a any) any {
	switch v := a.(type) {
	case core.Msg:
		return Text(v)
	case error:
		return ErrText(v)
	}
	return a
}

func argText(a any) string {
	if s, ok := a.(string); ok {
		return s
	}
	return fmt.Sprint(argValue(a))
}
