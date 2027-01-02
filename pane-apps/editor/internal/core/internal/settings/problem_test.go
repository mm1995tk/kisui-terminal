package settings_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// setup makes a user directory and a project directory and returns a function
// that writes a file into the user's directory.
func setup(t *testing.T) (root, userDir string, write func(name, content string) string) {
	t.Helper()
	root = t.TempDir()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", t.TempDir())
	userDir = filepath.Join(xdg, "shijimi-editor")
	os.MkdirAll(userDir, 0o755)
	write = func(name, content string) string {
		p := filepath.Join(userDir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	return
}

func problems(t *testing.T, root string) []settings.Problem {
	t.Helper()
	_, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err == nil {
		t.Fatal("Load returned no error")
	}
	var ce *settings.Error
	if !errors.As(err, &ce) {
		t.Fatalf("error is %T, want *Error", err)
	}
	return ce.Problems
}

func TestSyntaxErrorHasFileAndLine(t *testing.T) {
	root, _, write := setup(t)
	path := write("config.toml", "theme = \"x\"\n\n[editor\nwatch-files = true\n")
	if !strings.Contains(path, "config.toml") {
		t.Fatal(path)
	}
	ps := problems(t, root)
	if len(ps) != 1 || ps[0].File != path || ps[0].Line != 3 {
		t.Fatalf("problems = %+v", ps)
	}
	if !strings.Contains(ps[0].Error(), path+":3: ") {
		t.Fatalf("message = %q", ps[0].Error())
	}
}

func TestUnknownKey(t *testing.T) {
	root, _, write := setup(t)
	path := write("config.toml", "theme = \"x\"\n\n[editor]\nwatch-files = true\nline-numbers = \"relative\"\n\n[editr]\na = 1\n")
	// an unknown key is a warning: Load goes on, and the known keys are read
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil {
		t.Fatal(err)
	}
	ps := c.Warnings
	if len(ps) != 2 {
		t.Fatalf("warnings = %+v", ps)
	}
	if !ps[0].Warning || ps[0].File != path || ps[0].Line != 5 || ps[0].Key != "editor.line-numbers" {
		t.Fatalf("first = %+v", ps[0])
	}
	if ps[1].Line != 7 || ps[1].Key != "editr" {
		t.Fatalf("second = %+v", ps[1])
	}
}

// A wrong value of a known key stays an error, with the unknown key beside it only a warning.
func TestUnknownKeyBesideMistake(t *testing.T) {
	root, _, write := setup(t)
	write("config.toml", "theme = 1\nbogus = 2\n")
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	var ce *settings.Error
	if !errors.As(err, &ce) || len(ce.Problems) != 1 || ce.Problems[0].Key != "theme" {
		t.Fatalf("err = %v", err)
	}
	if len(c.Warnings) != 1 || c.Warnings[0].Key != "bogus" {
		t.Fatalf("warnings = %+v", c.Warnings)
	}
}

func TestWrongType(t *testing.T) {
	root, _, write := setup(t)
	write("config.toml", `
[editor]
watch-files = "yes"

[editor.auto-save.after-delay]
enable = true
timeout = "soon"

[search]
exclude = ["a", 2]
include = 1
`)
	ps := problems(t, root)
	want := []struct {
		line int
		key  string
	}{
		{line: 3, key: "editor.watch-files"},
		{line: 7, key: "editor.auto-save.after-delay.timeout"},
		{line: 10, key: "search.exclude[1]"},
		{line: 11, key: "search.include"},
	}
	// problems come in the order of the schema walk: sorted by key within a table
	got := map[string]int{}
	for _, p := range ps {
		got[p.Key] = p.Line
	}
	if len(ps) != len(want) {
		t.Fatalf("problems = %+v", ps)
	}
	for _, w := range want {
		if got[w.key] != w.line {
			t.Errorf("%s: line %d, want %d (all: %v)", w.key, got[w.key], w.line, got)
		}
	}
}

func TestWrongValues(t *testing.T) {
	root, _, write := setup(t)
	for name, c := range map[string]string{
		"zero timeout":    "[editor.auto-save.after-delay]\ntimeout = 0\n",
		"keys not string": "[keys.normal.g]\na = \"no_op\"\n",
	} {
		write("config.toml", c)
		if _, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// A tab is from 1 to 16 columns wide.
func TestWrongTabWidth(t *testing.T) {
	root, _, write := setup(t)
	for width, wrong := range map[int]bool{-1: true, 0: true, 1: false, 16: false, 17: true} {
		write("languages.toml", fmt.Sprintf("[[language]]\nname = \"go\"\nindent = { tab-width = %d }\n", width))
		_, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
		if (err != nil) != wrong {
			t.Errorf("a width of %d: %v", width, err)
		}
	}
}

func TestEveryProblemIsListed(t *testing.T) {
	root, _, write := setup(t)
	write("config.toml", "theme = 1\nbogus = 2\n")
	write("languages.toml", "[[language]]\nname = 3\n")
	ps := problems(t, root)
	if len(ps) != 2 {
		t.Fatalf("problems = %+v", ps)
	}
}

func TestLanguagesMistakes(t *testing.T) {
	root, _, write := setup(t)
	path := write("languages.toml", `
[language-server.my]
command = "x"
timeout = 5

[[language]]
name = "a"

[[language]]
name = "b"
file-types = ["b", 7]

[language.indent]
unit = 4

[[language]]
file-types = ["c"]
`)
	ps := problems(t, root)
	got := map[string]int{}
	for _, p := range ps {
		if p.File != path {
			t.Errorf("file = %s", p.File)
		}
		got[p.Key] = p.Line
	}
	want := map[string]int{
		"language[1].file-types[1]": 11,
		"language[1].indent.unit":   14,
		"language[2]":               16,
	}
	if len(got) != len(want) {
		t.Fatalf("problems = %+v", ps)
	}
	for k, l := range want {
		if got[k] != l {
			t.Errorf("%s: line %d, want %d (all: %v)", k, got[k], l, got)
		}
	}
}

func TestProjectFileIsChecked(t *testing.T) {
	root, _, _ := setup(t)
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	p := filepath.Join(root, ".shijimi-editor", "config.toml")
	os.WriteFile(p, []byte("[editor]\nwatch-files = 1\n"), 0o644)
	ps := problems(t, root)
	if len(ps) != 1 || ps[0].File != p || ps[0].Line != 2 {
		t.Fatalf("problems = %+v", ps)
	}
}

func TestValidConfigHasNoError(t *testing.T) {
	root, _, _ := setup(t)
	if _, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false}); err != nil {
		t.Fatal(err)
	}
}

// The reason is data, type names included: all of it is shown in the
// language it has selected, not in the language of the moment Load ran.
func TestReasonIsAMsg(t *testing.T) {
	root, _, write := setup(t)
	write("config.toml", "[editor]\nwatch-files = \"yes\"\n")
	_, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	ce, ok := err.(*settings.Error)
	if !ok || len(ce.Problems) != 1 {
		t.Fatalf("err = %v", err)
	}
	want := dict.Current().ConfigErrorType(msg.T(dict.Dict.ConfigTypeBool), msg.T(dict.Dict.ConfigTypeString))
	if got := ce.Problems[0].Reason; got.String() != want {
		t.Fatalf("reason = %v, want %v", got, want)
	}
}

func TestLanguageNameIsRequired(t *testing.T) {
	root, _, write := setup(t)
	for _, c := range []string{"[[language]]\nfile-types = [\"x\"]\n", "[[language]]\nname = \"\"\n"} {
		write("languages.toml", c)
		if _, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false}); err == nil {
			t.Errorf("no error for %q", c)
		}
	}
}

