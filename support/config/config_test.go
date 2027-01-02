package config_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mm1995tk/kisui-terminal/support/config"
	"github.com/mm1995tk/kisui-terminal/support/regular"
)

type window struct {
	title string
	size  int64
}

type settings struct {
	theme   string
	on      bool
	port    *int64
	names   []string
	colors  map[string]string
	windows []window
}

var errOdd = errors.New("odd")

func even(n int64) (int64, error) {
	if n%2 != 0 {
		return 0, errOdd
	}
	return n, nil
}

var windowKeys = config.Of(
	config.At("title", func(w *window) *string { return &w.title }, config.Text),
	config.At("size", func(w *window) *int64 { return &w.size }, config.Then(config.Int, even)),
)

var keys = config.Of(
	config.At("theme", func(s *settings) *string { return &s.theme }, config.OneOf("dark", "light")),
	config.At("editor.on", func(s *settings) *bool { return &s.on }, config.Bool),
	config.At("editor.net.port", func(s *settings) **int64 { return &s.port }, config.Maybe(config.Int)),
	config.At("names", func(s *settings) *[]string { return &s.names }, config.Texts),
	config.At("colors", func(s *settings) *map[string]string { return &s.colors }, config.Map(config.KindStringMap, config.Text)),
	config.At("window", func(s *settings) *[]window { return &s.windows }, config.List(config.KindTables, config.Table(windowKeys, "title"))),
	config.Refused[settings]("secret", errOdd),
)

func TestFill(t *testing.T) {
	f, err := config.Parse(`theme = "light"
names = ["a", "b"]
[editor]
on = true
net.port = 80
[colors]
red = "#f00"
[[window]]
title = "one"
size = 2
`)
	if err != nil {
		t.Fatal(err)
	}
	var s settings
	if ps := keys.On(&s).Fill(f); ps != nil {
		t.Fatalf("problems: %+v", ps)
	}
	port := int64(80)
	want := settings{theme: "light", on: true, port: &port, names: []string{"a", "b"}, colors: map[string]string{"red": "#f00"}, windows: []window{{title: "one", size: 2}}}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("got %+v, want %+v", s, want)
	}
}

// Every mistake is reported, in the order of the file, with its key and its
// line. A key with a mistake keeps what it had, and the others are put.
func TestMistakes(t *testing.T) {
	f, err := config.Parse(`theme = "blue"
names = ["a", 1]
nope = 1
[editor]
on = true
net = 1
[colors]
red = 1
[secret]
x = 1
[[window]]
title = "one"
[[window]]
size = 3
`)
	if err != nil {
		t.Fatal(err)
	}
	s := settings{theme: "dark", on: false, port: nil, names: nil, colors: nil, windows: nil}
	type mistake struct {
		key  string
		line int
		err  error
	}
	var got []mistake
	for _, p := range keys.On(&s).Fill(f) {
		got = append(got, mistake{key: p.Key(), line: p.Line, err: p.Err})
	}
	want := []mistake{
		{key: "theme", line: 1, err: config.NotOneOf{Values: []string{"dark", "light"}}},
		{key: "names[1]", line: 2, err: config.WrongType{Want: config.KindString, Got: int64(1)}},
		{key: "nope", line: 3, err: config.UnknownKey{}},
		{key: "editor.net", line: 6, err: config.WrongType{Want: config.KindTable, Got: int64(1)}},
		{key: "colors.red", line: 8, err: config.WrongType{Want: config.KindString, Got: int64(1)}},
		{key: "secret", line: 9, err: errOdd},
		{key: "window[1]", line: 13, err: config.Missing{Key: "title"}},
		{key: "window[1].size", line: 14, err: errOdd},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if s.theme != "dark" || !s.on || s.names != nil || s.windows != nil {
		t.Errorf("settings: %+v", s)
	}
}

func TestSyntaxErrorLine(t *testing.T) {
	for text, line := range map[string]int{
		"a = 1\nb = \nc = 1\n":    2,
		"a = 1\nb\nc = 1\n":       2,
		"a = 1\n[t\nc = 1\n":      2,
		"a = 1\nb = \"x\nc = 1\n": 2,
	} {
		_, err := config.Parse(text)
		if e, ok := errors.AsType[config.SyntaxError](err); !ok || e.Line != line || e.Text == "" {
			t.Errorf("%q: %#v, want line %d", text, err, line)
		}
	}
}

func TestLoadMissing(t *testing.T) {
	if _, err := config.Load(filepath.Join(t.TempDir(), "none.toml")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v", err)
	}
}

func TestDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	if d, _ := config.Dir("app", "-nightly"); d != filepath.Join(home, "app") {
		t.Errorf("without the directory of the channel: %q", d)
	}
	if err := os.Mkdir(filepath.Join(home, "app-nightly"), 0o755); err != nil {
		t.Fatal(err)
	}
	if d, _ := config.Dir("app", "-nightly"); d != filepath.Join(home, "app-nightly") {
		t.Errorf("with it: %q", d)
	}
	t.Setenv("XDG_CONFIG_HOME", "relative")
	t.Setenv("HOME", home)
	if d, _ := config.Dir("app", ""); d != filepath.Join(home, ".config", "app") {
		t.Errorf("a relative XDG_CONFIG_HOME: %q", d)
	}
}

// A settings file that is not a regular file, or is too large, is refused.
func TestLoadRefusesWhatIsNotASettingsFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := config.Load(dir); !errors.Is(err, regular.ErrNotRegular) {
		t.Errorf("a folder: %v", err)
	}
	p := filepath.Join(dir, "large.toml")
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(p, 4<<20+1); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(p); !errors.Is(err, regular.ErrTooLarge) {
		t.Errorf("a large file: %v", err)
	}
}
