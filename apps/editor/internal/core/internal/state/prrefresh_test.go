package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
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
	if s := *review.PartsForTest(a.pulls.Review()).Sync; !a.desk.Diff().PrShown() || !s.Known || s.Behind != 0 || s.Ahead != 0 {
		t.Fatalf("opened: shown=%v sync=%+v", a.desk.Diff().PrShown(), s)
	}

	// someone pushes to the pull request
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("c\n"), 0o644)
	gitIn(t, src, "commit", "-q", "-am", "more")
	second := gitOut(t, src, "rev-parse", "HEAD")
	gitIn(t, src, "push", "-q", origin, "feature", "feature:refs/pull/7/head")

	// r: nothing known to pull yet, so it reads the pull request again
	if a.comparing().PullDid(a.pulls.Reload(&a.desk)); a.status.Msg().String() != dict.Current().DiffFindingPR() {
		t.Fatalf("first r: msg = %s", a.status.Msg().String())
	}
	next := *pr
	next.HeadRefOid = second
	settle(a, a.HandleEvent(event.PullReply{Reply: pullreq.Found{
		Seq:     a.desk.Diff().PrSeq(),
		Num:     7,
		Refresh: true,
		Right:   gitdiff.RightWork,
		Pr:      &next,
	}}))
	if got := a.desk.Diff().Pr().HeadRefOid; got != second {
		t.Fatalf("the pull request shown still has the old head %s, want %s", got, second)
	}
	if s := *review.PartsForTest(a.pulls.Review()).Sync; !s.Known || s.Behind != 1 || s.Ahead != 0 || s.Text().String() != dict.Current().GitHubPRUpdated() {
		t.Fatalf("after the push: sync = %+v, text = %s", s, s.Text().String())
	}

	// r again pulls
	effs := a.comparing().PullDid(a.pulls.Reload(&a.desk))
	if a.status.Msg().String() != dict.Current().DiffPulling() {
		t.Fatalf("second r: msg = %s", a.status.Msg().String())
	}
	for _, e := range effs {
		if r, ok := e.(event.Run); ok {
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
	*review.PartsForTest(a.pulls.Review()).Sync = prdata.Sync{Known: true, Ahead: 0, Behind: 1, NotFetched: false}
	if a.comparing().PullDid(a.pulls.Reload(&a.desk)); a.status.Msg().String() != dict.Current().DiffPulling() {
		t.Fatalf("setup: msg = %s", a.status.Msg().String())
	}
	gitIn(t, a.root, "branch", "-q", "-D", "main")
	settle(a, a.Diffs().Reload())
	if a.desk.Diff().PrShown() {
		t.Fatal("setup: the pull request is still shown")
	}
	settle(a, a.Update(event.PullReply{Reply: pullreq.Pulled{Seq: a.desk.Diff().PrSeq(), Err: nil}}))
	if a.desk.Diff().PrShown() || *gitdiff.PartsForTest(a.desk.Diff()).Loading || !gitdiff.PartsForTest(a.desk.Diff()).Err.IsZero() {
		t.Errorf("after the pull: %+v", a.desk.Diff())
	}
}

// A checkout that ends after the person went to compare with HEAD opens no pull
// request, but the editor is on the new branch and says so.
func TestCheckoutEndsAfterGoingToHead(t *testing.T) {
	a, file := prApp(t)
	pr := *a.desk.Diff().Pr()
	pr.Number, pr.HeadRefName = 8, "other"
	if a.comparing().PullDid(a.pulls.Checkout(&a.desk, &pr, false, gitdiff.RightWork)); a.status.Msg().String() != dict.Current().DiffCheckout(8) {
		t.Fatalf("setup: msg = %s", a.status.Msg().String())
	}
	seq := a.desk.Diff().PrSeq()
	settle(a, a.Diffs().Open(gitdiff.BaseHead))
	gitIn(t, a.root, "checkout", "-q", "-b", "other", "main") // what the checkout does
	settle(a, a.HandleEvent(event.PullReply{Reply: pullreq.CheckedOut{Seq: seq, PR: &pr, Right: gitdiff.RightWork, Err: nil}}))
	if a.pulls.Branch() != "other" || a.status.Msg().String() != dict.Current().DiffSwitched(8, "other") {
		t.Errorf("on branch %s, msg = %s", a.pulls.Branch(), a.status.Msg().String())
	}
	if a.desk.Diff().PrShown() || *gitdiff.PartsForTest(a.desk.Diff()).Loading || a.desk.Diff().Head() != gitOut(t, a.root, "rev-parse", "HEAD") {
		t.Errorf("the pull request is shown: %v, compared with %s", a.desk.Diff().PrShown(), a.desk.Diff().Head())
	}
	if disk, _ := os.ReadFile(file); a.desk.CurText().Buf.Text() != string(disk) {
		t.Error("the open file is not the one of the new branch")
	}
}
