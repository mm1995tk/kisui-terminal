package search_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
)

// What a command says to search for, and in which files, goes into the fields of the
// window; its globs come after those of the settings.
func TestArgsFillTheFields(t *testing.T) {
	type fields struct{ query, repl, include, exclude string }
	vendored := settings.Search{Exclude: []string{"vendor/**"}, Include: nil}
	none := settings.Search{Exclude: nil, Include: nil}
	for _, c := range []struct {
		args    string
		replace bool
		def     settings.Search
		want    fields
	}{
		{args: "-x *.lock,dist/** --include=*.go foo bar", replace: false, def: vendored, want: fields{query: "foo bar", repl: "", include: "*.go", exclude: "vendor/**,*.lock,dist/**"}},
		{args: "-foo", replace: false, def: none, want: fields{query: "-foo", repl: "", include: "", exclude: ""}}, // no flag
		{args: `-x '*.lock,"dist/**"' -i "*.go" foo`, replace: false, def: none, want: fields{query: "foo", repl: "", include: "*.go", exclude: "*.lock,dist/**"}},
		{args: "foo => bar", replace: false, def: none, want: fields{query: "foo => bar", repl: "", include: "", exclude: ""}},

		{args: "foo => bar", replace: true, def: none, want: fields{query: "foo", repl: "bar", include: "", exclude: ""}},
		{args: "-x *.lock foo bar => baz qux", replace: true, def: none, want: fields{query: "foo bar", repl: "baz qux", include: "", exclude: "*.lock"}},
		{args: "foo =>", replace: true, def: none, want: fields{query: "foo", repl: "", include: "", exclude: ""}},
		{args: "foo", replace: true, def: none, want: fields{query: "foo", repl: "", include: "", exclude: ""}},
	} {
		p := search.NewPanel(c.def)
		p.ShowArgs(c.args, c.replace, c.def)
		got := fields{query: p.In(search.FQuery).Value(), repl: p.In(search.FRepl).Value(), include: p.In(search.FInclude).Value(), exclude: p.In(search.FExclude).Value()}
		if got != c.want {
			t.Errorf("%q (replace %v) = %+v, want %+v", c.args, c.replace, got, c.want)
		}
	}
}
