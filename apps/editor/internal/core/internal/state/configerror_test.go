package state

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// badProject makes a project whose config.toml has a mistake on line 2.
func badProject(t *testing.T) (dir, file string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir = t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
	file = filepath.Join(dir, ".shijimi-editor", "config.toml")
	if err := os.WriteFile(file, []byte("theme = \"github-dark\"\nsearch = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, file
}

func TestNewFailsOnConfigMistake(t *testing.T) {
	dir, file := badProject(t)
	testFront2 := testFront{
		left:        nil,
		c:           nil,
		w:           0,
		h:           0,
		side:        false,
		term:        false,
		resize:      false,
		clip:        "",
		reads:       nil,
		selCopied:   0,
		urls:        nil,
		exited:      false,
		termKeys:    nil,
		termRuns:    nil,
		termPasted:  nil,
		termFocused: false,
		termClosed:  false,
		termToggled: 0,
		inPane:      false,
		termShows:   "",
	}
	c, err := New(&testFront2, dir, "", testBuild())
	var ce *settings.Error
	if c != nil || !errors.As(err, &ce) || len(ce.Problems) != 1 {
		t.Fatalf("core = %v, err = %v", c, err)
	}
	if p := ce.Problems[0]; p.File != file || p.Line != 2 || p.Key != "search" {
		t.Fatalf("problem = %+v", p)
	}
}

func TestNewSingleFailsOnConfigMistake(t *testing.T) {
	dir, _ := badProject(t)
	if _, err := newSingleCore(filepath.Join(dir, "a.txt")); err == nil {
		t.Fatal("no error")
	}
}

// A running editor keeps its settings when :config-reload finds a mistake, and
// says where it is.
func TestConfigReloadKeepsSettingsOnMistake(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
	file := filepath.Join(dir, ".shijimi-editor", "config.toml")
	os.WriteFile(file, []byte("[editor]\nline-number = \"relative\"\n"), 0o644)
	a := newCoreAt(dir, "")
	if a.settings.Config.Editor.LineNumber != "relative" {
		t.Fatal("setup")
	}
	os.WriteFile(file, []byte("[editor]\nline-number = \"absolute\"\nfile-icons = 3\n"), 0o644)
	cfg := a.settings.Config
	a.ExecCommand("config-reload")
	if a.settings.Config != cfg {
		t.Fatal("the settings changed")
	}
	if !a.status.Bad() || !strings.Contains(a.status.Msg().String(), file+":3") || !strings.Contains(a.status.Msg().String(), "editor.file-icons") {
		t.Fatalf("msg = %q (err %v)", a.status.Msg(), a.status.Bad())
	}
}

// A key this version does not read does not stop the editor: it starts and
// says on the status line that the key was ignored.
func TestUnknownKeyWarnsAndStarts(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
	file := filepath.Join(dir, ".shijimi-editor", "config.toml")
	os.WriteFile(file, []byte("theme = \"github-dark\"\nfuture-key = 1\n"), 0o644)
	a := newCoreAt(dir, "")
	if len(a.settings.Config.Warnings) != 1 || !dicttest.In(a.status.Msg().String(), dict.Dict.ConfigWarningIgnored) || !a.status.Bad() {
		t.Fatalf("warnings = %+v, msg = %q", a.settings.Config.Warnings, a.status.Msg().String())
	}
	if _, err := newSingleCore(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
}
