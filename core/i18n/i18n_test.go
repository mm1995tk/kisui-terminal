package i18n

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// sample is a value of the type t of an argument, and the ways it may be
// written in a sentence. n tells the arguments of one sentence apart.
func sample(t *testing.T, typ reflect.Type, n int) (reflect.Value, []string) {
	t.Helper()
	word, number := fmt.Sprintf("<arg%d>", n), 4001+n
	switch {
	case typ == reflect.TypeFor[error]():
		return reflect.ValueOf(errors.New(word)), []string{word}
	case typ.Kind() == reflect.String:
		return reflect.ValueOf(word), []string{word}
	case typ.ConvertibleTo(reflect.TypeFor[int]()):
		return reflect.ValueOf(number).Convert(typ), []string{fmt.Sprint(number), fmt.Sprintf("%o", number)}
	}
	t.Fatalf("no sample of the type %s: add one here", typ)
	return reflect.Value{}, nil
}

// Every sentence says something in both languages, with every argument in it.
func TestSentences(t *testing.T) {
	dict := reflect.TypeFor[Dictionary]()
	for m := range dict.Methods() {
		m := m
		for _, lang := range []Lang{En, Ja} {
			in := []reflect.Value{reflect.ValueOf(NewDict(lang))}
			var written [][]string
			for n := 1; n < m.Type.NumIn(); n++ {
				v, ways := sample(t, m.Type.In(n), n)
				in, written = append(in, v), append(written, ways)
			}
			got := m.Func.Call(in)[0].String()
			if strings.TrimSpace(got) == "" || strings.Contains(got, "%!") {
				t.Errorf("%s in %s: %q", m.Name, lang, got)
			}
			for n, ways := range written {
				if !slices.ContainsFunc(ways, func(w string) bool { return strings.Contains(got, w) }) {
					t.Errorf("%s in %s lacks the argument %d: %q", m.Name, lang, n+1, got)
				}
			}
		}
	}
}

func TestSetLang(t *testing.T) {
	defer SetLang(Default)
	SetLang(Ja)
	if got, want := Current().PaneOutside(), NewDict(Ja).PaneOutside(); got != want || got == NewDict(En).PaneOutside() {
		t.Errorf("Japanese is not selected: %q", got)
	}
}

func TestParseLang(t *testing.T) {
	for code, want := range map[string]bool{"en": true, "ja": true, "": false, "fr": false, "EN": false} {
		if lang, ok := ParseLang(code); ok != want || ok && string(lang) != code {
			t.Errorf("ParseLang(%q) = %q, %v", code, lang, ok)
		}
	}
}
