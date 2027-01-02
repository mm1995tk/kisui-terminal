package dict_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/dict"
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
	for m := range reflect.TypeFor[dict.Dict]().Methods() {
		for _, lang := range []dict.Lang{dict.En, dict.Ja} {
			in := []reflect.Value{reflect.ValueOf(dict.New(lang))}
			var written [][]string
			for n := 1; n < m.Type.NumIn(); n++ {
				v, ways := sample(t, m.Type.In(n), n)
				in, written = append(in, v), append(written, ways)
			}
			// a heading row is a []string: every column must say something
			got := m.Func.Call(in)[0].Interface()
			texts, ok := got.([]string)
			if !ok {
				texts = []string{got.(string)}
			}
			if len(texts) == 0 || slices.ContainsFunc(texts, func(s string) bool {
				return strings.TrimSpace(s) == "" || strings.ContainsAny(s, "\t") || strings.Contains(s, "%!")
			}) {
				t.Errorf("%s in %s: %q", m.Name, lang, texts)
			}
			for n, ways := range written {
				if !slices.ContainsFunc(ways, func(w string) bool { return strings.Contains(texts[0], w) }) {
					t.Errorf("%s in %s lacks the argument %d: %q", m.Name, lang, n+1, texts[0])
				}
			}
		}
	}
}

func TestSetLang(t *testing.T) {
	defer dict.SetLang(dict.Default)
	dict.SetLang(dict.Ja)
	if got, want := dict.Current().PaneOutside(), dict.New(dict.Ja).PaneOutside(); got != want || got == dict.New(dict.En).PaneOutside() {
		t.Errorf("Japanese is not selected: %q", got)
	}
}

func TestParseLang(t *testing.T) {
	for code, want := range map[string]bool{"en": true, "ja": true, "": false, "fr": false, "EN": false} {
		if lang, ok := dict.ParseLang(code); ok != want || ok && string(lang) != code {
			t.Errorf("ParseLang(%q) = %q, %v", code, lang, ok)
		}
	}
}
