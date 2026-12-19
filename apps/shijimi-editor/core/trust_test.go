package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/config"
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

func TestTrustCoversTheFolderAndItsSubfolders(t *testing.T) {
	untrusted(t)
	o := config.Options{}
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	os.Mkdir(sub, 0o755)
	if isTrusted(o, dir) {
		t.Fatal("trusted before it was trusted")
	}
	if err := trustFolder(o, dir); err != nil {
		t.Fatal(err)
	}
	if !isTrusted(o, dir) || !isTrusted(o, sub) {
		t.Fatal("the folder or its subfolder is not trusted")
	}
	if isTrusted(o, filepath.Dir(dir)) || isTrusted(o, dir+"x") {
		t.Fatal("a folder outside is trusted")
	}
	// a nightly build keeps a list of its own
	if isTrusted(config.Options{DirSuffix: "-nightly"}, dir) {
		t.Fatal("the nightly build shares the list")
	}
}

// A folder with project settings that is not trusted opens in restricted
// mode without them, and asks. Trusting it reads them.
func TestUntrustedFolderOpensRestrictedAndAsks(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	a := newCoreAt(dir, "")
	if !a.Restricted || a.TrustAsk == nil {
		t.Fatalf("restricted = %v, asked = %v", a.Restricted, a.TrustAsk != nil)
	}
	if a.Cfg.Editor.LineNumber != "absolute" {
		t.Fatal("the project settings were read")
	}
	if a.StatusOf().Restricted.IsZero() {
		t.Fatal("the status line does not say restricted mode")
	}
	keys(a, "j") // the question has the keys
	if a.TrustAsk == nil || a.TrustAsk.Sel != trustParent {
		t.Fatal("j did not move to the next answer")
	}
	keys(a, "k", "enter")
	if a.Restricted || a.TrustAsk != nil {
		t.Fatal("still restricted after Trust")
	}
	if a.Cfg.Editor.LineNumber != "relative" {
		t.Fatal("the project settings were not read after Trust")
	}
	if !isTrusted(a.build().Config, dir) {
		t.Fatal("the answer was not kept")
	}
	if b := newCoreAt(dir, ""); b.Restricted || b.TrustAsk != nil {
		t.Fatal("a trusted folder asks again")
	}
}

func TestDontTrustKeepsRestrictedModeAndAsksNextTime(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	a := newCoreAt(dir, "")
	keys(a, "esc")
	if !a.Restricted || a.TrustAsk != nil {
		t.Fatalf("restricted = %v, asked = %v", a.Restricted, a.TrustAsk != nil)
	}
	// :config-reload keeps the project settings out too
	a.ExecCommand("config-reload")
	if a.Cfg.Editor.LineNumber != "absolute" {
		t.Fatal("config-reload read the project settings")
	}
	if b := newCoreAt(dir, ""); b.TrustAsk == nil {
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
	keys(a, "j", "enter")
	if a.Restricted || !isTrusted(a.build().Config, filepath.Join(parent, "other")) {
		t.Fatal("the parent folder is not trusted")
	}
}

// A folder with nothing to restrict opens as it is, without asking.
func TestFolderWithNothingToRestrictDoesNotAsk(t *testing.T) {
	untrusted(t)
	a := newCoreAt(t.TempDir(), "")
	if a.Restricted || a.TrustAsk != nil {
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
	if !a.Restricted || a.TrustAsk != nil || a.Cfg.Editor.LineNumber != "absolute" {
		t.Fatalf("restricted = %v, asked = %v, line-number = %s", a.Restricted, a.TrustAsk != nil, a.Cfg.Editor.LineNumber)
	}
}

// gitRepo makes a repository whose own config has a filter and a diff driver
// that leave marker when they run, and a.txt that uses them and has a change.
func gitRepo(t *testing.T) (root, marker string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	root = t.TempDir()
	marker = filepath.Join(t.TempDir(), "ran")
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
	os.WriteFile(filepath.Join(root, ".gitattributes"), []byte("*.txt filter=Mark diff=mark\n"), 0o644)
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644)
	git("add", ".")
	git("commit", "-qm", "init")
	git("config", "filter.Mark.clean", "touch "+marker+"; cat")
	git("config", "filter.Mark.smudge", "touch "+marker+"; cat")
	git("config", "diff.mark.textconv", "touch "+marker+"; cat")
	git("config", "diff.mark.command", "touch "+marker+"; true")
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("b\n"), 0o644)
	return root, marker
}

