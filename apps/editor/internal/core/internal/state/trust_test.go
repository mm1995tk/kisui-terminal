package state

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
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
	if !a.trust.Restricted() || a.trust.Ask() == nil {
		t.Fatalf("restricted = %v, asked = %v", a.trust.Restricted(), a.trust.Ask() != nil)
	}
	if a.settings.Config.Editor.LineNumber != "absolute" {
		t.Fatal("the project settings were read")
	}
	if a.StatusOf().Restricted.IsZero() {
		t.Fatal("the status line does not say restricted mode")
	}
	pressKeys(a, "k") // the question has the keys
	if a.trust.Ask() == nil || a.trust.Ask().Sel != trust.ChoiceParent {
		t.Fatal("k did not move to the answer above")
	}
	pressKeys(a, "k", "enter")
	if a.trust.Restricted() || a.trust.Ask() != nil {
		t.Fatal("still restricted after Trust")
	}
	if a.settings.Config.Editor.LineNumber != "relative" {
		t.Fatal("the project settings were not read after Trust")
	}
	if !trust.IsTrusted(a.build().Config, dir) {
		t.Fatal("the answer was not kept")
	}
	if b := newCoreAt(dir, ""); b.trust.Restricted() || b.trust.Ask() != nil {
		t.Fatal("a trusted folder asks again")
	}
}

func TestDontTrustKeepsRestrictedModeAndAsksNextTime(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	a := newCoreAt(dir, "")
	pressKeys(a, "enter") // right away: Don't trust is picked at first
	if !a.trust.Restricted() || a.trust.Ask() != nil {
		t.Fatalf("restricted = %v, asked = %v", a.trust.Restricted(), a.trust.Ask() != nil)
	}
	// :config-reload keeps the project settings out too
	a.ExecCommand("config-reload")
	if a.settings.Config.Editor.LineNumber != "absolute" {
		t.Fatal("config-reload read the project settings")
	}
	if b := newCoreAt(dir, ""); b.trust.Ask() == nil {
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
	if !a.trust.Restricted() || a.trust.Ask() != nil || a.settings.Config.Editor.LineNumber != "absolute" {
		t.Fatalf("restricted = %v, asked = %v, line-number = %s", a.trust.Restricted(), a.trust.Ask() != nil, a.settings.Config.Editor.LineNumber)
	}
}

// Trusting a folder whose settings have a mistake keeps the mistake on the
// status line; good settings set the search's include and exclude.
func TestTrustShowsTheMistakeAndSetsTheSearch(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	os.WriteFile(filepath.Join(dir, ".shijimi-editor", "config.toml"), []byte("[search]\nexclude = [\"vendor/**\"]\n"), 0o644)
	a := newCoreAt(dir, "")
	pressKeys(a, "j", "enter")
	if got := a.search.In(search.FExclude).Value(); got != "vendor/**" {
		t.Fatalf("exclude = %q", got)
	}
	bad := projectWithConfig(t)
	os.WriteFile(filepath.Join(bad, ".shijimi-editor", "config.toml"), []byte("[editor\n"), 0o644)
	b := newCoreAt(bad, "")
	pressKeys(b, "j", "enter")
	if !b.status.Bad() || !strings.Contains(b.status.Msg().String(), "config.toml") {
		t.Fatalf("msg = %q, err = %v", b.status.Msg().String(), b.status.Bad())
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
	if a.trust.Restricted() || a.trust.Ask() != nil {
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
	if !a.trust.Restricted() || a.trust.Ask() == nil || a.settings.Config.Editor.LineNumber != "absolute" {
		t.Fatalf("restricted = %v, asked = %v, line-number = %s", a.trust.Restricted(), a.trust.Ask() != nil, a.settings.Config.Editor.LineNumber)
	}
	pressKeys(a, "j", "enter")
	if a.trust.Restricted() || a.settings.Config.Editor.LineNumber != "relative" {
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
	if a.trust.Ask() == nil {
		t.Fatal("not asked")
	}
	pressKeys(a, "esc")
	if !a.trust.Restricted() || a.StatusOf().Restricted.IsZero() {
		t.Fatal("Don't trust did not go into restricted mode")
	}
	if _, err := extcmd.Run(dir, nil, "git", "stash"); !errors.Is(err, extcmd.ErrRestricted) {
		t.Fatalf("git stash: err = %v", err)
	}
	a.ExecCommand("trust")
	pressKeys(a, "j", "enter")
	if !trust.IsTrusted(a.build().Config, dir) || a.trust.Restricted() {
		t.Fatal("not trusted")
	}
	a.ExecCommand("trust")
	if a.trust.Ask() != nil {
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
	if a.trust.Ask() == nil {
		t.Fatal("not asked")
	}
	// insert mode, as with a key bound to :trust in [keys.insert]
	a.editKeys.StartInsert()
	a.HandlePaste(keys.Paste{Content: "x"})
	if got := a.desk.CurText().Buf.Text(); got != "a\n" {
		t.Fatalf("buffer = %q", got)
	}
}

// What the status line says after an answer, and what is read again: the
// project's settings also give the search its globs.
func TestTrustAnswerOnTheStatusLine(t *testing.T) {
	open := func(settings string) *State {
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
	pressKeys(a, "j", "enter")
	if !dicttest.Is(a.status.Msg(), dict.Dict.TrustTrusted) || !strings.Contains(a.status.Msg().String(), a.root) || a.status.Bad() {
		t.Errorf("trusted: status %+v", a.status)
	}
	if got := a.search.In(search.FExclude).Value(); got != "*.log" {
		t.Errorf("the search excludes %q", got)
	}
	a.ExecCommand("trust")
	if !dicttest.Is(a.status.Msg(), dict.Dict.TrustAlready) || a.status.Bad() || a.trust.Ask() != nil {
		t.Errorf("trust again: status %+v", a.status)
	}

	// a mistake in the project's settings is not hidden by the answer
	a = open("[search]\nexclude = 1\n")
	pressKeys(a, "j", "enter")
	if !dicttest.Is(a.status.Msg(), dict.Dict.ConfigErrorReload) || !a.status.Bad() || a.trust.Restricted() {
		t.Errorf("with a mistake: status %+v", a.status)
	}

	// nor is an answer that could not be kept
	a = open("[search]\n")
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", file)
	pressKeys(a, "j", "enter")
	if !dicttest.Is(a.status.Msg(), dict.Dict.TrustErrorSave) || !a.status.Bad() || a.trust.Restricted() {
		t.Errorf("not kept: status %+v", a.status)
	}
}
