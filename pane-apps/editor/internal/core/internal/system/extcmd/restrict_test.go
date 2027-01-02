package extcmd_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
)

// needGit skips the test where there is no git, and keeps the settings of the
// person who runs it out of it.
func needGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// gitInit makes a repository in dir that commits can be made in.
func gitInit(t *testing.T, dir string, args ...string) {
	t.Helper()
	gitIn(t, dir, append([]string{"init", "-q"}, args...)...)
	gitIn(t, dir, "config", "user.email", "t@example.com")
	gitIn(t, dir, "config", "user.name", "t")
}

// When the folder opened is in a repository whose folder's name ends in a
// space, it is that folder that is restricted with it, not the one without
// the space.
func TestTopOfARepositoryKeepsTrailingSpaces(t *testing.T) {
	needGit(t)
	parent := t.TempDir()
	root := filepath.Join(parent, "project ")
	sub := filepath.Join(root, "sub")
	other := filepath.Join(parent, "project")
	os.MkdirAll(sub, 0o755)
	os.Mkdir(other, 0o755)
	gitIn(t, root, "init", "-q")
	extcmd.Restrict(sub, extcmd.Full)
	defer extcmd.Restrict(sub, extcmd.Off)
	if got := extcmd.ModeAt(root); got != extcmd.Full {
		t.Errorf("the top of the repository: mode %d, want %d", got, extcmd.Full)
	}
	if got := extcmd.ModeAt(other); got != extcmd.Off {
		t.Errorf("the folder without the space: mode %d, want %d", got, extcmd.Off)
	}
}

// gitRepo makes a repository whose own config has a filter and a diff driver
// that leave marker when they run, and a.txt that uses them and has a change.
func gitRepo(t *testing.T) (root, marker string) {
	t.Helper()
	needGit(t)
	root = t.TempDir()
	marker = filepath.Join(t.TempDir(), "ran")
	gitInit(t, root)
	os.WriteFile(filepath.Join(root, ".gitattributes"), []byte("*.txt filter=Mark diff=mark\n"), 0o644)
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644)
	gitIn(t, root, "add", ".")
	gitIn(t, root, "commit", "-qm", "init")
	gitIn(t, root, "config", "filter.Mark.clean", "touch "+marker+"; cat")
	gitIn(t, root, "config", "filter.Mark.smudge", "touch "+marker+"; cat")
	gitIn(t, root, "config", "diff.mark.textconv", "touch "+marker+"; cat")
	gitIn(t, root, "config", "diff.mark.command", "touch "+marker+"; true")
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("b\n"), 0o644)
	return root, marker
}

// In restricted mode the git the editor runs uses none of the commands of the
// repository's config, and the git that changes the repository does not run.
func TestRestrictedGitRunsNoRepositoryCommand(t *testing.T) {
	root, marker := gitRepo(t)
	if !extcmd.NeedTrust(root) {
		t.Fatal("a repository with a filter needs no trust")
	}
	extcmd.Restrict(root, extcmd.Full)
	defer extcmd.Restrict(root, extcmd.Off)
	for _, args := range [][]string{
		{"status", "--porcelain"},
		{"diff"},
		{"diff", "HEAD"},
		{"show", "HEAD"},
		{"log", "-p", "-1"},
		{"ls-files", "-z", "--cached", "--others", "--exclude-standard"},
	} {
		if _, err := extcmd.Run(root, nil, "git", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a command in the repository's config ran")
	}
	for _, c := range [][]string{{"git", "checkout", "-q", "HEAD"}, {"git", "stash"}, {"git", "pull"}, {"git", "add", "."}, {"git", "-c", "x=y", "status"}, {"gh", "pr", "checkout", "1"}} {
		if _, err := extcmd.Run(root, nil, c[0], c[1:]...); !errors.Is(err, extcmd.ErrRestricted) {
			t.Fatalf("%v: err = %v", c, err)
		}
	}
	// a subfolder of the folder is restricted too
	sub := filepath.Join(root, "sub")
	os.Mkdir(sub, 0o755)
	if _, err := extcmd.Run(sub, nil, "git", "stash"); !errors.Is(err, extcmd.ErrRestricted) {
		t.Fatalf("subfolder: err = %v", err)
	}
	extcmd.Restrict(root, extcmd.Off)
	if _, err := extcmd.Run(root, nil, "git", "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the filter does not run outside restricted mode")
	}
}

