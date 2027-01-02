package keys_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// A key shared by two rows runs the one that is usable, and one that is not usable now is
// still a key of the place.
func TestTable(t *testing.T) {
	does := func(s string) func(int) []string { return func(int) []string { return []string{s} } }
	table := keys.Table[int, string]{
		{Key: "x", Also: []string{"X"}, Label: dict.Dict.KeyUp, OK: func(n int) bool { return n == 1 }, Run: does("one")},
		{Key: "x", Also: nil, Label: dict.Dict.KeyDown, OK: func(n int) bool { return n == 2 }, Run: does("two")},
		{Key: "y", Also: nil, Label: dict.Dict.KeyTop, OK: nil, Run: does("y")},
	}
	for _, c := range []struct {
		on      int
		key     string
		want    []string
		handled bool
	}{
		{on: 1, key: "x", want: []string{"one"}, handled: true},
		{on: 1, key: "X", want: []string{"one"}, handled: true},
		{on: 2, key: "x", want: []string{"two"}, handled: true},
		{on: 3, key: "x", want: nil, handled: true},
		{on: 3, key: "y", want: []string{"y"}, handled: true},
		{on: 3, key: "z", want: nil, handled: false},
	} {
		if got, handled := table.Run(c.on, c.key); !slices.Equal(got, c.want) || handled != c.handled {
			t.Errorf("%s on %d: %v %v, want %v %v", c.key, c.on, got, handled, c.want, c.handled)
		}
	}
	if got := table.Items(3); len(got) != 1 || got[0].Key != "y" || len(table.All()) != 3 {
		t.Errorf("on 3 are %v of %d", got, len(table.All()))
	}
}
