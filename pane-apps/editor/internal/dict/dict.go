// Package dict holds every user-visible string of shijimi-editor. A string is a
// method of Dict with both languages side by side, in the file of its subject
// (app.go, diff.go, ...); what goes into it is an argument of the method. The
// language is chosen once, from `ui-language` in config.toml, with SetLang, and
// code asks for a string with Current(). It is the same as dict at the root of
// this repository, which is that of kisui.
package dict

import "sync/atomic"

// Lang is the code of a language, as `ui-language` has it.
type Lang string

// The supported languages.
const (
	En Lang = "en"
	Ja Lang = "ja"
)

// Default is the language used when `ui-language` is unset or unknown.
const Default = En

// ParseLang is the language that code names. ok is false when shijimi-editor does
// not support it.
func ParseLang(code string) (lang Lang, ok bool) {
	switch l := Lang(code); l {
	case En, Ja:
		return l, true
	}
	return "", false
}

// Dict is the strings in one language. Make it with New.
type Dict struct {
	lang Lang
}

// New is the strings in the language l.
func New(l Lang) Dict {
	return Dict{lang: l}
}

// Sentence is a string whose language is not chosen yet: a method of Dict that
// takes no argument, such as Dict.WindowTooSmall.
type Sentence = func(Dict) string

// text is one string in every language. golangci-lint (exhaustruct_v5) stops at a
// literal that leaves a language out.
type text struct {
	ja, en string
}

// pick is t in the language of d. This is the only place that looks at the
// language.
func (d Dict) pick(t text) string {
	switch d.lang {
	case Ja:
		return t.ja
	case En:
		return t.en
	}
	panic("dict: unexpected language: " + string(d.lang))
}

// same is a string that is the same in every language, such as the name of an
// operation (opPrefixes and opNames in dict_test.go).
func same(s string) text { return {ja: s, en: s} }

// current is the strings in the language of this process.
var current atomic.Pointer[Dict]

func init() { SetLang(Default) }

// SetLang selects the language of this process.
func SetLang(l Lang) {
	d := New(l)
	current.Store(&d)
}

// Current is the strings in the language that SetLang selected.
func Current() Dict { return *current.Load() }