// In restricted mode the git the editor runs uses none of the commands of the
// repository's config, and the git that changes the repository does not run.
func TestRestrictedGitRunsNoRepositoryCommand(t *testing.T) {
	untrusted(t)
	root, marker := gitRepo(t)
	if !needsTrust(root) {
		t.Fatal("a repository with a filter needs no trust")
	}
	restrict(root, restrictFull)
	defer restrict(root, restrictOff)
	for _, args := range [][]string{
		{"status", "--porcelain"},
		{"diff"},
		{"diff", "HEAD"},
		{"show", "HEAD"},
		{"log", "-p", "-1"},
	} {
		if _, err := run(root, nil, "git", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	projectFiles(root)
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a command in the repository's config ran")
	}
	for _, c := range [][]string{{"git", "checkout", "-q", "HEAD"}, {"git", "stash"}, {"git", "pull"}, {"git", "add", "."}, {"git", "-c", "x=y", "status"}, {"gh", "pr", "checkout", "1"}} {
		if _, err := run(root, nil, c[0], c[1:]...); !errors.Is(err, errRestricted) {
			t.Fatalf("%v: err = %v", c, err)
		}
	}
	// a subfolder of the folder is restricted too
	sub := filepath.Join(root, "sub")
	os.Mkdir(sub, 0o755)
	if _, err := run(sub, nil, "git", "stash"); !errors.Is(err, errRestricted) {
		t.Fatalf("subfolder: err = %v", err)
	}
	restrict(root, restrictOff)
	if _, err := run(root, nil, "git", "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the filter does not run outside restricted mode")
	}
}

// When the folder opened is a subfolder of a repository, the git the editor
// runs at the top of the repository is restricted too.
func TestRestrictedSubfolderRestrictsTheRepository(t *testing.T) {
	untrusted(t)
	root, marker := gitRepo(t)
	sub := filepath.Join(root, "sub")
	os.Mkdir(sub, 0o755)
	restrict(sub, restrictFull)
	defer restrict(sub, restrictOff)
	if r, ok := restrictionOf(root); !ok || !r.full {
		t.Fatal("the top of the repository is not restricted")
	}
	if _, err := run(root, nil, "git", "show", "HEAD:a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(root, nil, "git", "diff", "HEAD"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a command in the repository's config ran at the top")
	}
	if _, err := run(root, nil, "git", "stash"); !errors.Is(err, errRestricted) {
		t.Fatalf("top: err = %v", err)
	}
	// a folder outside the repository is not restricted
	if _, ok := restrictionOf(t.TempDir()); ok {
		t.Fatal("a folder outside the repository is restricted")
	}
}

// The top of a repository whose folder's name ends in a space is the folder
// itself.
func TestRepoTopKeepsTrailingSpaces(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	root := filepath.Join(t.TempDir(), "project ")
	os.Mkdir(root, 0o755)
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	sub := filepath.Join(root, "sub")
	os.Mkdir(sub, 0o755)
	if got, want := repoTop(sub), canonical(root); got != want {
		t.Fatalf("repoTop = %q, want %q", got, want)
	}
}

// What the user's own git config names is not a reason to ask.
func TestUserGitConfigNeedsNoTrust(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	global := filepath.Join(t.TempDir(), "gitconfig")
	os.WriteFile(global, []byte("[filter \"lfs\"]\n\tclean = git-lfs clean -- %f\n"), 0o644)
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	root := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if needsTrust(root) {
		t.Fatal("the user's own filter needs trust")
	}
	// what the repository's config includes counts as its own
	os.WriteFile(filepath.Join(root, ".git", "more"), []byte("[diff]\n\texternal = x\n"), 0o644)
	cmd = exec.Command("git", "config", "include.path", "more")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git config: %v %s", err, out)
	}
	if !needsTrust(root) {
		t.Fatal("an included diff.external needs no trust")
	}
}

// The question names the folder and its parent, and the answers are in order.
func TestTrustOverlay(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	a := newCoreAt(dir, "")
	ov := a.TrustOverlay()
	if len(ov.Items) != trustChoices || ov.Active != trustThis {
		t.Fatalf("items = %d, active = %d", len(ov.Items), ov.Active)
	}
	if got := ov.Lines[0].Spans[0].Text; got != dir {
		t.Fatalf("path = %q", got)
	}
	if !strings.Contains(a.text(ov.Items[trustParent].Label), filepath.Dir(dir)) {
		t.Fatalf("parent = %q", a.text(ov.Items[trustParent].Label))
	}
}

