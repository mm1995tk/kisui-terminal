package config

import (
	"maps"
	"slices"
	"sort"
	"strings"
)

// Key is one key of a file that fills a T.
type Key[T any] struct {
	// name is the key with the tables it is in: "server.start_dir".
	name string
	put  func(t *T, x any, at Place) bool
}

// With is the key name, which read turns into the V that set gets. set is not
// called when the file does not have the key, or has a wrong value.
func With[T, V any](name string, set func(*T, V), read Read[V]) Key[T] {
	return Key[T]{name: name, put: func(t *T, x any, place Place) bool {
		v, ok := read(x, place)
		if ok {
			set(t, v)
		}
		return ok
	}}
}

// At is the key name, which read turns into the V at points at. The field keeps
// what it has when the file does not have the key, or has a wrong value.
func At[T, V any](name string, at func(*T) *V, read Read[V]) Key[T] {
	return With(name, func(t *T, v V) { *at(t) = v }, read)
}

// Ignored is a key that is checked and not used.
func Ignored[T, V any](name string, read Read[V]) Key[T] {
	return With(name, func(*T, V) {}, read)
}

// Refused is a key (a table too) that this file may not have, for the reason err.
func Refused[T any](name string, err error) Key[T] {
	return Key[T]{name: name, put: func(_ *T, _ any, place Place) bool {
		place.Wrong(err)
		return false
	}}
}

// Keys are the keys of a file, or of a table in it.
type Keys[T any] []Key[T]

// Of is the keys.
func Of[T any](keys ...Key[T]) Keys[T] { return keys }

// Names are the names of the keys, in their order.
func (ks Keys[T]) Names() []string {
	out := make([]string, len(ks))
	for i, k := range ks {
		out[i] = k.name
	}
	return out
}

// Table is a table with keys. Each of required has to be there, and not empty.
func Table[T any](keys Keys[T], required ...string) Read[T] {
	return func(x any, at Place) (T, bool) {
		var t T
		m, ok := x.(map[string]any)
		if !ok {
			at.Wrong(WrongType{Want: KindTable, Got: x})
			return t, false
		}
		for _, k := range required {
			if v, has := m[k]; !has || v == "" {
				at.Wrong(Missing{Key: k})
				ok = false
			}
		}
		ok = keys.On(&t).table(m, at) && ok
		return t, ok
	}
}

// Bound is keys together with the structs they fill: what one file is read into.
// Join two with append.
type Bound []boundKey

type boundKey struct {
	name string
	put  func(x any, at Place) bool
}

// On is the keys, filling t.
func (ks Keys[T]) On(t *T) Bound {
	out := make(Bound, len(ks))
	for i, k := range ks {
		out[i] = boundKey{name: k.name, put: func(x any, at Place) bool { return k.put(t, x, at) }}
	}
	return out
}

// Fill puts what f says into the structs of b, in the order of b, and returns the
// mistakes, in the order of the file. A key with a mistake is left out, and the others are put. A
// key of f that is not in b is an UnknownKey.
func (b Bound) Fill(f File) []Problem {
	var out []Problem
	b.table(f.Raw, Place{path: nil, out: &out})
	if len(out) == 0 {
		return nil
	}
	lines := indexLines(f.text)
	for i := range out {
		out[i].Line = lines.find(out[i].Path)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

// table puts the keys of m, in the order of b. It reports false when one of them
// is wrong.
func (b Bound) table(m map[string]any, at Place) bool {
	here := map[string]boundKey{} // the keys of this table
	below := map[string]Bound{}   // the keys of the tables in it
	var names []string            // the names of both, once each
	for _, k := range b {
		first, rest, nested := strings.Cut(k.name, ".")
		if !slices.Contains(names, first) {
			names = append(names, first)
		}
		if nested {
			below[first] = append(below[first], boundKey{name: rest, put: k.put})
		} else {
			here[first] = k
		}
	}
	ok := true
	for _, name := range names {
		x, has := m[name]
		if !has {
			continue
		}
		if k, isKey := here[name]; isKey {
			ok = k.put(x, at.in(name)) && ok
			continue
		}
		t, isTable := x.(map[string]any)
		if !isTable {
			at.in(name).Wrong(WrongType{Want: KindTable, Got: x})
			ok = false
			continue
		}
		ok = below[name].table(t, at.in(name)) && ok
	}
	for _, name := range slices.Sorted(maps.Keys(m)) {
		if !slices.Contains(names, name) {
			at.in(name).Wrong(UnknownKey{})
		}
	}
	return ok
}
