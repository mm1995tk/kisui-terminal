package keys

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Row is a key of a place that has keys of its own, such as the file tree: T is what the
// place is, and O what its keys leave for the editor to do.
type Row[T, O any] struct {
	Key   string
	Also  []string      // other keys that do the same, which no list shows
	Label dict.Sentence // what the key does, in the lists of keys
	// OK, when set, is the condition for the key to be usable. Rows may share a key when
	// their OK never hold at once: the key does one thing or another.
	OK  func(on T) bool
	Run func(on T) []O
}

func (r *Row[T, O]) usable(on T) bool { return r.OK == nil || r.OK(on) }

// Table is the keys of a place. What they do and the lists that show them both come from
// it, so a row added to it works and is listed, and a key that is not in it is not the
// place's.
type Table[T, O any] []Row[T, O]

// Item is a key as a list shows it.
type Item struct {
	Key   string
	Label dict.Sentence
}

// Run runs key on on. handled is false when the key is not in the table; a key whose rows
// are not usable now is handled and does nothing.
func (t Table[T, O]) Run(on T, key string) (outs []O, handled bool) {
	for i := range t {
		r := &t[i]
		if r.Key != key && !slices.Contains(r.Also, key) {
			continue
		}
		if r.usable(on) {
			return r.Run(on), true
		}
		handled = true
	}
	return nil, handled
}

// Items is the rows usable on on now.
func (t Table[T, O]) Items(on T) []Item {
	var out []Item
	for i := range t {
		if t[i].usable(on) {
			out = append(out, Item{Key: t[i].Key, Label: t[i].Label})
		}
	}
	return out
}

// All is every row, usable now or not.
func (t Table[T, O]) All() []Item {
	out := make([]Item, len(t))
	for i := range t {
		out[i] = Item{Key: t[i].Key, Label: t[i].Label}
	}
	return out
}
