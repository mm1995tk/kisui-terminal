package worktree_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
)

// A project opened through a symbolic link keeps the link in the paths of the
// tree and the buffers, so the top of the repository must be spelled the same
// way (git itself prints it with links resolved, as macOS does for /var).
func TestTopKeepsTheLinkOfTheOpenedPath(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	if err := os.MkdirAll(filepath.Join(repo, "sub", "deep"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("git unavailable: %v %s", err, out)
	}
	realTop, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}
	// A link into the middle of the repository has no spelling of the top.
	mid := filepath.Join(base, "mid")
	if err := os.Symlink(filepath.Join(repo, "sub"), mid); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]string{
		link:                               link,
		filepath.Join(link, "sub"):         link,
		filepath.Join(link, "sub", "deep"): link,
		filepath.Join(mid, "deep"):         realTop,
		filepath.Join(repo, "sub"):         repo,
	} {
		got, err := worktree.Top(dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if got != want {
			t.Errorf("Top(%s) = %s, want %s", dir, got, want)
		}
	}
}

func TestTopOutsideARepository(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(t.TempDir()))
	if _, err := worktree.Top(t.TempDir()); err == nil {
		t.Fatal("expected an error outside a repository")
	}
}

// Outside a repository there is no branch, and the folder stands for the top.
// The last branch stays when git does not answer.
func TestRepo(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	if r := worktree.Read(dir); r != (worktree.Repo{Top: "", Branch: ""}) || r.TopOr(dir) != dir {
		t.Errorf("outside a repository: %+v", r)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git unavailable: %v %s", err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("commit", "-q", "--allow-empty", "-m", "one")
	r := worktree.Read(sub)
	if r != (worktree.Repo{Top: dir, Branch: "main"}) || r.TopOr(sub) != dir {
		t.Errorf("in a repository: %+v", r)
	}
	git("checkout", "-q", "-b", "other")
	if r.ReadBranch(sub); r.Branch != "other" {
		t.Errorf("after the checkout: %+v", r)
	}
	if r.ReadBranch(filepath.Join(dir, "gone")); r.Branch != "other" {
		t.Errorf("git did not answer: %+v", r)
	}
}
