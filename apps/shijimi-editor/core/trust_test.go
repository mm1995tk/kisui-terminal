package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/extcmd"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/trust"
)

// untrusted gives the test a state directory with no trusted folders.
func untrusted(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
}

// projectWithConfig is a folder whose project settings make line numbers
// relative (the default is absolute).
func projectWithConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
	if err := os.WriteFile(filepath.Join(dir, ".shijimi-editor", "config.toml"), []byte("[editor]\nline-number = \"relative\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A folder with project settings that is not trusted opens in restricted
// mode without them, and asks. Trusting it reads them.
func TestUntrustedFolderOpensRestrictedAndAsks(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	a := newCoreAt(dir, "")
	if !a.Trust.Restricted || a.Trust.Ask == nil {
		t.Fatalf("restricted = %v, asked = %v", a.Trust.Restricted, a.Trust.Ask != nil)
	}
	if a.Cfg.Editor.LineNumber != "absolute" {
		t.Fatal("the project settings were read")
	}
	if a.StatusOf().Restricted.IsZero() {
		t.Fatal("the status line does not say restricted mode")
	}
	pressKeys(a, "j") // the question has the keys
	if a.Trust.Ask == nil || a.Trust.Ask.Sel != trust.ChoiceParent {
		t.Fatal("j did not move to the next answer")
	}
	pressKeys(a, "k", "enter")
	if a.Trust.Restricted || a.Trust.Ask != nil {
		t.Fatal("still restricted after Trust")
	}
	if a.Cfg.Editor.LineNumber != "relative" {
		t.Fatal("the project settings were not read after Trust")
	}
	if !trust.IsTrusted(a.build().Config, dir) {
		t.Fatal("the answer was not kept")
	}
	if b := newCoreAt(dir, ""); b.Trust.Restricted || b.Trust.Ask != nil {
		t.Fatal("a trusted folder asks again")
	}
}

func TestDontTrustKeepsRestrictedModeAndAsksNextTime(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	a := newCoreAt(dir, "")
	pressKeys(a, "esc")
	if !a.Trust.Restricted || a.Trust.Ask != nil {
		t.Fatalf("restricted = %v, asked = %v", a.Trust.Restricted, a.Trust.Ask != nil)
	}
	// :config-reload keeps the project settings out too
	a.ExecCommand("config-reload")
	if a.Cfg.Editor.LineNumber != "absolute" {
		t.Fatal("config-reload read the project settings")
	}
	if b := newCoreAt(dir, ""); b.Trust.Ask == nil {
		t.Fatal("not asked the next time")
	}
}

func TestTrustParentFolder(t *testing.T) {
	untrusted(t)
	parent := t.TempDir()
	dir := filepath.Join(parent, "p")
	os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(dir, ".shijimi-editor", "config.toml"), []byte("[editor]\nline-number = \"relative\"\n"), 0o644)
	a := newCoreAt(dir, "")
	pressKeys(a, "j", "enter")
	if a.Trust.Restricted || !trust.IsTrusted(a.build().Config, filepath.Join(parent, "other")) {
		t.Fatal("the parent folder is not trusted")
	}
}

// A folder with nothing to restrict opens as it is, without asking.
func TestFolderWithNothingToRestrictDoesNotAsk(t *testing.T) {
	untrusted(t)
	a := newCoreAt(t.TempDir(), "")
	if a.Trust.Restricted || a.Trust.Ask != nil {
		t.Fatal("asked for a folder with nothing to restrict")
	}
}

// Single-file mode does not ask: an untrusted folder opens restricted.
func TestSingleFileModeDoesNotAsk(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	a, err := newSingleCore(filepath.Join(dir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if !a.Trust.Restricted || a.Trust.Ask != nil || a.Cfg.Editor.LineNumber != "absolute" {
		t.Fatalf("restricted = %v, asked = %v, line-number = %s", a.Trust.Restricted, a.Trust.Ask != nil, a.Cfg.Editor.LineNumber)
	}
}

// Trusting a folder whose settings have a mistake keeps the mistake on the
// status line; good settings set the search's include and exclude.
func TestTrustShowsTheMistakeAndSetsTheSearch(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	os.WriteFile(filepath.Join(dir, ".shijimi-editor", "config.toml"), []byte("[search]\nexclude = [\"vendor/**\"]\n"), 0o644)
	a := newCoreAt(dir, "")
	pressKeys(a, "enter")
	if got := a.Search.In[FExclude].Value(); got != "vendor/**" {
		t.Fatalf("exclude = %q", got)
	}
	bad := projectWithConfig(t)
	os.WriteFile(filepath.Join(bad, ".shijimi-editor", "config.toml"), []byte("[editor\n"), 0o644)
	b := newCoreAt(bad, "")
	pressKeys(b, "enter")
	if !b.Status.Err || !strings.Contains(b.text(b.Status.Msg), "config.toml") {
		t.Fatalf("msg = %q, err = %v", b.text(b.Status.Msg), b.Status.Err)
	}
}

// A folder that is not trusted and opened without asking still reads with the
// restriction, so what was not found does not run; no other git runs until it
// is trusted.
func TestUntrustedFolderIsGuarded(t *testing.T) {
	untrusted(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	root := t.TempDir()
	git := func(a ...string) {
		t.Helper()
		cmd := exec.Command("git", a...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
	git("init", "-q")
	git("config", "user.email", "t@example.com")
	git("config", "user.name", "t")
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644)
	git("add", ".")
	git("commit", "-qm", "init")
	a := newCoreAt(root, "")
	defer a.Close()
	if a.Trust.Restricted || a.Trust.Ask != nil {
		t.Fatal("asked for a folder with nothing to restrict")
	}
	// what the check did not see: a hook put there after it looked
	marker := filepath.Join(t.TempDir(), "ran")
	os.MkdirAll(filepath.Join(root, ".git", "hooks"), 0o755)
	os.WriteFile(filepath.Join(root, ".git", "hooks", "post-index-change"), []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o755)
	later := time.Now().Add(time.Hour)
	os.Chtimes(filepath.Join(root, "a.txt"), later, later)
	if _, err := extcmd.Run(root, nil, "git", "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the hook ran in a folder that is not trusted")
	}
	for _, c := range [][]string{{"git", "stash", "list"}, {"git", "pull", "--ff-only"}, {"git", "fetch", "origin"}, {"gh", "pr", "checkout", "1"}} {
		if _, err := extcmd.Run(root, nil, c[0], c[1:]...); !errors.Is(err, extcmd.ErrRestricted) {
			t.Fatalf("%v: err = %v", c, err)
		}
	}
}

// Project settings made after a folder that is not trusted opened are not read
// by :config-reload: it asks first.
func TestConfigReloadAsksForNewProjectSettings(t *testing.T) {
	untrusted(t)
	dir := t.TempDir()
	a := newCoreAt(dir, "")
	defer a.Close()
	os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(dir, ".shijimi-editor", "config.toml"), []byte("[editor]\nline-number = \"relative\"\n"), 0o644)
	a.ExecCommand("config-reload")
	if !a.Trust.Restricted || a.Trust.Ask == nil || a.Cfg.Editor.LineNumber != "absolute" {
		t.Fatalf("restricted = %v, asked = %v, line-number = %s", a.Trust.Restricted, a.Trust.Ask != nil, a.Cfg.Editor.LineNumber)
	}
	pressKeys(a, "enter")
	if a.Trust.Restricted || a.Cfg.Editor.LineNumber != "relative" {
		t.Fatal("the settings were not read after Trust")
	}
}

// :trust asks for a folder that opened without asking.
func TestTrustCommandAsks(t *testing.T) {
	untrusted(t)
	dir := t.TempDir()
	a := newCoreAt(dir, "")
	defer a.Close()
	a.ExecCommand("trust")
	if a.Trust.Ask == nil {
		t.Fatal("not asked")
	}
	pressKeys(a, "esc")
	if !a.Trust.Restricted || a.StatusOf().Restricted.IsZero() {
		t.Fatal("Don't trust did not go into restricted mode")
	}
	if _, err := extcmd.Run(dir, nil, "git", "stash"); !errors.Is(err, extcmd.ErrRestricted) {
		t.Fatalf("git stash: err = %v", err)
	}
	a.ExecCommand("trust")
	pressKeys(a, "enter")
	if !trust.IsTrusted(a.build().Config, dir) || a.Trust.Restricted {
		t.Fatal("not trusted")
	}
	a.ExecCommand("trust")
	if a.Trust.Ask != nil {
		t.Fatal("asked for a trusted folder")
	}
}

// A paste while the question is open changes nothing behind it.
func TestPasteWhileAskedDoesNothing(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644)
	a := newCoreAt(dir, filepath.Join(dir, "a.txt"))
	defer a.Close()
	if a.Trust.Ask == nil {
		t.Fatal("not asked")
	}
	// insert mode, as with a key bound to :trust in [keys.insert]
	q := a.Trust.Ask
	a.Trust.Ask = nil
	pressKeys(a, "i")
	a.Trust.Ask = q
	a.HandlePaste(keys.Paste{Content: "x"})
	if got := a.CurText().Buf.Text(); got != "a\n" {
		t.Fatalf("buffer = %q", got)
	}
}

// What the status line says after an answer, and what is read again: the
// project's settings also give the search its globs.
func TestTrustAnswerOnTheStatusLine(t *testing.T) {
	open := func(settings string) *Core {
		t.Helper()
		untrusted(t)
		dir := projectWithConfig(t)
		if err := os.WriteFile(filepath.Join(dir, ".shijimi-editor", "config.toml"), []byte(settings), 0o644); err != nil {
			t.Fatal(err)
		}
		a := newCoreAt(dir, "")
		t.Cleanup(a.Close)
		return a
	}
	a := open("[search]\nexclude = [\"*.log\"]\n")
	pressKeys(a, "enter")
	if a.Status.Msg.Key != "trust.trusted" || a.Status.Msg.Args[0] != a.Root || a.Status.Err {
		t.Errorf("trusted: status %+v", a.Status)
	}
	if got := a.Search.In[FExclude].Value(); got != "*.log" {
		t.Errorf("the search excludes %q", got)
	}
	a.ExecCommand("trust")
	if a.Status.Msg.Key != "trust.already" || a.Status.Err || a.Trust.Ask != nil {
		t.Errorf("trust again: status %+v", a.Status)
	}

	// a mistake in the project's settings is not hidden by the answer
	a = open("[search]\nexclude = 1\n")
	pressKeys(a, "enter")
	if a.Status.Msg.Key != "config.err.reload" || !a.Status.Err || a.Trust.Restricted {
		t.Errorf("with a mistake: status %+v", a.Status)
	}

	// nor is an answer that could not be kept
	a = open("[search]\n")
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", file)
	pressKeys(a, "enter")
	if a.Status.Msg.Key != "trust.err.save" || !a.Status.Err || a.Trust.Restricted {
		t.Errorf("not kept: status %+v", a.Status)
	}
}
