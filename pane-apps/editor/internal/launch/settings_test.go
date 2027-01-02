package launch_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/launch"
)

func opts() core.ConfigOptions {
	return core.ConfigOptions{Sections: []core.ConfigSection{launch.Section}, DirSuffix: "", NoProject: false}
}

// load is core.LoadConfig for a configuration that must be valid.
func load(root string) *launch.Settings {
	c, err := core.LoadConfig(root, opts())
	if err != nil {
		panic(err)
	}
	return launch.Of(c)
}

func TestUILanguageOption(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	if got := load(root).UILanguage; got != "en" {
		t.Fatalf("ui-language should default to en, got %q", got)
	}
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	write := func(s string) {
		os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte(s), 0o644)
	}
	write("ui-language = \"ja\"\n")
	if got := load(root).UILanguage; got != "ja" {
		t.Fatalf("ui-language = %q, want ja", got)
	}
	write("ui-language = \"fr\"\n")
	if c, err := core.LoadConfig(root, opts()); err == nil || launch.Of(c).UILanguage != "en" {
		t.Fatalf("an unsupported language is an error, got %q, %v", launch.Of(c).UILanguage, err)
	}
}

func TestUILanguageIsChecked(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte("ui-language = \"fr\"\n"), 0o644)
	if _, err := core.LoadConfig(root, opts()); err == nil {
		t.Fatal("an unsupported language must be an error")
	}
}

// The whole message is in the language that is set when it is printed, the
// type names too, not in the language of the moment Load ran.
func TestMessageIsInOneLanguage(t *testing.T) {
	t.Cleanup(func() { dict.SetLang(dict.Default) })
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte("[editor]\nwatch-files = \"yes\"\n"), 0o644)
	_, err := core.LoadConfig(root, opts())
	ce, ok := errors.AsType[*core.ConfigError](err)
	if !ok {
		t.Fatalf("err = %v", err)
	}
	dict.SetLang(dict.Ja)
	if got := err.Error(); !strings.Contains(got, "true か false で書いてください（今は 文字列 です）") {
		t.Fatalf("message = %q", got)
	}
	dict.SetLang(dict.En)
	if got := ce.Summary().String(); !strings.Contains(got, "must be true or false, but it is a string") {
		t.Fatalf("message = %q", got)
	}
}

// shj does not know the keys of kisui-terminal ([server], [gui]) any more:
// kisui-terminal does not read shj's files. They are keys nobody reads, a
// warning and not a stop.
func TestKisuiKeysAreWarnings(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir, _ := core.UserConfigDir(opts())
	os.MkdirAll(dir, 0o755)
	for _, c := range []string{"[server]\nidle_stop_days = 3\n", "[[gui.machines]]\nssh = \"dev-vm\"\n"} {
		os.WriteFile(filepath.Join(dir, "config.toml"), []byte(c), 0o644)
		cfg, err := core.LoadConfig(root, opts())
		if err != nil || len(cfg.Warnings) != 1 {
			t.Errorf("%q: err = %v, warnings = %v", c, err, cfg.Warnings)
		}
	}
}
