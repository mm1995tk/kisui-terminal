// Package dicttest says for a test which string of internal/dict a text is,
// whatever the values in it are.
package dicttest

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Sample is a value of the type typ of an argument of a method of dict.Dict, and
// how it is written in a string. n tells the arguments of one string apart.
func Sample(typ reflect.Type, n int) (v reflect.Value, written string) {
	word, number := fmt.Sprintf("<arg%d>", n), 4001+n
	switch {
	case typ == reflect.TypeFor[error]() || typ == reflect.TypeFor[fmt.Stringer]():
		return reflect.ValueOf(said{error: errors.New(word)}), word
	case typ.Kind() == reflect.String:
		return reflect.ValueOf(word), word
	case typ.Kind() == reflect.Int32: // a rune
		return reflect.ValueOf('a' + rune(n)), string('a' + rune(n))
	case typ.Kind() == reflect.Uint32: // a permission
		return reflect.ValueOf(uint32(number)), fmt.Sprintf("%04o", number)
	case typ.Kind() == reflect.Int:
		return reflect.ValueOf(number), fmt.Sprint(number)
	}
	panic(fmt.Sprintf("no sample of the type %s: add one here", typ))
}

// said is an error and a fmt.Stringer.
type said struct{ error }

var _ error = *new(said)

func (s said) String() string { return s.Error() }

// Is reports whether text is the string s, in the language selected now: a method
// of dict.Dict, such as dict.Dict.Saved, with any values, or the text itself.
func Is(text fmt.Stringer, s any) bool {
	return regexp.MustCompile(`(?s)\A` + pattern(s) + `\z`).MatchString(text.String())
}

// In reports whether the string s is in text, as Is does.
func In(text string, s any) bool { return regexp.MustCompile(`(?s)` + pattern(s)).MatchString(text) }

func pattern(s any) string {
	if text, ok := s.(string); ok {
		return regexp.QuoteMeta(text)
	}
	f := reflect.ValueOf(s)
	in := []reflect.Value{reflect.ValueOf(dict.Current())}
	var values []string
	for n := 1; n < f.Type().NumIn(); n++ {
		v, written := Sample(f.Type().In(n), n)
		in, values = append(in, v), append(values, regexp.QuoteMeta(written))
	}
	p := regexp.QuoteMeta(f.Call(in)[0].String())
	for _, v := range values {
		p = regexp.MustCompile(regexp.QuoteMeta(v)).ReplaceAllLiteralString(p, ".*")
	}
	return p
}

// Select selects the language l for the test t, and Default after it.
func Select(t testing.TB, l dict.Lang) {
	t.Helper()
	dict.SetLang(l)
	t.Cleanup(func() { dict.SetLang(dict.Default) })
}
