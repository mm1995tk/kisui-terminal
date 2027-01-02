package launch_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/launch"
)

func TestParse(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.md")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		args    []string
		want    launch.Args
		wantErr bool
	}{
		{name: "file", args: []string{file}, want: launch.Args{
			Dir:     ".",
			File:    file,
			Single:  true,
			Preview: false,
			TUI:     false,
		}, wantErr: false},
		{name: "directory", args: []string{dir}, want: launch.Args{
			Dir:     dir,
			File:    "",
			Single:  false,
			Preview: false,
			TUI:     false,
		}, wantErr: false},
		{name: "preview file", args: []string{"--preview", file}, want: launch.Args{Dir: ".", File: file, Single: true, Preview: true, TUI: false}, wantErr: false},
		{name: "preview then --", args: []string{"--preview", "--", "-x.md"}, want: launch.Args{Dir: ".", File: "-x.md", Single: true, Preview: true, TUI: false}, wantErr: false},
		{name: "-- then a dash name", args: []string{"--", "-x.md"}, want: launch.Args{
			Dir:     ".",
			File:    "-x.md",
			Single:  true,
			Preview: false,
			TUI:     false,
		}, wantErr: false},
		{name: "after -- an option is a file", args: []string{"--", "--preview"}, want: launch.Args{
			Dir:     ".",
			File:    "--preview",
			Single:  true,
			Preview: false,
			TUI:     false,
		}, wantErr: false},
		{name: "preview a missing file", args: []string{"--preview", filepath.Join(dir, "new.md")}, want: launch.Args{Dir: ".", File: filepath.Join(dir, "new.md"), Single: true, Preview: true, TUI: false}, wantErr: false},
		{name: "tui alone", args: []string{"--tui"}, want: launch.Args{Dir: ".", File: "", Single: false, Preview: false, TUI: true}, wantErr: false},
		{name: "tui and preview", args: []string{"--tui", "--preview", file}, want: launch.Args{Dir: ".", File: file, Single: true, Preview: true, TUI: true}, wantErr: false},
		{name: "unknown option", args: []string{"-x"}, want: launch.Args{
			Dir:     "",
			File:    "",
			Single:  false,
			Preview: false,
			TUI:     false,
		}, wantErr: true},
		{name: "unknown option before file", args: []string{"--nope", file}, want: launch.Args{
			Dir:     "",
			File:    "",
			Single:  false,
			Preview: false,
			TUI:     false,
		}, wantErr: true},
		{name: "preview alone", args: []string{"--preview"}, want: launch.Args{
			Dir:     "",
			File:    "",
			Single:  false,
			Preview: false,
			TUI:     false,
		}, wantErr: true},
		{name: "preview and --", args: []string{"--preview", "--"}, want: launch.Args{
			Dir:     "",
			File:    "",
			Single:  false,
			Preview: false,
			TUI:     false,
		}, wantErr: true},
		{name: "preview a directory", args: []string{"--preview", dir}, want: launch.Args{
			Dir:     "",
			File:    "",
			Single:  false,
			Preview: false,
			TUI:     false,
		}, wantErr: true},
	}
	for _, c := range cases {
		got, err := launch.Parse(c.args)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, want error %v", c.name, err, c.wantErr)
			continue
		}
		if !c.wantErr && got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}
