package shjargs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/cmd/internal/shjargs"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/start"
)

func TestParse(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.md")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "new.md")
	for _, c := range []struct {
		name string
		args []string
		want start.Start // nil for an error
		tui  bool
	}{
		{name: "nothing", args: nil, want: start.Folder{Dir: "."}, tui: false},
		{name: "file", args: []string{file}, want: start.File{Path: file, Preview: false}, tui: false},
		{name: "folder", args: []string{dir}, want: start.Folder{Dir: dir}, tui: false},
		{name: "what follows the path", args: []string{file, "--nope", "x"}, want: start.File{Path: file, Preview: false}, tui: false},
		{name: "preview", args: []string{"--preview", file}, want: start.File{Path: file, Preview: true}, tui: false},
		{name: "preview of a missing file", args: []string{"--preview", missing}, want: start.File{Path: missing, Preview: true}, tui: false},
		{name: "preview then --", args: []string{"--preview", "--", "-x.md"}, want: start.File{Path: "-x.md", Preview: true}, tui: false},
		{name: "after -- an option is a file", args: []string{"--", "--preview"}, want: start.File{Path: "--preview", Preview: false}, tui: false},
		{name: "tui", args: []string{"--tui"}, want: start.Folder{Dir: "."}, tui: true},
		{name: "tui and preview", args: []string{"--tui", "--preview", file}, want: start.File{Path: file, Preview: true}, tui: true},
		{name: "unknown option", args: []string{"--nope", file}, want: nil, tui: false},
		{name: "preview of nothing", args: []string{"--preview", "--"}, want: nil, tui: false},
		{name: "preview of a folder", args: []string{"--preview", dir}, want: nil, tui: false},
	} {
		got, err := shjargs.Parse(c.args)
		if (err != nil) != (c.want == nil) {
			t.Errorf("%s: err = %v", c.name, err)
		}
		if err == nil && got != (shjargs.Args{Start: c.want, TUI: c.tui}) {
			t.Errorf("%s: got %+v", c.name, got)
		}
	}
}

func TestField(t *testing.T) {
	if name, ok := shjargs.Field([]string{"--field", "query.sql"}); !ok || name != "query.sql" {
		t.Errorf("a field: %q %v", name, ok)
	}
	for _, args := range [][]string{nil, {"--field"}, {"a.txt"}, {"--field", "query.sql", "a.txt"}} {
		if name, ok := shjargs.Field(args); ok {
			t.Errorf("%q is the field %q", args, name)
		}
	}
}
