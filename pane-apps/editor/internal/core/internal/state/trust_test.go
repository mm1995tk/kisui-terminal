package state_test

import (
	"errors"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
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
	if !inside(a).Trust.Restricted() || inside(a).Trust.Ask() == nil {
		t.Fatalf("restricted = %v, asked = %v", inside(a).Trust.Restricted(), inside(a).Trust.Ask() != nil)
	}
	if inside(a).Cfg.Editor.LineNumber != "absolute" {
		t.Fatal("the project settings were read")
	}
	if a.StatusOf().Restricted.IsZero() {
		t.Fatal("the status line does not say restricted mode")
	}
	pressKeys(a, "k") // the question has the keys
	if inside(a).Trust.Ask() == nil || inside(a).Trust.Ask().Sel != trust.ChoiceParent {
		t.Fatal("k did not move to the answer above")
	}
	pressKeys(a, "k", "enter")
	if inside(a).Trust.Restricted() || inside(a).Trust.Ask() != nil {
		t.Fatal("still restricted after Trust")
	}
	if inside(a).Cfg.Editor.LineNumber != "relative" {
		t.Fatal("the project settings were not read after Trust")
	}
	if !trust.IsTrusted(testBuild().Config, dir) {
		t.Fatal("the answer was not kept")
	}
	if b := newCoreAt(dir, ""); inside(b).Trust.Restricted() || inside(b).Trust.Ask() != nil {
		t.Fatal("a trusted folder asks again")
	}
}

func TestDontTrustKeepsRestrictedModeAndAsksNextTime(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	a := newCoreAt(dir, "")
	pressKeys(a, "enter") // right away: Don't trust is picked at first
	if !inside(a).Trust.Restricted() || inside(a).Trust.Ask() != nil {
		t.Fatalf("restricted = %v, asked = %v", inside(a).Trust.Restricted(), inside(a).Trust.Ask() != nil)
	}
	// :config-reload keeps the project settings out too
	a.ExecCommand("config-reload")
	if inside(a).Cfg.Editor.LineNumber != "absolute" {
		t.Fatal("config-reload read the project settings")
	}
	if b := newCoreAt(dir, ""); inside(b).Trust.Ask() == nil {
		t.Fatal("not asked the next time")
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
	if !inside(a).Trust.Restricted() || inside(a).Trust.Ask() != nil || inside(a).Cfg.Editor.LineNumber != "absolute" {
		t.Fatalf("restricted = %v, asked = %v, line-number = %s", inside(a).Trust.Restricted(), inside(a).Trust.Ask() != nil, inside(a).Cfg.Editor.LineNumber)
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
	if inside(a).Trust.Restricted() || inside(a).Trust.Ask() != nil {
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
	if !inside(a).Trust.Restricted() || inside(a).Trust.Ask() == nil || inside(a).Cfg.Editor.LineNumber != "absolute" {
		t.Fatalf("restricted = %v, asked = %v, line-number = %s", inside(a).Trust.Restricted(), inside(a).Trust.Ask() != nil, inside(a).Cfg.Editor.LineNumber)
	}
	pressKeys(a, "j", "enter")
	if inside(a).Trust.Restricted() || inside(a).Cfg.Editor.LineNumber != "relative" {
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
	if inside(a).Trust.Ask() == nil {
		t.Fatal("not asked")
	}
	pressKeys(a, "esc")
	if !inside(a).Trust.Restricted() || a.StatusOf().Restricted.IsZero() {
		t.Fatal("Don't trust did not go into restricted mode")
	}
	if _, err := extcmd.Run(dir, nil, "git", "stash"); !errors.Is(err, extcmd.ErrRestricted) {
		t.Fatalf("git stash: err = %v", err)
	}
	a.ExecCommand("trust")
	pressKeys(a, "j", "enter")
	if !trust.IsTrusted(testBuild().Config, dir) || inside(a).Trust.Restricted() {
		t.Fatal("not trusted")
	}
	a.ExecCommand("trust")
	if inside(a).Trust.Ask() != nil {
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
	if inside(a).Trust.Ask() == nil {
		t.Fatal("not asked")
	}
	// insert mode, as with a key bound to :trust in [keys.insert]
	inside(a).EditKeys.StartInsert()
	a.HandlePaste(keys.Paste{Content: "x"})
	if got := a.Facts().Cur.Text().Buf.Text(); got != "a\n" {
		t.Fatalf("buffer = %q", got)
	}
}