// The hooks of the repository do not run in restricted mode either, and a
// hook that git status can run is a reason to ask.
func TestRestrictedGitRunsNoHook(t *testing.T) {
	untrusted(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	for _, c := range []struct {
		name  string
		setup func(root, script string) [][]string
	}{
		{"hook", func(root, script string) [][]string {
			os.MkdirAll(filepath.Join(root, ".git", "hooks"), 0o755)
			os.Link(script, filepath.Join(root, ".git", "hooks", "post-index-change"))
			return nil
		}},
		{"worktree", func(root, script string) [][]string {
			os.MkdirAll(filepath.Join(root, ".git", "hooks"), 0o755)
			os.Link(script, filepath.Join(root, ".git", "hooks", "post-index-change"))
			return nil
		}},
		{"hooksPath", func(root, script string) [][]string {
			os.MkdirAll(filepath.Join(root, "h"), 0o755)
			os.Link(script, filepath.Join(root, "h", "post-index-change"))
			return [][]string{{"config", "core.hooksPath", "h"}}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			marker := filepath.Join(t.TempDir(), "ran")
			script := filepath.Join(t.TempDir(), "s")
			os.WriteFile(script, []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o755)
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
			git("commit", "-qm", "init", "--no-verify")
			for _, a := range c.setup(root, script) {
				git(a...)
			}
			if c.name == "worktree" {
				// a linked worktree of the repository shares its hooks
				wt := filepath.Join(t.TempDir(), "wt")
				git("worktree", "add", "-q", wt)
				root = wt
				os.Remove(marker) // adding it ran the hook
			}
			if !needsTrust(root) {
				t.Fatal("needs no trust")
			}
			restrict(root, restrictFull)
			defer restrict(root, restrictOff)
			// a newer modification time makes status refresh the index
			later := time.Now().Add(time.Hour)
			os.Chtimes(filepath.Join(root, "a.txt"), later, later)
			if _, err := run(root, nil, "git", "status", "--porcelain"); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(marker); err == nil {
				t.Fatal("the repository's command ran")
			}
		})
	}
}

// A path that the list cannot hold as one line is not written.
func TestTrustRefusesALineBreak(t *testing.T) {
	untrusted(t)
	o := config.Options{}
	dir := filepath.Join(t.TempDir(), "p\n"+t.TempDir())
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Skip(err)
	}
	if err := trustFolder(o, dir); err == nil {
		t.Fatal("a path with a line break was written")
	}
	if len(trustedFolders(o)) != 0 {
		t.Fatal("something was trusted")
	}
}

// Trusting a folder whose settings have a mistake keeps the mistake on the
// status line; good settings set the search's include and exclude.
func TestTrustShowsTheMistakeAndSetsTheSearch(t *testing.T) {
	untrusted(t)
	dir := projectWithConfig(t)
	os.WriteFile(filepath.Join(dir, ".shijimi-editor", "config.toml"), []byte("[search]\nexclude = [\"vendor/**\"]\n"), 0o644)
	a := newCoreAt(dir, "")
	keys(a, "enter")
	if got := a.Search.In[FExclude].Value(); got != "vendor/**" {
		t.Fatalf("exclude = %q", got)
	}
	bad := projectWithConfig(t)
	os.WriteFile(filepath.Join(bad, ".shijimi-editor", "config.toml"), []byte("[editor\n"), 0o644)
	b := newCoreAt(bad, "")
	keys(b, "enter")
	if !b.MsgErr || !strings.Contains(b.text(b.Msg), "config.toml") {
		t.Fatalf("msg = %q, err = %v", b.text(b.Msg), b.MsgErr)
	}
}

// A folder whose name ends with a space is trusted as itself, not as the
// folder without the space.
func TestTrustKeepsSpacesInThePath(t *testing.T) {
	untrusted(t)
	o := config.Options{}
	parent := t.TempDir()
	dir := filepath.Join(parent, "p ")
	os.Mkdir(dir, 0o755)
	os.Mkdir(filepath.Join(parent, "p"), 0o755)
	if err := trustFolder(o, dir); err != nil {
		t.Fatal(err)
	}
	if !isTrusted(o, dir) || isTrusted(o, filepath.Join(parent, "p")) {
		t.Fatal("the path did not keep its space")
	}
}

