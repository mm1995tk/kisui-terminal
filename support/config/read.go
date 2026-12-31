package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Kind is a kind of value, as a message names it.
type Kind int

const (
	KindString Kind = iota
	KindBool
	KindInt
	KindFloat
	KindDateTime
	KindNull
	KindArray
	KindStrings       // an array of strings
	KindStringMap     // a table whose values are strings
	KindTable         // a table
	KindTables        // an array of tables
	KindStringOrTable // a string or a table
	KindOther         // nothing the decoder gives
)

// KindOf is the kind of a decoded value.
func KindOf(x any) Kind {
	switch x.(type) {
	case string:
		return KindString
	case bool:
		return KindBool
	case int64:
		return KindInt
	case float64:
		return KindFloat
	case time.Time:
		return KindDateTime
	case nil:
		return KindNull
	case []any, []map[string]any:
		return KindArray
	case map[string]any:
		return KindTable
	}
	return KindOther
}

// The mistakes this package finds. They are not texts for a person: the
// application has the sentences. The errors of the checks of an application come
// back as they are.
type (
	// WrongType is a value that is not a Want.
	WrongType struct {
		Want Kind
		Got  any
	}
	// NotOneOf is a text that is not one of Values.
	NotOneOf struct{ Values []string }
	// Missing is a table without Key, or with an empty one.
	Missing struct{ Key string }
	// UnknownKey is a key that nothing reads. It does not make the table wrong:
	// the application says whether it is a mistake, a warning or nothing.
	UnknownKey struct{}
)

func (e WrongType) Error() string  { return fmt.Sprintf("wrong type %T", e.Got) }
func (e NotOneOf) Error() string   { return "not one of " + strings.Join(e.Values, ", ") }
func (e Missing) Error() string    { return "no " + e.Key }
func (e UnknownKey) Error() string { return "unknown key" }

// Problem is one mistake in a file.
type Problem struct {
	// Path is the key, one part for each table; "[1]" is the second item of an
	// array.
	Path []string
	// Line is the line of the key, or of the nearest table around it that has
	// one; 0 when unknown.
	Line int
	Err  error
}

// Key is Path as it is written: "language[1].indent.unit".
func (p Problem) Key() string {
	var b strings.Builder
	for i, s := range p.Path {
		if i > 0 && !strings.HasPrefix(s, "[") {
			b.WriteByte('.')
		}
		b.WriteString(s)
	}
	return b.String()
}

// Place is where a value is in the file, and where its mistakes go.
type Place struct {
	path []string
	out  *[]Problem
}

// Wrong adds a mistake about the value at p.
func (p Place) Wrong(err error) {
	*p.out = append(*p.out, Problem{Path: p.path, Line: 0, Err: err})
}

// in is the place of the key or the item seg of the value at p.
func (p Place) in(seg string) Place {
	return Place{path: append(slices.Clone(p.path), seg), out: p.out}
}

// Read turns a decoded value into a V. ok is false when it cannot; the mistakes
// are then at the place.
type Read[V any] func(x any, at Place) (v V, ok bool)

// as is a value that the decoder gives as a V.
func as[V any](want Kind) Read[V] {
	return func(x any, at Place) (V, bool) {
		v, ok := x.(V)
		if !ok {
			at.Wrong(WrongType{Want: want, Got: x})
		}
		return v, ok
	}
}

// Text is a string.
func Text(x any, at Place) (string, bool) { return as[string](KindString)(x, at) }

// Bool is true or false.
func Bool(x any, at Place) (bool, bool) { return as[bool](KindBool)(x, at) }

// Int is an integer.
func Int(x any, at Place) (int64, bool) { return as[int64](KindInt)(x, at) }

// Any is any value.
func Any(x any, _ Place) (any, bool) { return x, true }

// Texts is an array of strings.
func Texts(x any, at Place) ([]string, bool) { return List(KindStrings, Text)(x, at) }

// Then is what f makes of the value r reads. An error of f is a mistake.
func Then[A, B any](r Read[A], f func(A) (B, error)) Read[B] {
	return func(x any, at Place) (B, bool) {
		var none B
		a, ok := r(x, at)
		if !ok {
			return none, false
		}
		b, err := f(a)
		if err != nil {
			at.Wrong(err)
			return none, false
		}
		return b, true
	}
}

// OneOf is one of values.
func OneOf(values ...string) Read[string] {
	return Then(Text, func(s string) (string, error) {
		if !slices.Contains(values, s) {
			return "", NotOneOf{Values: values}
		}
		return s, nil
	})
}

// Maybe is what r reads, as a pointer: with At, a field that stays nil when the
// file does not have the key.
func Maybe[V any](r Read[V]) Read[*V] {
	return func(x any, at Place) (*V, bool) {
		v, ok := r(x, at)
		if !ok {
			return nil, false
		}
		return &v, true
	}
}

// List is an array whose items r reads. want is what a message calls it. A wrong
// item makes the array wrong; every wrong one is reported.
func List[V any](want Kind, r Read[V]) Read[[]V] {
	return func(x any, at Place) ([]V, bool) {
		items, ok := Items(x)
		if !ok {
			at.Wrong(WrongType{Want: want, Got: x})
			return nil, false
		}
		out := make([]V, 0, len(items))
		for i, e := range items {
			v, good := r(e, at.in(fmt.Sprintf("[%d]", i)))
			ok = ok && good
			out = append(out, v)
		}
		return out, ok
	}
}

// Items is x as an array; ok is false when it is not one: the decoder gives an array of tables as
// []map[string]any, and any other (the empty one too) as []any.
func Items(x any) ([]any, bool) {
	switch x := x.(type) {
	case []any:
		return x, true
	case []map[string]any:
		out := make([]any, len(x))
		for i, m := range x {
			out[i] = m
		}
		return out, true
	}
	return nil, false
}

// Map is a table with any keys, whose values r reads. want is what a message
// calls it. A wrong value makes the table wrong; every wrong one is reported.
func Map[V any](want Kind, r Read[V]) Read[map[string]V] {
	return func(x any, at Place) (map[string]V, bool) {
		m, ok := x.(map[string]any)
		if !ok {
			at.Wrong(WrongType{Want: want, Got: x})
			return nil, false
		}
		out := make(map[string]V, len(m))
		for _, k := range slices.Sorted(maps.Keys(m)) {
			v, good := r(m[k], at.in(k))
			ok = ok && good
			out[k] = v
		}
		return out, ok
	}
}
