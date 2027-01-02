package config_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/support/config"
)

type look struct {
	theme string
	seen  []string
}

// The keys are applied in the order they are declared, not in the order of the
// file, and a key declared With set can join what the files before it said.
func TestDeclaredOrder(t *testing.T) {
	keys := config.Of(
		config.At("theme", func(l *look) *string { return &l.theme }, config.Text),
		config.At("editor.theme", func(l *look) *string { return &l.theme }, config.Text),
		config.With("seen", func(l *look, s string) { l.seen = append(l.seen, s) }, config.Text),
	)
	l := look{theme: "", seen: nil}
	for _, text := range []string{"seen = \"a\"\ntheme = \"top\"\n[editor]\ntheme = \"table\"\n", "seen = \"b\"\n"} {
		f, err := config.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if ps := keys.On(&l).Fill(f); len(ps) != 0 {
			t.Fatalf("%q: %v", text, ps)
		}
	}
	if l.theme != "table" || !slices.Equal(l.seen, []string{"a", "b"}) {
		t.Fatalf("got %+v", l)
	}
}

// An ignored key is not unknown, and its value is still checked.
func TestIgnored(t *testing.T) {
	keys := config.Of(config.Ignored[look]("old", config.OneOf("save", "discard")))
	for text, want := range map[string]int{"old = \"save\"": 0, "old = \"other\"": 1, "old = 1": 1} {
		f, err := config.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if ps := keys.On(&look{theme: "", seen: nil}).Fill(f); len(ps) != want {
			t.Errorf("%s: %v", text, ps)
		}
	}
}
