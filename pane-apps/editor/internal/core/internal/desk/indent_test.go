package desk_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// The indent of a file is the one of the settings, or else the usual one of its language. A
// file written with tabs keeps them where the settings name no unit. A tab is as wide as
// the one setting of the width says.
func TestIndentOfAFile(t *testing.T) {
	const two, four, tabs = "a {\n  b\n}\n", "a {\n    b\n}\n", "a {\n\tb\n}\n"
	width := func(language, indent string) string {
		return "[[language]]\nname = \"" + language + "\"\nindent = { " + indent + " }\n"
	}
	three, unit := width("typescript", "tab-width = 3"), width("typescript", `unit = "   "`)
	type indent struct {
		unit string
		tab  int // the columns of a tab
	}
	spaces := func(n int) indent { return indent{unit: strings.Repeat(" ", n), tab: n} }
	for _, c := range []struct {
		name, settings, file, text string
		want                       indent
	}{
		{name: "a TypeScript file of four", settings: "", file: "a.ts", text: four, want: spaces(2)},
		{name: "a TypeScript file of tabs", settings: "", file: "a.ts", text: tabs, want: indent{unit: "\t", tab: 2}},
		{name: "a width and an empty file", settings: three, file: "a.ts", text: "", want: spaces(3)},
		{name: "a width and a file of two", settings: three, file: "a.ts", text: two, want: spaces(3)},
		{name: "a width and a file of tabs", settings: three, file: "a.ts", text: tabs, want: indent{unit: "\t", tab: 3}},
		{name: "a unit and a file of two", settings: unit, file: "a.ts", text: two, want: spaces(3)},
		{name: "a unit and a file of tabs", settings: unit, file: "a.ts", text: tabs, want: spaces(3)},
		{name: "the settings of another language", settings: three, file: "a.tsx", text: "", want: spaces(2)},
		{name: "Go", settings: "", file: "a.go", text: "", want: indent{unit: "\t", tab: 4}},
		{name: "a width for Go", settings: width("go", "tab-width = 8"), file: "a.go", text: "", want: indent{unit: "\t", tab: 8}},
		{name: "a width and a unit of a tab", settings: width("go", `tab-width = 2, unit = "\t"`), file: "a.go", text: "", want: indent{unit: "\t", tab: 2}},
		{name: "Rust", settings: "", file: "a.rs", text: "", want: spaces(4)},
		{name: "TypeScript", settings: "", file: "a.ts", text: "", want: spaces(2)},
		{name: "TSX", settings: "", file: "a.tsx", text: "", want: spaces(2)},
		{name: "JavaScript", settings: "", file: "a.mjs", text: "", want: spaces(2)},
		{name: "JSX", settings: "", file: "a.jsx", text: "", want: spaces(2)},
		{name: "JSON", settings: "", file: "a.json", text: "", want: spaces(2)},
		{name: "YAML", settings: "", file: "a.yml", text: "", want: spaces(2)},
		{name: "CSS", settings: "", file: "a.css", text: "", want: spaces(2)},
		{name: "Nix", settings: "", file: "a.nix", text: "", want: spaces(2)},
		{name: "TOML", settings: "", file: "a.toml", text: "", want: spaces(2)},
		{name: "a shell script", settings: "", file: "a.sh", text: "", want: spaces(2)},
	} {
		root, config := t.TempDir(), t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", config)
		t.Setenv("HOME", t.TempDir())
		if err := os.Mkdir(filepath.Join(config, "shijimi-editor"), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(config, "shijimi-editor", "languages.toml"), c.settings)
		cfg, err := settings.Load(root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, c.file)
		write(t, path, c.text)
		b, err := buffer.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		tab := desk.NewTab(b)
		tab.Speak(cfg.LanguageFor(path))
		if got := (indent{unit: tab.Buf.IndentUnit(), tab: tab.Buf.TabWidth()}); got != c.want {
			t.Errorf("%s: the indent is %+v, want %+v", c.name, got, c.want)
		}
	}
}

// The settings that are read again replace the ones before in a file that is open: what
// they no longer say is gone.
func TestIndentOfAnOpenFileFollowsTheSettings(t *testing.T) {
	language := func(unit string, width int) *settings.Language {
		l := settings.Language{
			Name: "x", LanguageID: "", FileTypes: nil, Globs: nil, Roots: nil, Servers: nil, ServersChosen: false, Formatter: nil, TabWidth: width, IndentUnit: unit,
		}
		return &l
	}
	for _, c := range []struct {
		name, text    string
		before, after *settings.Language
		unit          string
		tab           int
	}{
		{name: "a width for a unit", text: "a\n    b\n", before: language("    ", 4), after: language("", 2), unit: "  ", tab: 2},
		{name: "no unit in a file of tabs", text: "a\n\tb\n", before: language("  ", 2), after: language("", 4), unit: "\t", tab: 4},
		{name: "no unit of a tab in a file of spaces", text: "a\n  b\n", before: language("\t", 8), after: language("", 2), unit: "  ", tab: 2},
		{name: "no language", text: "a\n", before: language("  ", 2), after: nil, unit: "    ", tab: 4},
	} {
		path := filepath.Join(t.TempDir(), "a.x")
		write(t, path, c.text)
		b, err := buffer.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		tab := desk.NewTab(b)
		tab.Speak(c.before)
		tab.Speak(c.after)
		if unit, width := b.IndentUnit(), b.TabWidth(); unit != c.unit || width != c.tab {
			t.Errorf("%s: the indent is %q with tabs of %d, want %q with tabs of %d", c.name, unit, width, c.unit, c.tab)
		}
	}
}
