package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/i18n"
)

// New picks the UI language from ui-language, and English without it.
func TestNewSelectsTheConfiguredLanguage(t *testing.T) {
	t.Cleanup(func() { i18n.SetLang(i18n.Japanese) })
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	dir := t.TempDir()

	mustNew(dir, "")
	if i18n.Lang() != i18n.English {
		t.Fatalf("language without ui-language = %q, want en", i18n.Lang())
	}
	if got := i18n.T("app.toosmall"); got != "The window is too small" {
		t.Fatalf("app.toosmall = %q", got)
	}

	if err := os.MkdirAll(filepath.Join(cfg, "shijimi-editor"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "shijimi-editor", "config.toml"), []byte("ui-language = \"ja\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustNew(dir, "")
	if i18n.Lang() != i18n.Japanese {
		t.Fatalf("language with ui-language = ja is %q", i18n.Lang())
	}
	if got := i18n.T("app.toosmall"); got != "ウィンドウが小さすぎます" {
		t.Fatalf("app.toosmall = %q", got)
	}
	// A name of an operation stays in English.
	if got := i18n.T("cmd.quit"); got != "Quit" {
		t.Fatalf("cmd.quit = %q", got)
	}
}

// Menu labels and symbol kinds are looked up by key at draw time, so a key
// that is not in the table would show up as the key itself.
func TestTableDrivenLabelsResolve(t *testing.T) {
	newTestApp(t, "x\n")
	for _, l := range core.KeyTableLabels() {
		if i18n.T(l) == l {
			t.Errorf("the Space tree has no string for %q", l)
		}
	}
	for kind := 0; kind <= 27; kind++ {
		if name := tr(core.SymbolKindName(kind)); name == "" || strings.HasPrefix(name, "sym.") {
			t.Errorf("symbol kind %d has no name: %q", kind, name)
		}
	}
}

// Every label of the Space tree and of the `?` lists, and every entry of the
// command palette, is a name of an operation, so it stays in English in the
// Japanese screen (the table is internal/i18n/opnames.go).
func TestMenusShowOperationNames(t *testing.T) {
	a := newTestApp(t, "x\n")
	for _, l := range core.KeyTableLabels() {
		if !i18n.IsOperationName(l) {
			t.Errorf("%s is a label of the Space tree or of a `?` list, but not a name of an operation in internal/i18n/opnames.go", l)
		}
	}
	for _, c := range *inside(a).Commands {
		for _, m := range []core.Msg{c.Name, c.Key} {
			if m.Key != "" && !i18n.IsOperationName(m.Key) {
				t.Errorf("%s is shown in the command palette, but not a name of an operation in internal/i18n/opnames.go", m.Key)
			}
		}
	}
}

// :config-reload switches the language of the messages, while the command
// palette and the find box, which show names of operations, stay in English.
func TestConfigReloadSwitchesLanguage(t *testing.T) {
	t.Cleanup(func() { i18n.SetLang(i18n.Japanese) })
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
	last := func() string { return tr((*inside(a).Commands)[len(*inside(a).Commands)-1].Name) }
	if last() != "Quit" || tr(inside(a).Find.Input.Placeholder) != "Search" || i18n.T("app.toosmall") != "ウィンドウが小さすぎます" {
		t.Fatalf("ja: %q %q %q", last(), tr(inside(a).Find.Input.Placeholder), i18n.T("app.toosmall"))
	}
	write("ui-language = \"en\"\n")
	a.core.ExecCommand("config-reload")
	if last() != "Quit" || tr(inside(a).Find.Input.Placeholder) != "Search" || i18n.T("app.toosmall") != "The window is too small" {
		t.Fatalf("en after reload: %q %q %q", last(), tr(inside(a).Find.Input.Placeholder), i18n.T("app.toosmall"))
	}
}
