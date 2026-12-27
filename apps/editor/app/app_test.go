package app

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "app")
	if err != nil {
		panic(err)
	}
	for _, k := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME"} {
		os.Setenv(k, filepath.Join(dir, k))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// noLines are the lines of a terminal's server that takes none.
var noLines = Lines{Unsaved: nil, Again: nil}

// shown is the output of a session, and the end of its input: the window goes
// once it is shown until.
type shown struct {
	sb    strings.Builder
	until string
	seen  chan struct{}
}

func (s *shown) Write(b []byte) (int, error) {
	was := strings.Contains(s.sb.String(), s.until)
	s.sb.Write(b)
	if !was && strings.Contains(s.sb.String(), s.until) {
		close(s.seen)
	}
	return len(b), nil
}

func (s *shown) Read([]byte) (int, error) {
	select {
	case <-s.seen:
	case <-time.After(10 * time.Second):
	}
	return 0, io.EOF
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	write := func(p, text string) {
		p = filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("ok/a.txt", "words of a\n")
	attach := `{"t":"size","cols":100,"rows":30,"main":{"cols":80,"rows":25},"side":{"cols":19,"rows":28},"borders":{}}` + "\n" + `{"t":"attach"}` + "\n"
	for _, c := range []struct {
		name, in string
		args     []string
		code     int
		out      string // in what is written
		problem  string
	}{
		{name: "folder", in: attach, args: []string{filepath.Join(dir, "ok")}, code: 0, out: `"kind":"tree"`, problem: ""},
		{name: "file", in: attach, args: []string{filepath.Join(dir, "ok/a.txt")}, code: 0, out: "words of a", problem: ""},
		{name: "no such option", in: attach, args: []string{"--nothing"}, code: 2, out: "", problem: "--nothing"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out := shown{sb: strings.Builder{}, until: c.out, seen: make(chan struct{})}
			var problems strings.Builder
			code := Run(c.args, nil, io.MultiReader(strings.NewReader(c.in), &out), &out, &problems, noLines)
			if code != c.code {
				t.Errorf("exit code %d, want %d: %s", code, c.code, problems.String())
			}
			if !strings.Contains(out.sb.String(), c.out) || (c.out == "" && out.sb.Len() > 0) {
				t.Errorf("wrote %q, want %q in it", out.sb.String(), c.out)
			}
			if !strings.Contains(problems.String(), c.problem) || (c.problem == "" && problems.Len() > 0) {
				t.Errorf("problems %q, want %q in them", problems.String(), c.problem)
			}
		})
	}
	config := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "shijimi-editor", "config.toml")
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("[editor\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(config) })
	var out, problems strings.Builder
	if code := Run([]string{filepath.Join(dir, "ok")}, nil, strings.NewReader(attach), &out, &problems, noLines); code != 1 || out.Len() > 0 || !strings.Contains(problems.String(), "config.toml") {
		t.Errorf("with a mistake in the settings: %d, %q, %q", code, out.String(), problems.String())
	}
}