// kisui-terminal reads its own settings file now. [server] and [gui] left in
// shijimi-editor's config.toml are keys this version does not read: a warning,
// not a mistake, so the file still starts the editor.
func TestKisuiTerminalKeysAreUnknownKeys(t *testing.T) {
	root, _, write := setup(t)
	path := write("config.toml", "theme = \"x\"\n\n[server]\nidle_stop_days = 3\n\n[[gui.machines]]\nssh = \"dev\"\n")
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil {
		t.Fatal(err)
	}
	if c.Editor.Theme != "x" {
		t.Fatalf("theme = %q", c.Editor.Theme)
	}
	got := map[string]int{}
	for _, w := range c.Warnings {
		if !w.Warning || w.File != path {
			t.Fatalf("warning = %+v", w)
		}
		got[w.Key] = w.Line
	}
	if _, ok := got["gui"]; !ok || got["server"] != 3 || len(got) != 2 {
		t.Fatalf("warnings = %+v", c.Warnings)
	}
}

// keymap = "vscode" was a setting once. A config.toml that still has it starts
// the editor, with a warning that the key is not read.
func TestRemovedKeymapIsAWarning(t *testing.T) {
	root, _, write := setup(t)
	path := write("config.toml", "keymap = \"vscode\"\n\n[editor]\nkeymap = \"vscode\"\nwatch-files = false\n")
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil {
		t.Fatal(err)
	}
	if c.Editor.WatchFiles {
		t.Fatal("the known key beside it was not read")
	}
	got := map[string]bool{}
	for _, w := range c.Warnings {
		if !w.Warning || w.File != path {
			t.Fatalf("warning = %+v", w)
		}
		got[w.Key] = true
	}
	if !got["keymap"] || !got["editor.keymap"] {
		t.Fatalf("warnings = %+v", c.Warnings)
	}
}

// [browser] (the port forward, removed in #670) is read by nothing now. A
// config.toml that still has it loads, and the key is a warning.
func TestRemovedBrowserTableIsAWarning(t *testing.T) {
	root, _, write := setup(t)
	write("config.toml", "[browser]\nlisten-host = \"0.0.0.0\"\n")
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Warnings) != 1 || !c.Warnings[0].Warning || c.Warnings[0].Key != "browser" {
		t.Fatalf("warnings = %+v", c.Warnings)
	}
}