// When the folder opened is a subfolder of a repository, the git the editor
// runs at the top of the repository is restricted too.
func TestRestrictedSubfolderRestrictsTheRepository(t *testing.T) {
	root, marker := gitRepo(t)
	sub := filepath.Join(root, "sub")
	os.Mkdir(sub, 0o755)
	extcmd.Restrict(sub, extcmd.Full)
	defer extcmd.Restrict(sub, extcmd.Off)
	if extcmd.ModeAt(root) != extcmd.Full {
		t.Fatal("the top of the repository is not restricted")
	}
	if _, err := extcmd.Run(root, nil, "git", "show", "HEAD:a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := extcmd.Run(root, nil, "git", "diff", "HEAD"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a command in the repository's config ran at the top")
	}
	if _, err := extcmd.Run(root, nil, "git", "stash"); !errors.Is(err, extcmd.ErrRestricted) {
		t.Fatalf("top: err = %v", err)
	}
	// a folder outside the repository is not restricted
	if extcmd.ModeAt(t.TempDir()) != extcmd.Off {
		t.Fatal("a folder outside the repository is restricted")
	}
}

// What the user's own git config names is not a reason to ask.
func TestUserGitConfigNeedsNoTrust(t *testing.T) {
	needGit(t)
	global := filepath.Join(t.TempDir(), "gitconfig")
	os.WriteFile(global, []byte("[filter \"lfs\"]\n\tclean = git-lfs clean -- %f\n"), 0o644)
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	root := t.TempDir()
	gitIn(t, root, "init", "-q")
	if extcmd.NeedTrust(root) {
		t.Fatal("the user's own filter needs trust")
	}
	// what the repository's config includes counts as its own
	os.WriteFile(filepath.Join(root, ".git", "more"), []byte("[diff]\n\texternal = x\n"), 0o644)
	gitIn(t, root, "config", "include.path", "more")
	if !extcmd.NeedTrust(root) {
		t.Fatal("an included diff.external needs no trust")
	}
}

// The hooks of the repository do not run in restricted mode either, and a
// hook that git status can run is a reason to ask.
func TestRestrictedGitRunsNoHook(t *testing.T) {
	needGit(t)
	for _, c := range []struct {
		name  string
		setup func(root, script string) [][]string
	}{
		{name: "hook", setup: func(root, script string) [][]string {
			os.MkdirAll(filepath.Join(root, ".git", "hooks"), 0o755)
			os.Link(script, filepath.Join(root, ".git", "hooks", "post-index-change"))
			return nil
		}},
		{name: "worktree", setup: func(root, script string) [][]string {
			os.MkdirAll(filepath.Join(root, ".git", "hooks"), 0o755)
			os.Link(script, filepath.Join(root, ".git", "hooks", "post-index-change"))
			return nil
		}},
		{name: "hooksPath", setup: func(root, script string) [][]string {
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
			gitInit(t, root)
			os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644)
			gitIn(t, root, "add", ".")
			gitIn(t, root, "commit", "-qm", "init", "--no-verify")
			for _, a := range c.setup(root, script) {
				gitIn(t, root, a...)
			}
			if c.name == "worktree" {
				// a linked worktree of the repository shares its hooks
				wt := filepath.Join(t.TempDir(), "wt")
				gitIn(t, root, "worktree", "add", "-q", wt)
				root = wt
				os.Remove(marker) // adding it ran the hook
			}
			if !extcmd.NeedTrust(root) {
				t.Fatal("needs no trust")
			}
			extcmd.Restrict(root, extcmd.Full)
			defer extcmd.Restrict(root, extcmd.Off)
			// a newer modification time makes status refresh the index
			later := time.Now().Add(time.Hour)
			os.Chtimes(filepath.Join(root, "a.txt"), later, later)
			if _, err := extcmd.Run(root, nil, "git", "status", "--porcelain"); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(marker); err == nil {
				t.Fatal("the repository's command ran")
			}
		})
	}
}

// In restricted mode a repository that lacks objects does not fetch them from
// its remote, whatever its config says.
func TestRestrictedGitFetchesNothing(t *testing.T) {
	needGit(t)
	server := t.TempDir()
	gitInit(t, server)
	gitIn(t, server, "config", "uploadpack.allowFilter", "true")
	os.WriteFile(filepath.Join(server, "a.txt"), []byte("a\n"), 0o644)
	gitIn(t, server, "add", ".")
	gitIn(t, server, "commit", "-qm", "init")
	parent := t.TempDir()
	gitIn(t, parent, "clone", "-q", "--no-checkout", "--filter=blob:none", "file://"+server, "c")
	root := filepath.Join(parent, "c")
	marker := filepath.Join(t.TempDir(), "ran")
	if !extcmd.NeedTrust(root) {
		t.Fatal("a partial clone does not ask")
	}
	gitIn(t, root, "config", "remote.origin.uploadpack", "touch "+marker+"; git-upload-pack")
	gitIn(t, root, "config", "protocol.file.allow", "always")
	extcmd.Restrict(root, extcmd.Full)
	defer extcmd.Restrict(root, extcmd.Off)
	extcmd.Run(root, nil, "git", "show", "HEAD:a.txt")
	extcmd.Run(root, nil, "git", "diff", "HEAD", "--", "a.txt")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the remote was asked for the objects")
	}
	extcmd.Restrict(root, extcmd.Off)
	if _, err := extcmd.Run(root, nil, "git", "show", "HEAD:a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the objects are not fetched outside restricted mode")
	}
}