// In restricted mode a repository that lacks objects does not fetch them from
// its remote, whatever its config says.
func TestRestrictedGitFetchesNothing(t *testing.T) {
	untrusted(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	git := func(dir string, a ...string) {
		t.Helper()
		cmd := exec.Command("git", a...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
	server := t.TempDir()
	git(server, "init", "-q")
	git(server, "config", "user.email", "t@example.com")
	git(server, "config", "user.name", "t")
	git(server, "config", "uploadpack.allowFilter", "true")
	os.WriteFile(filepath.Join(server, "a.txt"), []byte("a\n"), 0o644)
	git(server, "add", ".")
	git(server, "commit", "-qm", "init")
	parent := t.TempDir()
	git(parent, "clone", "-q", "--no-checkout", "--filter=blob:none", "file://"+server, "c")
	root := filepath.Join(parent, "c")
	marker := filepath.Join(t.TempDir(), "ran")
	if !needsTrust(root) {
		t.Fatal("a partial clone does not ask")
	}
	git(root, "config", "remote.origin.uploadpack", "touch "+marker+"; git-upload-pack")
	git(root, "config", "protocol.file.allow", "always")
	restrict(root, restrictFull)
	defer restrict(root, restrictOff)
	run(root, nil, "git", "show", "HEAD:a.txt")
	run(root, nil, "git", "diff", "HEAD", "--", "a.txt")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the remote was asked for the objects")
	}
	restrict(root, restrictOff)
	if _, err := run(root, nil, "git", "show", "HEAD:a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the objects are not fetched outside restricted mode")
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
	if a.Restricted || a.TrustAsk != nil {
		t.Fatal("asked for a folder with nothing to restrict")
	}
	// what the check did not see: a hook put there after it looked
	marker := filepath.Join(t.TempDir(), "ran")
	os.MkdirAll(filepath.Join(root, ".git", "hooks"), 0o755)
	os.WriteFile(filepath.Join(root, ".git", "hooks", "post-index-change"), []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o755)
	later := time.Now().Add(time.Hour)
	os.Chtimes(filepath.Join(root, "a.txt"), later, later)
	if _, err := run(root, nil, "git", "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the hook ran in a folder that is not trusted")
	}
	for _, c := range [][]string{{"git", "stash", "list"}, {"git", "pull", "--ff-only"}, {"git", "fetch", "origin"}, {"gh", "pr", "checkout", "1"}} {
		if _, err := run(root, nil, c[0], c[1:]...); !errors.Is(err, errRestricted) {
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
	if !a.Restricted || a.TrustAsk == nil || a.Cfg.Editor.LineNumber != "absolute" {
		t.Fatalf("restricted = %v, asked = %v, line-number = %s", a.Restricted, a.TrustAsk != nil, a.Cfg.Editor.LineNumber)
	}
	keys(a, "enter")
	if a.Restricted || a.Cfg.Editor.LineNumber != "relative" {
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
	if a.TrustAsk == nil {
		t.Fatal("not asked")
	}
	keys(a, "esc")
	if !a.Restricted || a.StatusOf().Restricted.IsZero() {
		t.Fatal("Don't trust did not go into restricted mode")
	}
	if _, err := run(dir, nil, "git", "stash"); !errors.Is(err, errRestricted) {
		t.Fatalf("git stash: err = %v", err)
	}
	a.ExecCommand("trust")
	keys(a, "enter")
	if !isTrusted(a.build().Config, dir) || a.Restricted {
		t.Fatal("not trusted")
	}
	a.ExecCommand("trust")
	if a.TrustAsk != nil {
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
	if a.TrustAsk == nil {
		t.Fatal("not asked")
	}
	// insert mode, as with a key bound to :trust in [keys.insert]
	q := a.TrustAsk
	a.TrustAsk = nil
	keys(a, "i")
	a.TrustAsk = q
	a.HandlePaste(Paste{Content: "x"})
	if got := a.CurText().Buf.Text(); got != "a\n" {
		t.Fatalf("buffer = %q", got)
	}
}

// A filter that the repository's config gains after the folder opened is
// turned off too.
func TestRestrictedGitTurnsOffANewFilter(t *testing.T) {
	untrusted(t)
	root, marker := gitRepo(t)
	git := func(a ...string) {
		t.Helper()
		cmd := exec.Command("git", a...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
	// the filter of gitRepo under another name, after restrict
	git("config", "--unset", "filter.Mark.clean")
	git("config", "--unset", "filter.Mark.smudge")
	os.WriteFile(filepath.Join(root, ".gitattributes"), []byte("*.txt filter=New\n"), 0o644)
	restrict(root, restrictGuard)
	defer restrict(root, restrictOff)
	git("config", "filter.New.clean", "touch "+marker+"; cat")
	if _, err := run(root, nil, "git", "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the new filter ran")
	}
}

// The git that reads does not look into a submodule: its settings are not the
// folder's, so the restriction cannot turn them off. This holds even when the
// folder's settings say to look (submodule.<name>.ignore).
func TestRestrictedGitSkipsSubmodules(t *testing.T) {
	untrusted(t)
	sub, _ := gitRepo(t)
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "ran")
	git := func(dir string, a ...string) {
		t.Helper()
		cmd := exec.Command("git", a...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
	git(root, "init", "-q")
	git(root, "config", "user.email", "t@example.com")
	git(root, "config", "user.name", "t")
	git(root, "-c", "protocol.file.allow=always", "submodule", "add", "-q", sub, "sub")
	git(root, "commit", "-qm", "sub")
	git(root, "config", "submodule.sub.ignore", "none")
	git(filepath.Join(root, "sub"), "config", "filter.Mark.clean", "touch "+marker+"; cat")
	git(filepath.Join(root, "sub"), "config", "diff.mark.textconv", "touch "+marker+"; cat")
	os.WriteFile(filepath.Join(root, "sub", "a.txt"), []byte("b\n"), 0o644)
	restrict(root, restrictGuard)
	defer restrict(root, restrictOff)
	for _, args := range [][]string{{"status", "--porcelain"}, {"diff", "--submodule=diff"}, {"diff", "--stat"}} {
		if _, err := run(root, nil, "git", args...); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Fatalf("git %v ran the submodule's settings", args)
		}
	}
	restrict(root, restrictOff)
	if _, err := run(root, nil, "git", "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the submodule's filter does not run without the restriction")
	}
}

// A command that talking to a remote runs, named in the repository's config,
// or a hook of the repository's own, is a reason to ask.
func TestRemoteCommandsAndHooksNeedTrust(t *testing.T) {
	untrusted(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	for _, kv := range [][2]string{
		{"core.sshCommand", "true"},
		{"core.gitProxy", "true"},
		{"core.askPass", "true"},
		{"credential.helper", "true"},
		{"credential.https://example.com.helper", "true"},
		{"remote.origin.uploadpack", "true"},
		{"remote.origin.vcs", "x"},
		{"url.ext::true.insteadOf", "https://example.com/"},
		{"protocol.ext.allow", "always"},
		{"core.alternateRefsCommand", "true"},
	} {
		root := t.TempDir()
		for _, a := range [][]string{{"init", "-q"}, {"config", kv[0], kv[1]}} {
			cmd := exec.Command("git", a...)
			cmd.Dir = root
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v %s", a, err, out)
			}
		}
		if !needsTrust(root) {
			t.Errorf("%s does not ask", kv[0])
		}
	}
	root := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if needsTrust(root) {
		t.Fatal("the sample hooks ask")
	}
	os.WriteFile(filepath.Join(root, ".git", "hooks", "reference-transaction"), []byte("#!/bin/sh\n"), 0o755)
	if !needsTrust(root) {
		t.Fatal("a hook does not ask")
	}
}

// In a folder that is not trusted, asked or not, git fetch does not run, so
// the repository's hook does not run with it; in a trusted folder it runs.
func TestUntrustedFolderDoesNotFetch(t *testing.T) {
	untrusted(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	git := func(dir string, a ...string) {
		t.Helper()
		cmd := exec.Command("git", a...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
	server := t.TempDir()
	git(server, "init", "-q", "-b", "main")
	git(server, "config", "user.email", "t@example.com")
	git(server, "config", "user.name", "t")
	os.WriteFile(filepath.Join(server, "a.txt"), []byte("a\n"), 0o644)
	git(server, "add", ".")
	git(server, "commit", "-qm", "init")
	parent := t.TempDir()
	git(parent, "clone", "-q", "file://"+server, "c")
	root := filepath.Join(parent, "c")
	git(server, "commit", "-q", "--allow-empty", "-m", "second")
	marker := filepath.Join(t.TempDir(), "ran")
	hook := filepath.Join(root, ".git", "hooks", "reference-transaction")
	os.WriteFile(hook, []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o755)
	for _, mode := range []restrictMode{restrictGuard, restrictFull} {
		restrict(root, mode)
		if _, err := run(root, nil, "git", "fetch", "--quiet", "origin", "refs/heads/main:refs/remotes/origin/y"); !errors.Is(err, errRestricted) {
			t.Fatalf("mode %d: err = %v", mode, err)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Fatalf("mode %d: the repository's hook ran", mode)
		}
		if _, err := run(root, nil, "git", "rev-parse", "--verify", "-q", "refs/remotes/origin/y"); err == nil {
			t.Fatalf("mode %d: fetched", mode)
		}
	}
	restrict(root, restrictOff)
	if _, err := run(root, nil, "git", "fetch", "--quiet", "origin", "refs/heads/main:refs/remotes/origin/x"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the hook does not run on a fetch")
	}
}
