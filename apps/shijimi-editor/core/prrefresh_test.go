package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/prdata"
)

// A push to the pull request shown is seen by r: the pull request read again
// (with its new head commit) replaces the one shown, so the comparison says
// the pull request moved on, and the next r pulls.
func TestReloadPRTakesTheNewHead(t *testing.T) {
	src := t.TempDir()
	gitIn(t, src, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("a\n"), 0o644)
	gitIn(t, src, "add", ".")
	gitIn(t, src, "commit", "-q", "-m", "base")
	gitIn(t, src, "checkout", "-q", "-b", "feature")
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("b\n"), 0o644)
	gitIn(t, src, "commit", "-q", "-am", "change")
	first := gitOut(t, src, "rev-parse", "HEAD")
	origin := filepath.Join(t.TempDir(), "origin.git")
	gitIn(t, src, "init", "-q", "-b", "main", "--bare", origin)
	gitIn(t, src, "push", "-q", origin, "main", "feature", "feature:refs/pull/7/head")
	parent := t.TempDir()
	gitIn(t, parent, "clone", "-q", "file://"+origin, "c")
	root := filepath.Join(parent, "c")
	gitIn(t, root, "checkout", "-q", "feature") // follows origin/feature

	a := newCoreAt(root, "")
	defer a.Close()
	info := prdata.Info{
		Number:      7,
		State:       "OPEN",
		BaseRefName: "main",
		HeadRefName: "feature",
		HeadRefOid:  first,
		ID:          "",
		Title:       "",
		URL:         "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	settle(a, prFound(a, pr, false))
	if s := a.Review.Sync; !a.Gd.PrShown() || !s.Known || s.Behind != 0 || s.Ahead != 0 {
		t.Fatalf("opened: shown=%v sync=%+v", a.Gd.PrShown(), s)
	}

	// someone pushes to the pull request
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("c\n"), 0o644)
	gitIn(t, src, "commit", "-q", "-am", "more")
	second := gitOut(t, src, "rev-parse", "HEAD")
	gitIn(t, src, "push", "-q", origin, "feature", "feature:refs/pull/7/head")

	// r: nothing known to pull yet, so it reads the pull request again
	if a.ReloadPR(); tt(a.Status.Msg) != "gd.findingpr()" {
		t.Fatalf("first r: msg = %s", tt(a.Status.Msg))
	}
	next := *pr
	next.HeadRefOid = second
	settle(a, a.HandlePRFound(PrFoundMsg{
		Seq:     a.Gd.PrSeq,
		Num:     7,
		Refresh: true,
		Right:   RightWork,
		Pr:      &next,
	}))
	if got := a.Gd.Pr.HeadRefOid; got != second {
		t.Fatalf("the pull request shown still has the old head %s, want %s", got, second)
	}
	if s := a.Review.Sync; !s.Known || s.Behind != 1 || s.Ahead != 0 || tt(s.Text()) != "gh.prupdated()" {
		t.Fatalf("after the push: sync = %+v, text = %s", s, tt(s.Text()))
	}

	// r again pulls
	effs := a.ReloadPR()
	if tt(a.Status.Msg) != "gd.pulling()" {
		t.Fatalf("second r: msg = %s", tt(a.Status.Msg))
	}
	for _, e := range effs {
		if r, ok := e.(Run); ok {
			a.Update(r.Run()) // the pull only; the lookup that follows would call the host
		}
	}
	if got := gitOut(t, root, "rev-parse", "HEAD"); got != second {
		t.Fatalf("HEAD = %s after the pull, want %s", got, second)
	}
}

// A pull that ends after the list of changes could not be read any more finds
// no pull request to read again.
func TestPullEndsAfterTheListFailed(t *testing.T) {
	a, _ := prApp(t)
	a.Review.Sync = prdata.Sync{Known: true, Ahead: 0, Behind: 1, NotFetched: false}
	if a.ReloadPR(); tt(a.Status.Msg) != "gd.pulling()" {
		t.Fatalf("setup: msg = %s", tt(a.Status.Msg))
	}
	gitIn(t, a.Root, "branch", "-q", "-D", "main")
	settle(a, a.ReloadChanges())
	if a.Gd.PrShown() {
		t.Fatal("setup: the pull request is still shown")
	}
	settle(a, a.Update(prPulledMsg{Seq: a.Gd.PrSeq, Err: nil}))
	if a.Gd.PrShown() || a.Gd.Loading || !a.Gd.Err.IsZero() {
		t.Errorf("after the pull: %+v", a.Gd)
	}
}
