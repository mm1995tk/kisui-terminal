package gitdiff_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, root, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// commit puts name in a commit of the repository at root.
func commit(t *testing.T, root, name, text string) {
	t.Helper()
	write(t, root, name, text)
	gitIn(t, root, "add", name)
	gitIn(t, root, "commit", "-q", "-m", name)
}

// repository is a repository on main with a.txt (a … e) committed.
func repository(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	home := t.TempDir() // the settings of the person who runs the test stay out of it
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	root := t.TempDir()
	gitIn(t, root, "init", "-q", "-b", "main")
	commit(t, root, "a.txt", "a\nb\nc\nd\ne\n")
	return root
}

// pullRequest is diff mode, on the pull request's base <- the working tree, of
// a repository whose branch feature is the head of pull request 7 against
// main: a.txt has a line changed and b.txt is added. The working tree equals
// the head commit.
func pullRequest(t *testing.T) (g *gitdiff.State, root string) {
	t.Helper()
	root = repository(t)
	gitIn(t, root, "checkout", "-q", "-b", "feature")
	write(t, root, "a.txt", "a\nB\nc\nd\ne\n")
	gitIn(t, root, "add", ".")
	commit(t, root, "b.txt", "b1\nb2\n")
	pr := pull(7, "feature")
	pr.BaseRefName, pr.HeadRefOid = "main", gitIn(t, root, "rev-parse", "HEAD")
	g = closed()
	g.Show(gitdiff.BasePR, gitdiff.RightWork, pr)
	read(t, g, root)
	return g, root
}

// read reads the list of the sides g has now, as the answer of Reload.
func read(t *testing.T, g *gitdiff.State, root string) {
	t.Helper()
	for _, o := range g.Apply(gitdiff.Load(g.Gen(), root, g.Base(), g.RightSide(), g.Pr()), root) {
		t.Errorf("reading the list: %#v", o)
	}
}

func TestLoadListsModifiedAndUntracked(t *testing.T) {
	root := repository(t)
	write(t, root, "a.txt", "a\nc\nd\nx\ne\n")
	write(t, root, "new.txt", "n1\nn2\n")
	g := closed()
	g.Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
	read(t, g, root)
	var got []string
	for _, f := range g.Files() {
		got = append(got, f.Path()+":"+f.Status)
	}
	if want := []string{"a.txt:modified", "new.txt:added"}; !slices.Equal(got, want) {
		t.Errorf("files = %v", got)
	}
	// the view of a file compares with its text at the base
	dv := gitdiff.NewView(g.Files()[0], g.Rev(), root)
	if want := []string{"a", "b", "c", "d", "e", ""}; dv.Single() || !slices.Equal(dv.Old(), want) {
		t.Errorf("the base of a.txt = %q", dv.Old())
	}
	if dv := gitdiff.NewView(g.Files()[1], g.Rev(), root); !dv.Single() || dv.Old() != nil {
		t.Errorf("a new file has the base %q", dv.Old())
	}
}