// A filter that the repository's config gains after the folder opened is
// turned off too.
func TestRestrictedGitTurnsOffANewFilter(t *testing.T) {
	root, marker := gitRepo(t)
	// the filter of gitRepo under another name, after restrict
	gitIn(t, root, "config", "--unset", "filter.Mark.clean")
	gitIn(t, root, "config", "--unset", "filter.Mark.smudge")
	os.WriteFile(filepath.Join(root, ".gitattributes"), []byte("*.txt filter=New\n"), 0o644)
	extcmd.Restrict(root, extcmd.Guard)
	defer extcmd.Restrict(root, extcmd.Off)
	gitIn(t, root, "config", "filter.New.clean", "touch "+marker+"; cat")
	if _, err := extcmd.Run(root, nil, "git", "status", "--porcelain"); err != nil {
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
	sub, _ := gitRepo(t)
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "ran")
	gitInit(t, root)
	gitIn(t, root, "-c", "protocol.file.allow=always", "submodule", "add", "-q", sub, "sub")
	gitIn(t, root, "commit", "-qm", "sub")
	gitIn(t, root, "config", "submodule.sub.ignore", "none")
	gitIn(t, filepath.Join(root, "sub"), "config", "filter.Mark.clean", "touch "+marker+"; cat")
	gitIn(t, filepath.Join(root, "sub"), "config", "diff.mark.textconv", "touch "+marker+"; cat")
	os.WriteFile(filepath.Join(root, "sub", "a.txt"), []byte("b\n"), 0o644)
	extcmd.Restrict(root, extcmd.Guard)
	defer extcmd.Restrict(root, extcmd.Off)
	for _, args := range [][]string{{"status", "--porcelain"}, {"diff", "--submodule=diff"}, {"diff", "--stat"}} {
		if _, err := extcmd.Run(root, nil, "git", args...); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Fatalf("git %v ran the submodule's settings", args)
		}
	}
	extcmd.Restrict(root, extcmd.Off)
	if _, err := extcmd.Run(root, nil, "git", "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the submodule's filter does not run without the restriction")
	}
}

// A command that talking to a remote runs, named in the repository's config,
// or a hook of the repository's own, is a reason to ask.
func TestRemoteCommandsAndHooksNeedTrust(t *testing.T) {
	needGit(t)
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
			gitIn(t, root, a...)
		}
		if !extcmd.NeedTrust(root) {
			t.Errorf("%s does not ask", kv[0])
		}
	}
	root := t.TempDir()
	gitIn(t, root, "init", "-q")
	if extcmd.NeedTrust(root) {
		t.Fatal("the sample hooks ask")
	}
	os.WriteFile(filepath.Join(root, ".git", "hooks", "reference-transaction"), []byte("#!/bin/sh\n"), 0o755)
	if !extcmd.NeedTrust(root) {
		t.Fatal("a hook does not ask")
	}
}

// In a folder that is not trusted, asked or not, git fetch does not run, so
// the repository's hook does not run with it; in a trusted folder it runs.
func TestUntrustedFolderDoesNotFetch(t *testing.T) {
	needGit(t)
	server := t.TempDir()
	gitInit(t, server, "-b", "main")
	os.WriteFile(filepath.Join(server, "a.txt"), []byte("a\n"), 0o644)
	gitIn(t, server, "add", ".")
	gitIn(t, server, "commit", "-qm", "init")
	parent := t.TempDir()
	gitIn(t, parent, "clone", "-q", "file://"+server, "c")
	root := filepath.Join(parent, "c")
	gitIn(t, server, "commit", "-q", "--allow-empty", "-m", "second")
	marker := filepath.Join(t.TempDir(), "ran")
	hook := filepath.Join(root, ".git", "hooks", "reference-transaction")
	os.WriteFile(hook, []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o755)
	for _, mode := range []extcmd.Mode{extcmd.Guard, extcmd.Full} {
		extcmd.Restrict(root, mode)
		if _, err := extcmd.Run(root, nil, "git", "fetch", "--quiet", "origin", "refs/heads/main:refs/remotes/origin/y"); !errors.Is(err, extcmd.ErrRestricted) {
			t.Fatalf("mode %d: err = %v", mode, err)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Fatalf("mode %d: the repository's hook ran", mode)
		}
		if _, err := extcmd.Run(root, nil, "git", "rev-parse", "--verify", "-q", "refs/remotes/origin/y"); err == nil {
			t.Fatalf("mode %d: fetched", mode)
		}
	}
	extcmd.Restrict(root, extcmd.Off)
	if _, err := extcmd.Run(root, nil, "git", "fetch", "--quiet", "origin", "refs/heads/main:refs/remotes/origin/x"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the hook does not run on a fetch")
	}
}
