// Package i18n holds every user-visible sentence of kisui. A sentence is a
// method of Dictionary with both languages side by side, in the file of its
// subject (browser.go, db.go, ...); what goes into the sentence is an argument
// of the method. The language is chosen once, from `ui-language` in
// kisui-terminal's config.toml and config.local.toml, with SetLang, and code
// asks for a sentence with Current().
package i18n

import "sync/atomic"

// Lang is the code of a language, as `ui-language` has it.
type Lang string

// The supported languages.
const (
	En Lang = "en"
	Ja Lang = "ja"
)

// Default is the language used when `ui-language` is unset.
const Default = En

// ParseLang is the language that code names. ok is false when kisui does not
// support it.
func ParseLang(code string) (lang Lang, ok bool) {
	switch l := Lang(code); l {
	case En, Ja:
		return l, true
	}
	return "", false
}

// Dictionary is the sentences in one language. Make it with NewDict.
type Dictionary struct {
	lang Lang
}

// NewDict is the sentences in the language l.
func NewDict(l Lang) Dictionary {
	return Dictionary{lang: l}
}

// Sentence is a sentence whose language is not chosen yet: a method of
// Dictionary that takes no argument, such as Dictionary.PaneOutside.
type Sentence = func(Dictionary) string

// text is one sentence in every language. golangci-lint (exhaustruct_v5) stops
// at a literal that leaves a language out.
type text struct {
	ja, en string
}

// pick is t in the language of d. This is the only place that looks at the
// language.
func (d Dictionary) pick(t text) string {
	switch d.lang {
	case Ja:
		return t.ja
	case En:
		return t.en
	}
	panic("i18n: unexpected language: " + string(d.lang))
}

// same is a word that is written the same in every language, such as the name
// of a flag or an abbreviation.
func same(word string) text { return {ja: word, en: word} }

// columns is the heading row of a table, one text for each column, so that the
// languages cannot have different numbers of columns.
func (d Dictionary) columns(names ...text) []string {
	row := make([]string, len(names))
	for i, name := range names {
		row[i] = d.pick(name)
	}
	return row
}

// current is the sentences in the language of this process.
var current atomic.Pointer[Dictionary]

func init() { SetLang(Default) }

// SetLang selects the language of this process.
func SetLang(l Lang) {
	d := NewDict(l)
	current.Store(&d)
}

// Current is the sentences in the language that SetLang selected.
func Current() Dictionary { return *current.Load() }
