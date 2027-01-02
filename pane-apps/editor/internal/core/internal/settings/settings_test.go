package settings_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
	"github.com/mm1995tk/kisui-terminal/support/config"
)

func TestProjectLanguages(t *testing.T) {
	root := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", t.TempDir())
	// what runs (a server's command and a formatter) comes from the user's own directory
	os.MkdirAll(filepath.Join(xdg, "shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(xdg, "shijimi-editor", "languages.toml"), []byte(`
[language-server.my-gopls]
command = "gopls"
args = ["serve"]

[[language]]
name = "go"
formatter = { command = "gofumpt", args = ["--path", "%{buffer_name}"] }
`), 0o644)
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "languages.toml"), []byte(`
[language-server.my-gopls]
config = { gofumpt = true }

[[language]]
name = "go"
language-servers = ["my-gopls"]
indent = { tab-width = 4, unit = "\t" }

[[language]]
name = "mylang"
file-types = ["ml2", { glob = "*.special" }]
language-servers = [{ name = "my-gopls", except-features = ["format"] }]
`), 0o644)
	c := load(root)
	l := c.LanguageFor(filepath.Join(root, "main.go"))
	if l == nil || l.Name != "go" || len(l.Servers) != 1 || l.Servers[0] != "my-gopls" || l.IndentUnit != "\t" {
		t.Fatalf("go = %+v", l)
	}
	if f := l.Formatter; f == nil || f.Command != "gofumpt" || len(f.Args) != 2 || f.Args[1] != "%{buffer_name}" {
		t.Fatalf("formatter = %+v", f)
	}
	if len(l.Roots) == 0 {
		t.Fatal("roots from defaults should be kept when not overridden")
	}
	s := c.Servers["my-gopls"]
	if s == nil || s.Command != "gopls" || s.Args[0] != "serve" || s.Config.(map[string]any)["gofumpt"] != true {
		t.Fatalf("server = %+v", s)
	}
	if l := c.LanguageFor("x/a.special"); l == nil || l.Name != "mylang" || l.Servers[0] != "my-gopls" {
		t.Fatalf("glob = %+v", l)
	}
}

// A crate of a Cargo workspace is served from the root of the workspace, which
// has the Cargo.lock: a rust-analyzer for each crate would load all of it again.
// The width and a unit of spaces are one setting: the one of the later file wins.
func TestLaterIndentWins(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("HOME", t.TempDir())
	user, project := filepath.Join(home, "shijimi-editor"), filepath.Join(root, ".shijimi-editor")
	for _, dir := range []string{user, project} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		user, project, unit string
		width               int
	}{
		{user: `unit = "    "`, project: "tab-width = 3", unit: "", width: 3},
		{user: "tab-width = 3", project: `unit = "    "`, unit: "    ", width: 4},
		{user: `unit = "\t"`, project: "tab-width = 3", unit: "\t", width: 3},
		{user: "tab-width = 3", project: `unit = "\t"`, unit: "\t", width: 3},
		{user: "tab-width = 3", project: `tab-width = 8, unit = "  "`, unit: "  ", width: 8},
	} {
		for dir, indent := range map[string]string{user: c.user, project: c.project} {
			text := "[[language]]\nname = \"rust\"\nindent = { " + indent + " }\n"
			if err := os.WriteFile(filepath.Join(dir, "languages.toml"), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		l := load(root).Languages["rust"]
		if l.IndentUnit != c.unit || l.TabWidth != c.width {
			t.Errorf("%s, and then %s: unit %q and width %d, want %q and %d", c.user, c.project, l.IndentUnit, l.TabWidth, c.unit, c.width)
		}
	}
}

func TestFindRoot(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	above := t.TempDir()
	root := filepath.Join(above, "repo")
	for _, f := range []string{
		"Cargo.lock", // above the folder that is open: not looked at
		"repo/ws/Cargo.toml", "repo/ws/Cargo.lock", "repo/ws/crate/Cargo.toml",
		"repo/ws/own/Cargo.toml", "repo/ws/own/Cargo.lock",
		"repo/nolock/Cargo.toml", "repo/nolock/crate/Cargo.toml",
		"repo/go/go.work", "repo/go/mod/go.mod", "repo/onemod/go.mod",
	} {
		path := filepath.Join(above, f)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, _ := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	for _, tt := range []struct{ lang, file, want string }{
		{"rust", "ws/crate/src/lib.rs", "ws"},
		{"rust", "ws/own/src/lib.rs", "ws/own"}, // a workspace of its own inside another
		{"rust", "nolock/crate/src/lib.rs", "nolock/crate"},
		{"rust", "script.rs", "."},
		{"go", "go/mod/a/a.go", "go"},
		{"go", "onemod/a/a.go", "onemod"},
	} {
		if got, want := c.Languages[tt.lang].FindRoot(filepath.Join(root, tt.file), root), filepath.Join(root, tt.want); got != want {
			t.Errorf("FindRoot(%s) = %s, want %s", tt.file, got, want)
		}
	}
}

// A project's settings must not choose a command the editor runs: a language
// server's command, args and environment, a formatter, and mermaid-command are
// mistakes there (config.err.useronly), and what is read is the same as without
// the project's file.
func TestProjectCannotChooseCommands(t *testing.T) {
	cases := []struct{ name, file, text, key string }{
		{name: "server command", file: "languages.toml", text: "[language-server.gopls]\ncommand = \"other\"\n", key: "language-server.gopls.command"},
		{name: "server args", file: "languages.toml", text: "[language-server.gopls]\nargs = [\"other\"]\n", key: "language-server.gopls.args"},
		{name: "server environment", file: "languages.toml", text: "[language-server.gopls]\nenvironment = { OTHER = \"1\" }\n", key: "language-server.gopls.environment"},
		{name: "new server", file: "languages.local.toml", text: "[language-server.other]\ncommand = \"other\"\n", key: "language-server.other.command"},
		{name: "formatter", file: "languages.toml", text: "[[language]]\nname = \"go\"\nformatter = { command = \"other\" }\n", key: "language[0].formatter"},
		{name: "mermaid", file: "config.local.toml", text: "[editor]\nmermaid-command = \"other {in} {out}\"\n", key: "editor.mermaid-command"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			want := load(root)
			os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
			os.WriteFile(filepath.Join(root, ".shijimi-editor", tc.file), []byte(tc.text), 0o644)
			c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
			var cerr *settings.Error
			if !errors.As(err, &cerr) || len(cerr.Problems) != 1 {
				t.Fatalf("err = %v", err)
			}
			if p := cerr.Problems[0]; p.Key != tc.key || !dicttest.Is(p.Reason, dict.Dict.ConfigErrorUserOnly) {
				t.Fatalf("problem = %+v", p)
			}
			if c.Editor.MermaidCommand != want.Editor.MermaidCommand {
				t.Fatalf("mermaid-command = %q, want %q", c.Editor.MermaidCommand, want.Editor.MermaidCommand)
			}
			for name, s := range c.Servers {
				w := want.Servers[name]
				if w == nil {
					server := settings.Server{
						Name:          name,
						Command:       "",
						Args:          nil,
						Env:           nil,
						Config:        nil,
						Customized:    false,
						CommandChosen: false,
					}
					w = &server
				}
				if s.Command != w.Command || !slices.Equal(s.Args, w.Args) || !maps.Equal(s.Env, w.Env) {
					t.Fatalf("server %s = %+v, want %+v", name, s, w)
				}
			}
			for name, l := range c.Languages {
				if w := want.Languages[name]; !reflect.DeepEqual(l.Formatter, w.Formatter) {
					t.Fatalf("formatter of %s = %+v, want %+v", name, l.Formatter, w.Formatter)
				}
			}
		})
	}
}

func TestSearchConfig(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte(`
[search]
exclude = ["*.lock", "dist/**"]
include = ["*.go"]
`), 0o644)
	c := load(root)
	if len(c.Search.Exclude) != 2 || c.Search.Exclude[1] != "dist/**" || len(c.Search.Include) != 1 {
		t.Fatalf("search = %+v", c.Search)
	}
}

func TestUserConfigDirFallsBackToDotConfig(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", home)
	os.MkdirAll(filepath.Join(home, ".config", "shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(home, ".config", "shijimi-editor", "languages.toml"), []byte(`
[language-server.nixd]
command = "nixd"

[[language]]
name = "nix"
language-servers = ["nixd"]
`), 0o644)
	if got := load(root).Languages["nix"].Servers; len(got) != 1 || got[0] != "nixd" {
		t.Fatalf("nix servers = %v", got)
	}
}

func TestAutoSave(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	c := load(root)
	if !c.Editor.AutoSave || c.Editor.AutoSaveDelay != time.Second {
		t.Fatalf("default = %+v", c.Editor)
	}
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte(`
[editor.auto-save]
on-switch = "discard"

[editor.auto-save.after-delay]
enable = false
timeout = 2500
`), 0o644)
	c = load(root)
	if c.Editor.AutoSave || c.Editor.AutoSaveDelay != 2500*time.Millisecond {
		t.Fatalf("override = %+v", c.Editor)
	}
}

// With auto-save off, nothing more is asked for: on-switch (what `kisui serve` did
// with the open files when a workspace switched folders) is no longer required.
// A file that still has it keeps loading, and a value that is neither save nor
// discard is a mistake of its own.
func TestOnSwitchIsNotRequired(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	path := filepath.Join(root, ".shijimi-editor", "config.toml")
	os.WriteFile(path, []byte("[editor.auto-save.after-delay]\nenable = false\n"), 0o644)
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil || c.Editor.AutoSave {
		t.Fatalf("auto-save off: auto-save = %v, err = %v", c.Editor.AutoSave, err)
	}
	os.WriteFile(path, []byte("[editor.auto-save]\non-switch = \"save\"\n[editor.auto-save.after-delay]\nenable = false\n"), 0o644)
	if _, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false}); err != nil {
		t.Errorf("on-switch = save: %v", err)
	}
	os.WriteFile(path, []byte("[editor.auto-save]\non-switch = \"maybe\"\n"), 0o644)
	if _, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false}); err == nil {
		t.Error("on-switch = maybe was accepted")
	}
}

// In the home directory and in the project, config.local.toml wins over
// config.toml and languages.local.toml over languages.toml of the same
// directory; a table is merged key by key and an array is replaced.
func TestLocalFilesWin(t *testing.T) {
	for _, where := range []string{"home", "project"} {
		t.Run(where, func(t *testing.T) {
			root := t.TempDir()
			xdg := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", xdg)
			t.Setenv("HOME", t.TempDir())
			dir := filepath.Join(root, ".shijimi-editor")
			if where == "home" {
				dir = filepath.Join(xdg, "shijimi-editor")
			}
			os.MkdirAll(dir, 0o755)
			write := func(name, text string) {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write("config.toml", "theme = \"x\"\n[editor]\nwatch-files = false\nline-number = \"relative\"\n[search]\nexclude = [\"a\", \"b\"]\n")
			write("config.local.toml", "[editor]\nwatch-files = true\n[search]\nexclude = [\"c\"]\n")
			write("languages.toml", "[language-server.my-ls]\nconfig = { a = \"one\", b = \"x\" }\n\n[[language]]\nname = \"go\"\nlanguage-servers = [\"my-ls\"]\nroots = [\"r1\", \"r2\"]\n")
			write("languages.local.toml", "[language-server.my-ls]\nconfig = { a = \"two\" }\n\n[[language]]\nname = \"go\"\nroots = [\"r3\"]\n")
			c := load(root)
			if !c.Editor.WatchFiles || c.Editor.LineNumber != "relative" {
				t.Fatalf("editor = %+v", c.Editor)
			}
			if len(c.Search.Exclude) != 1 || c.Search.Exclude[0] != "c" {
				t.Fatalf("search = %+v", c.Search)
			}
			s := c.Servers["my-ls"]
			if s == nil {
				t.Fatal("no server my-ls")
			}
			if m, _ := s.Config.(map[string]any); m["a"] != "two" || m["b"] != "x" {
				t.Fatalf("server = %+v", s)
			}
			if l := c.Languages["go"]; len(l.Servers) != 1 || l.Servers[0] != "my-ls" || len(l.Roots) != 1 || l.Roots[0] != "r3" {
				t.Fatalf("go = %+v", l)
			}
		})
	}
}

// The project's config.toml wins over the home directory's config.local.toml:
// the order of the directories comes first.
func TestProjectWinsOverHomeLocal(t *testing.T) {
	root := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(filepath.Join(xdg, "shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(xdg, "shijimi-editor", "config.local.toml"), []byte("theme = \"x\"\n"), 0o644)
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte("theme = \"two\"\n"), 0o644)
	if c := load(root); c.Editor.Theme != "two" {
		t.Fatalf("theme = %q", c.Editor.Theme)
	}
}

// [keys] and [pr] are read from the home directory's config.local.toml, and
// are a mistake in the project's, as in config.toml.
func TestLocalUserOnlyKeys(t *testing.T) {
	root := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(filepath.Join(xdg, "shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(xdg, "shijimi-editor", "config.local.toml"), []byte("[keys.normal]\nx = \"mine\"\n"), 0o644)
	if c := load(root); c.Keys.Normal["x"] != "mine" {
		t.Fatalf("keys = %+v", c.Keys)
	}
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.local.toml"), []byte("[keys.normal]\nx = \"evil\"\n"), 0o644)
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err == nil || c.Keys.Normal["x"] != "mine" {
		t.Fatalf("a project's [keys] in config.local.toml: err = %v, keys = %+v", err, c.Keys)
	}
}

// config.nix and languages.nix are not read, even when they are broken.
func TestNixFilesAreNotRead(t *testing.T) {
	root := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", t.TempDir())
	for _, d := range []string{filepath.Join(xdg, "shijimi-editor"), filepath.Join(root, ".shijimi-editor")} {
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, "config.nix"), []byte(`{ theme = "x"; editor = ; }`), 0o644)
		os.WriteFile(filepath.Join(d, "languages.nix"), []byte(`{ language = [ { name = "mylang"; file-types = [ "ml2" ]; } ]; }`), 0o644)
	}
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil || len(c.Warnings) != 0 || len(c.Sources) != 0 {
		t.Fatalf("err = %v, warnings = %v, sources = %v", err, c.Warnings, c.Sources)
	}
	if c.Editor.Theme != "" || c.LanguageFor("a.ml2") != nil {
		t.Fatalf("a Nix file was read: %+v", c.Editor)
	}
}

func TestHelixDirsAreIgnored(t *testing.T) {
	root := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("HOME", t.TempDir())
	for _, d := range []string{filepath.Join(cfg, "helix"), filepath.Join(root, ".helix")} {
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, "config.toml"), []byte("theme = \"x\"\n[editor]\nwatch-files = false\n"), 0o644)
		os.WriteFile(filepath.Join(d, "languages.toml"), []byte("[[language]]\nname = \"mylang\"\nfile-types = [\"ml2\"]\n"), 0o644)
	}
	c := load(root)
	if c.Editor.Theme != "" || !c.Editor.WatchFiles {
		t.Fatalf("helix config.toml must be ignored: %+v", c.Editor)
	}
	if l := c.LanguageFor("a.ml2"); l != nil {
		t.Fatalf("helix languages.toml must be ignored: %+v", l)
	}
}

func TestMergeKeys(t *testing.T) {
	root := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(filepath.Join(xdg, "shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(xdg, "shijimi-editor", "config.toml"), []byte(`
[keys.normal]
"C-s" = ":write"
h = "move_char_right"
[keys.insert]
"A-x" = "normal_mode"
[keys.select]
j = "extend_line_below"
`), 0o644)
	c := load(root)
	if c.Keys.Normal["C-s"] != ":write" || c.Keys.Normal["h"] != "move_char_right" {
		t.Fatalf("normal = %v", c.Keys.Normal)
	}
	if c.Keys.Insert["A-x"] != "normal_mode" || c.Keys.Select["j"] != "extend_line_below" {
		t.Fatalf("insert = %v, select = %v", c.Keys.Insert, c.Keys.Select)
	}
}

// [server] and [keys] in a project's config are not read, and say so
// instead of being ignored in silence.
func TestUserOnlySectionsInProjectAreErrors(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte("[keys.normal]\nl = \":sh evil\"\n"), 0o644)
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err == nil {
		t.Fatal("a project's [keys] must be an error")
	}
	if _, ok := c.Keys.Normal["l"]; ok {
		t.Fatalf("project keys must not be read: %v", c.Keys.Normal)
	}
}

func goplsConfig(t *testing.T, root string) map[string]any {
	t.Helper()
	s := load(root).Servers["gopls"]
	if s == nil {
		t.Fatal("no gopls server")
	}
	m, ok := s.Config.(map[string]any)
	if !ok {
		t.Fatalf("gopls config = %#v", s.Config)
	}
	return m
}

func TestGoplsSemanticTokensDefault(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	if m := goplsConfig(t, root); m["semanticTokens"] != true {
		t.Fatalf("config = %#v", m)
	}
}

func TestServerConfigMergesByKey(t *testing.T) {
	cases := []struct {
		name, toml string
		want       map[string]any
	}{
		{name: "add key", toml: `config = { gofumpt = true }`, want: map[string]any{"gofumpt": true, "semanticTokens": true}},
		{name: "override", toml: `config = { semanticTokens = false }`, want: map[string]any{"semanticTokens": false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
			os.WriteFile(filepath.Join(root, ".shijimi-editor", "languages.toml"),
				[]byte("[language-server.gopls]\n"+tc.toml+"\n"), 0o644)
			m := goplsConfig(t, root)
			if len(m) != len(tc.want) {
				t.Fatalf("config = %#v, want %#v", m, tc.want)
			}
			for k, v := range tc.want {
				if m[k] != v {
					t.Fatalf("config = %#v, want %#v", m, tc.want)
				}
			}
		})
	}
}

func TestServerConfigMergesTheTablesInIt(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir := filepath.Join(root, ".shijimi-editor")
	os.MkdirAll(dir, 0o755)
	for name, config := range map[string]string{"languages.toml": "a = { x = 1, y = 2 }, l = [1, 2]", "languages.local.toml": "a = { y = 3 }, l = [9]"} {
		os.WriteFile(filepath.Join(dir, name), []byte("[language-server.gopls]\nconfig = { "+config+" }\n"), 0o644)
	}
	m := goplsConfig(t, root)
	if want := map[string]any{"x": int64(1), "y": int64(3)}; !reflect.DeepEqual(m["a"], want) {
		t.Errorf("a table = %#v, want %#v", m["a"], want)
	}
	if want := []any{int64(9)}; !reflect.DeepEqual(m["l"], want) { // an array is replaced
		t.Errorf("an array = %#v, want %#v", m["l"], want)
	}
}

var nightly = settings.Options{DirSuffix: "-nightly", Sections: nil, NoProject: false}

func TestNightlyReadsItsOwnUserDir(t *testing.T) {
	o := settings.Options{DirSuffix: "", Sections: nil, NoProject: false}
	root := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(filepath.Join(cfg, "shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(cfg, "shijimi-editor", "config.toml"), []byte("theme = \"stable\"\n[keys.normal]\nx = \"a\"\n"), 0o644)

	// A nightly build without its own directory reads the stable one, [keys] included.
	o = nightly
	c := loadWith(root, o)
	if c.Editor.Theme != "stable" || c.Keys.Normal["x"] != "a" {
		t.Fatalf("nightly without its own dir must read shijimi-editor: %+v %+v", c.Editor, c.Keys)
	}

	// Once shijimi-editor-nightly exists, the stable directory is not read at all.
	os.MkdirAll(filepath.Join(cfg, "shijimi-editor-nightly"), 0o755)
	os.WriteFile(filepath.Join(cfg, "shijimi-editor-nightly", "config.toml"), []byte("[keys.normal]\nx = \"b\"\n"), 0o644)
	c = loadWith(root, o)
	if c.Editor.Theme != "" || c.Keys.Normal["x"] != "b" {
		t.Fatalf("nightly must read only shijimi-editor-nightly: %+v %+v", c.Editor, c.Keys)
	}
	if want := filepath.Join(cfg, "shijimi-editor-nightly", "config.toml"); len(c.Sources) != 1 || c.Sources[0] != want {
		t.Fatalf("sources = %v", c.Sources)
	}

	// The stable build never looks at the nightly directory.
	o = settings.Options{DirSuffix: "", Sections: nil, NoProject: false}
	c = loadWith(root, o)
	if c.Editor.Theme != "stable" || c.Keys.Normal["x"] != "a" {
		t.Fatalf("stable must read shijimi-editor: %+v %+v", c.Editor, c.Keys)
	}
}

// load is Load for a configuration that must be valid, with no Options.
func load(root string) *settings.Config {
	return loadWith(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
}

func loadWith(root string, o settings.Options) *settings.Config {
	c, err := settings.Load(root, o)
	if err != nil {
		panic(err)
	}
	return c
}

// testValue is a section's setting that keeps every value it was given.
type testValue struct{ colours []string }

// A section's keys are checked with the core's, shared tables included, and
// its Value reads each file in order.
func TestSections(t *testing.T) {
	root := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("HOME", t.TempDir())
	dir := filepath.Join(cfg, "shijimi-editor")
	os.MkdirAll(dir, 0o755)
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("colour = \"red\"\n[editor]\nwatch-files = false\nsize = 3\n"), 0o644)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte("colour = \"blue\"\n"), 0o644)
	sec := settings.Section{
		Name: "test",
		New: func() (any, config.Bound) {
			v := testValue{colours: nil}
			return &v, config.Of(
				config.With("colour", func(v *testValue, colour string) { v.colours = append(v.colours, colour) }, config.Text),
				config.Ignored[testValue]("editor.size", config.Int),
			).On(&v)
		},
	}
	c, err := settings.Load(root, settings.Options{Sections: []settings.Section{sec}, DirSuffix: "", NoProject: false})
	if err != nil {
		t.Fatal(err)
	}
	if v := c.Value("test").(*testValue); !slices.Equal(v.colours, []string{"red", "blue"}) {
		t.Fatalf("colours = %v, want the user's file then the project's", v.colours)
	}
	if c.Editor.WatchFiles {
		t.Fatal("the core's key of a table the section shares was not read")
	}
	if c.Value("none") != nil {
		t.Fatal("a section that was not registered has a Value")
	}
	// Without the section, its keys are not read: a warning, not an error.
	if c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false}); err != nil || len(c.Warnings) == 0 {
		t.Fatalf("a key no one reads: err = %v", err)
	}
}

// loadIn is load for a project whose config.toml says text.
func loadIn(t *testing.T, text string) *settings.Config {
	t.Helper()
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	if text != "" {
		os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
		os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte(text), 0o644)
	}
	return load(root)
}

func TestFileIconsOption(t *testing.T) {
	if !loadIn(t, "").Editor.FileIcons {
		t.Fatal("file-icons should default to true")
	}
	if loadIn(t, "[editor]\nfile-icons = false\n").Editor.FileIcons {
		t.Fatal("file-icons = false should disable icons")
	}
}

func TestThemeOption(t *testing.T) {
	if got := loadIn(t, "").Editor.Theme; got != "" {
		t.Fatalf("theme should default to empty, got %q", got)
	}
	if got := loadIn(t, "theme = \"github_dark\"\n").Editor.Theme; got != "github_dark" {
		t.Fatalf("top-level theme = %q", got)
	}
	if got := loadIn(t, "[editor]\ntheme = \"light\"\n").Editor.Theme; got != "light" {
		t.Fatalf("editor.theme = %q", got)
	}
}

func TestMouseHoverOption(t *testing.T) {
	if !loadIn(t, "").Editor.MouseHover {
		t.Fatal("mouse-hover should default to true")
	}
	if loadIn(t, "[editor]\nmouse-hover = false\n").Editor.MouseHover {
		t.Fatal("mouse-hover = false should disable it")
	}
}

func TestIndentGuidesOption(t *testing.T) {
	if !loadIn(t, "").Editor.IndentGuides {
		t.Fatal("indent-guides should default to true")
	}
	if loadIn(t, "[editor.indent-guides]\nrender = false\n").Editor.IndentGuides {
		t.Fatal("render = false should disable indent guides")
	}
}

func TestLineNumberOption(t *testing.T) {
	if got := loadIn(t, "").Editor.LineNumber; got != "absolute" {
		t.Fatalf("line-number should default to absolute, got %q", got)
	}
	if got := loadIn(t, "[editor]\nline-number = \"relative\"\n").Editor.LineNumber; got != "relative" {
		t.Fatalf("line-number = %q", got)
	}
}

// [pr.hosts] names the kind of the server at a host. It is read from the
// user's own directory only (it chooses the command the editor runs for the
// pull requests of the host), and a kind this version does not know is a
// mistake.
func TestPRHosts(t *testing.T) {
	root := t.TempDir()
	user := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", user)
	t.Setenv("HOME", t.TempDir())
	if c := load(root); c.PR.Hosts != nil {
		t.Fatalf("hosts without the setting = %v", c.PR.Hosts)
	}
	dir := filepath.Join(user, "shijimi-editor")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[pr.hosts]\n\"Git.Example.com\" = \"gitlab\"\n\"ghe.example.com\" = \"github\"\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "config.local.toml"), []byte("[pr.hosts]\n\"gitlab-work\" = \"gitlab\"\n"), 0o644)
	c := load(root)
	if len(c.PR.Hosts) != 3 || c.PR.Hosts["git.example.com"] != "gitlab" || c.PR.Hosts["ghe.example.com"] != "github" || c.PR.Hosts["gitlab-work"] != "gitlab" {
		t.Errorf("hosts = %v", c.PR.Hosts)
	}

	for text, why := range map[string]any{
		"[pr.hosts]\n\"git.example.com\" = \"bitbucket\"\n": dict.Dict.ConfigErrorOneOf,
		"[pr.hosts]\n\"git.example.com\" = 1\n":             dict.Dict.ConfigErrorType,
		"[pr]\nhosts = \"gitlab\"\n":                        dict.Dict.ConfigErrorType,
	} {
		os.WriteFile(filepath.Join(dir, "config.local.toml"), []byte(text), 0o644)
		_, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
		var cerr *settings.Error
		if !errors.As(err, &cerr) || len(cerr.Problems) != 1 || !dicttest.Is(cerr.Problems[0].Reason, why) {
			t.Errorf("%q: err = %v", text, err)
		}
	}
	os.Remove(filepath.Join(dir, "config.local.toml"))

	// a project does not name hosts
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte("[pr.hosts]\n\"github.com\" = \"gitlab\"\n"), 0o644)
	c, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	var cerr *settings.Error
	if !errors.As(err, &cerr) || len(cerr.Problems) != 1 || !dicttest.Is(cerr.Problems[0].Reason, dict.Dict.ConfigErrorUserOnly) || cerr.Problems[0].Key != "pr" {
		t.Errorf("in a project: err = %v", err)
	}
	if _, ok := c.PR.Hosts["github.com"]; ok || len(c.PR.Hosts) != 2 {
		t.Errorf("hosts with a project's = %v", c.PR.Hosts)
	}
}

// [pr.hosts] takes the kinds of Forgejo and Gitea too.
func TestPRHostsForgejo(t *testing.T) {
	user := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", user)
	t.Setenv("HOME", t.TempDir())
	dir := filepath.Join(user, "shijimi-editor")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[pr.hosts]\n\"Code.Example.com\" = \"forgejo\"\n\"git.example.org\" = \"gitea\"\n\"gl.example.com\" = \"gitlab\"\n"), 0o644)
	c := load(t.TempDir())
	if len(c.PR.Hosts) != 3 || c.PR.Hosts["code.example.com"] != "forgejo" || c.PR.Hosts["git.example.org"] != "gitea" || c.PR.Hosts["gl.example.com"] != "gitlab" {
		t.Errorf("hosts = %v", c.PR.Hosts)
	}
}

// The marks that say a languages.toml other than the built-in one chose a
// language's servers or wrote a server's table (internal/core/internal/external/lsp/tsgo.go reads them).
func TestChosenMarks(t *testing.T) {
	root := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", t.TempDir())
	c := load(root)
	if s := c.Servers["tsgo"]; s == nil || s.Command != "tsgo" || !slices.Equal(s.Args, []string{"--lsp", "--stdio"}) || s.Customized || s.CommandChosen {
		t.Fatalf("built-in tsgo = %+v", s)
	}
	if s := c.Servers["typescript-language-server"]; s.Customized || s.CommandChosen {
		t.Fatalf("built-in typescript-language-server = %+v", s)
	}
	for _, name := range []string{"typescript", "tsx", "javascript", "jsx"} {
		if l := c.Languages[name]; l.ServersChosen || !slices.Equal(l.Servers, []string{"typescript-language-server"}) {
			t.Fatalf("built-in %s = %+v", name, l)
		}
	}

	home := filepath.Join(xdg, "shijimi-editor")
	project := filepath.Join(root, ".shijimi-editor")
	os.MkdirAll(home, 0o755)
	os.MkdirAll(project, 0o755)
	os.WriteFile(filepath.Join(home, "languages.toml"), []byte("[language-server.tsgo]\ncommand = \"my-tsgo\"\n\n[[language]]\nname = \"tsx\"\nlanguage-servers = [\"tsgo\"]\n"), 0o644)
	os.WriteFile(filepath.Join(project, "languages.toml"), []byte("[[language]]\nname = \"jsx\"\nlanguage-servers = [\"typescript-language-server\"]\n"), 0o644)
	os.WriteFile(filepath.Join(project, "languages.local.toml"), []byte("[language-server.typescript-language-server]\nconfig = { a = 1 }\n"), 0o644)
	c = load(root)
	if s := c.Servers["tsgo"]; s.Command != "my-tsgo" || !s.CommandChosen || !s.Customized {
		t.Fatalf("tsgo = %+v", s)
	}
	if s := c.Servers["typescript-language-server"]; !s.Customized || s.CommandChosen {
		t.Fatalf("typescript-language-server = %+v", s)
	}
	for name, want := range map[string]bool{"typescript": false, "tsx": true, "javascript": false, "jsx": true} {
		if l := c.Languages[name]; l.ServersChosen != want {
			t.Errorf("%s chosen = %v", name, l.ServersChosen)
		}
	}
}
