package shj

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseStartArgs(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.md")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		args    []string
		want    startArgs
		wantErr bool
	}{
		{name: "file", args: []string{file}, want: startArgs{
			dir:     ".",
			file:    file,
			single:  true,
			preview: false,
		}, wantErr: false},
		{name: "directory", args: []string{dir}, want: startArgs{
			dir:     dir,
			file:    "",
			single:  false,
			preview: false,
		}, wantErr: false},
		{name: "preview file", args: []string{"--preview", file}, want: startArgs{dir: ".", file: file, single: true, preview: true}, wantErr: false},
		{name: "preview then --", args: []string{"--preview", "--", "-x.md"}, want: startArgs{dir: ".", file: "-x.md", single: true, preview: true}, wantErr: false},
		{name: "-- then a dash name", args: []string{"--", "-x.md"}, want: startArgs{
			dir:     ".",
			file:    "-x.md",
			single:  true,
			preview: false,
		}, wantErr: false},
		{name: "after -- an option is a file", args: []string{"--", "--preview"}, want: startArgs{
			dir:     ".",
			file:    "--preview",
			single:  true,
			preview: false,
		}, wantErr: false},
		{name: "preview a missing file", args: []string{"--preview", filepath.Join(dir, "new.md")}, want: startArgs{dir: ".", file: filepath.Join(dir, "new.md"), single: true, preview: true}, wantErr: false},
		{name: "unknown option", args: []string{"-x"}, want: startArgs{
			dir:     "",
			file:    "",
			single:  false,
			preview: false,
		}, wantErr: true},
		{name: "unknown option before file", args: []string{"--nope", file}, want: startArgs{
			dir:     "",
			file:    "",
			single:  false,
			preview: false,
		}, wantErr: true},
		{name: "preview alone", args: []string{"--preview"}, want: startArgs{
			dir:     "",
			file:    "",
			single:  false,
			preview: false,
		}, wantErr: true},
		{name: "preview and --", args: []string{"--preview", "--"}, want: startArgs{
			dir:     "",
			file:    "",
			single:  false,
			preview: false,
		}, wantErr: true},
		{name: "preview a directory", args: []string{"--preview", dir}, want: startArgs{
			dir:     "",
			file:    "",
			single:  false,
			preview: false,
		}, wantErr: true},
	}
	for _, c := range cases {
		got, err := parseStartArgs(c.args)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, want error %v", c.name, err, c.wantErr)
			continue
		}
		if !c.wantErr && got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}
