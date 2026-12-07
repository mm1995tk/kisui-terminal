package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The default branch that origin/HEAD names is used only when it is a valid
// branch name, so it is never read by git as an option.
func TestDefaultBranchIsAValidName(t *testing.T) {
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
	git("init", "-q", "-b", "main")
	git("config", "user.email", "t@example.com")
	git("config", "user.name", "t")
	git("commit", "-q", "--allow-empty", "-m", "init")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	if got := defaultBranch(root); got != "origin/main" {
		t.Fatalf("defaultBranch = %q", got)
	}
	// a name that git would read as an option
	head := filepath.Join(root, ".git", "refs", "remotes", "origin", "HEAD")
	if err := os.WriteFile(head, []byte("ref: refs/heads/--output=x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := defaultBranch(root); got != "origin/main" {
		t.Fatalf("defaultBranch = %q, want the fallback origin/main", got)
	}
	p := probeRepoState(root, repoProbe{}, false)
	if p.base != "origin/main" {
		t.Fatalf("base = %q", p.base)
	}
	if _, err := os.Stat(filepath.Join(root, "x..HEAD")); err == nil {
		t.Fatal("git wrote a file named by the branch")
	}
}