// The diff of an untracked symlink is the path it points to, not what is there,
// and what is no file has none.
func TestUntrackedSymlinkAndFIFO(t *testing.T) {
	dir := t.TempDir()
	zero := filepath.Join(dir, "zero")
	if err := os.Symlink("/dev/zero", zero); err != nil {
		t.Fatal(err)
	}
	f := gitdiff.UntrackedFile(zero, "zero")
	if f == nil || f.Status != "added" || len(f.Hunks) != 1 || len(f.Hunks[0].Lines) != 1 || f.Hunks[0].Lines[0].Text != "/dev/zero" {
		t.Errorf("untracked symlink: %+v", f)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err == nil {
		if f := gitdiff.UntrackedFile(fifo, "fifo"); f != nil {
			t.Errorf("untracked FIFO: %+v", f)
		}
	}
}

func TestStaleFilesFollowTheWorkingTree(t *testing.T) {
	g, root := pullRequest(t)
	if g.IsStale("a.txt") || g.IsStale("b.txt") {
		t.Fatalf("clean tree: a.txt %v, b.txt %v", g.IsStale("a.txt"), g.IsStale("b.txt"))
	}
	// an edit saved to a.txt makes it stale; undoing it makes it clean again
	write(t, root, "a.txt", "top\na\nB\nc\nd\ne\n")
	write(t, root, "new.txt", "n\n")
	read(t, g, root)
	if !g.IsStale("a.txt") || !g.IsStale("new.txt") || g.IsStale("b.txt") {
		t.Errorf("after edit: a.txt %v, new.txt %v, b.txt %v", g.IsStale("a.txt"), g.IsStale("new.txt"), g.IsStale("b.txt"))
	}
	write(t, root, "a.txt", "a\nB\nc\nd\ne\n")
	read(t, g, root)
	if g.IsStale("a.txt") {
		t.Error("a.txt still stale after undoing the edit")
	}
	// a head commit that is not here: every file is stale
	g.Pr().HeadRefOid = strings.Repeat("1", 40)
	read(t, g, root)
	if !g.IsStale("a.txt") || !g.IsStale("b.txt") {
		t.Error("missing head commit did not make files stale")
	}
}

// push gives feature of the repository at root a remote of its own to follow.
func push(t *testing.T, root string) {
	t.Helper()
	remote := filepath.Join(t.TempDir(), "remote.git")
	gitIn(t, root, "init", "-q", "--bare", remote)
	gitIn(t, root, "remote", "add", "origin", remote)
	gitIn(t, root, "push", "-q", "-u", "origin", "feature")
}

// drifted checks the sides that are gray, and what the band says of them.
func drifted(t *testing.T, what string, g *gitdiff.State, left, right bool, note string) {
	t.Helper()
	l, r, m := g.DriftSides()
	if n := m.String(); l != left || r != right || n != note {
		t.Errorf("%s: left %v, right %v, %q; want %v, %v, %q", what, l, r, n, left, right, note)
	}
	if rows := g.BandRows(); (rows == 1) != (note != "") || rows > 1 {
		t.Errorf("%s: a band of %d rows", what, rows)
	}
}

func TestHeadDriftFollowsTheRemote(t *testing.T) {
	g, root := pullRequest(t)
	push(t, root)
	g.Show(gitdiff.BasePR, gitdiff.RightHead, g.Pr())
	read(t, g, root)
	drifted(t, "in sync", g, false, false, "")

	// not pushed: the right side, HEAD, is gray and the band says why
	commit(t, root, "c1.txt", "1\n")
	read(t, g, root)
	drifted(t, "ahead", g, false, true, dict.Current().DiffDriftAhead("origin/feature", 1))

	gitIn(t, root, "push", "-q")
	read(t, g, root)
	drifted(t, "pushed", g, false, false, "")

	// the remote has a commit HEAD lacks
	gitIn(t, root, "reset", "-q", "--hard", "HEAD~1")
	read(t, g, root)
	drifted(t, "behind", g, false, true, dict.Current().DiffDriftBehind("origin/feature", 1))

	// a commit on each side
	commit(t, root, "c2.txt", "2\n")
	read(t, g, root)
	drifted(t, "diverged", g, false, true, dict.Current().DiffDriftDiverged("origin/feature", 1, 1))
}

// Without HEAD as a side, a drift changes nothing; with HEAD on the left it
// grays the left.
func TestHeadDriftOnlyWhereHeadIsASide(t *testing.T) {
	g, root := pullRequest(t)
	push(t, root)
	commit(t, root, "c1.txt", "1\n")
	read(t, g, root)
	drifted(t, "the pull request's base <- working tree", g, false, false, "")

	g.Show(gitdiff.BasePR, gitdiff.RightHead, g.Pr())
	read(t, g, root)
	drifted(t, "the pull request's base <- HEAD", g, false, true, dict.Current().DiffDriftAhead("origin/feature", 1))

	g.Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
	read(t, g, root)
	drifted(t, "HEAD <- working tree", g, true, false, dict.Current().DiffDriftAhead("origin/feature", 1))
}

// A branch without an upstream has no remote to differ from.
func TestHeadDriftWithoutUpstream(t *testing.T) {
	g, root := pullRequest(t)
	g.Show(gitdiff.BasePR, gitdiff.RightHead, g.Pr())
	commit(t, root, "c1.txt", "1\n")
	read(t, g, root)
	drifted(t, "no upstream", g, false, false, "")
}

// With the pull request's branch not checked out, HEAD is compared with the
// pull request's head commit.
func TestHeadDriftAgainstThePullRequestHead(t *testing.T) {
	g, root := pullRequest(t)
	g.Pr().HeadRefName = "elsewhere"
	g.Show(gitdiff.BasePR, gitdiff.RightHead, g.Pr())
	commit(t, root, "c1.txt", "1\n")
	read(t, g, root)
	drifted(t, "another branch", g, false, true, dict.Current().DiffDriftPR("PR #7", 1, 0))
}
