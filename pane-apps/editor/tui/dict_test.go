package tui_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// New picks the UI language from ui-language, and English without it.
func TestNewSelectsTheConfiguredLanguage(t *testing.T) {
	t.Cleanup(func() { dict.SetLang(dict.Ja) })
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	dir := t.TempDir()

	mustNew(dir, "")
	if dict.Current() != dict.New(dict.En) {
		t.Fatalf("language without ui-language = %q, want en", dict.Current())
	}
	if got := dict.Current().WindowTooSmall(); got != "The window is too small" {
		t.Fatalf("app.toosmall = %q", got)
	}

	if err := os.MkdirAll(filepath.Join(cfg, "shijimi-editor"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "shijimi-editor", "config.toml"), []byte("ui-language = \"ja\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustNew(dir, "")
	if dict.Current() != dict.New(dict.Ja) {
		t.Fatalf("language with ui-language = ja is %q", dict.Current())
	}
	if got := dict.Current().WindowTooSmall(); got != "ウィンドウが小さすぎます" {
		t.Fatalf("app.toosmall = %q", got)
	}
	// A name of an operation stays in English.
	if got := dict.Current().CommandQuit(); got != "Quit" {
		t.Fatalf("cmd.quit = %q", got)
	}
}

// Every row of the Space tree and of the `?` lists has a label, and every kind of
// symbol a name.
func TestTableDrivenLabelsHaveText(t *testing.T) {
	newTestApp(t, "x\n")
	for i, l := range core.KeyTableLabels() {
		if l(dict.Current()) == "" {
			t.Errorf("label %d of the key tables is empty", i)
		}
	}
	for kind := 0; kind <= 27; kind++ {
		if core.SymbolKindName(kind).String() == "" {
			t.Errorf("symbol kind %d has no name", kind)
		}
	}
}

// Every label of the Space tree and of the `?` lists, and every entry of the
// command palette, is a name of an operation, so it stays in English in the
// Japanese screen (opNames in internal/dict/dict_test.go).
func TestMenusShowOperationNames(t *testing.T) {
	a := newTestApp(t, "x\n")
	for _, l := range core.KeyTableLabels() {
		if en, ja := l(dict.New(dict.En)), l(dict.New(dict.Ja)); en != ja {
			t.Errorf("%q is a label of the Space tree or of a `?` list, but it is %q in Japanese", en, ja)
		}
	}
	in := func(l dict.Lang, m core.Msg) string {
		dict.SetLang(l)
		return m.String()
	}
	defer dict.SetLang(dict.Default)
	for _, c := range *inside(a).Commands {
		for _, m := range []core.Msg{c.Name, c.Key} {
			if en, ja := in(dict.En, m), in(dict.Ja, m); en != ja {
				t.Errorf("%q is shown in the command palette, but it is %q in Japanese", en, ja)
			}
		}
	}
}

// :config-reload switches the language of the messages, while the command
// palette and the find box, which show names of operations, stay in English.
func TestConfigReloadSwitchesLanguage(t *testing.T) {
	t.Cleanup(func() { dict.SetLang(dict.Ja) })
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	dir := t.TempDir()
	write := func(s string) {
		if err := os.MkdirAll(filepath.Join(cfg, "shijimi-editor"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cfg, "shijimi-editor", "config.toml"), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("ui-language = \"ja\"\n")
	a := mustNew(dir, "")
	last := func() string { return (*inside(a).Commands)[len(*inside(a).Commands)-1].Name.String() }
	if last() != "Quit" || inside(a).Find.Input().Placeholder.String() != "Search" || dict.Current().WindowTooSmall() != "ウィンドウが小さすぎます" {
		t.Fatalf("ja: %q %q %q", last(), inside(a).Find.Input().Placeholder.String(), dict.Current().WindowTooSmall())
	}
	write("ui-language = \"en\"\n")
	a.core.ExecCommand("config-reload")
	if last() != "Quit" || inside(a).Find.Input().Placeholder.String() != "Search" || dict.Current().WindowTooSmall() != "The window is too small" {
		t.Fatalf("en after reload: %q %q %q", last(), inside(a).Find.Input().Placeholder.String(), dict.Current().WindowTooSmall())
	}
}
