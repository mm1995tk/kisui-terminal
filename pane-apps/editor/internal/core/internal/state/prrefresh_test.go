package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// reload is r in the list of changes.
func reload(a *editor) []event.Effect {
	a.SetFocus(regions.FocusChanges)
	return a.HandleKey(textKey("r"))
}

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
	if s := *review.PartsForTest(inside(a).Review).Sync; !inside(a).Desk.Diff().PrShown() || !s.Known || s.Behind != 0 || s.Ahead != 0 {
		t.Fatalf("opened: shown=%v sync=%+v", inside(a).Desk.Diff().PrShown(), s)
	}

	// someone pushes to the pull request
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("c\n"), 0o644)
	gitIn(t, src, "commit", "-q", "-am", "more")
	second := gitOut(t, src, "rev-parse", "HEAD")
	gitIn(t, src, "push", "-q", origin, "feature", "feature:refs/pull/7/head")

	// r: nothing known to pull yet, so it reads the pull request again
	if reload(a); inside(a).Status.Msg().String() != dict.Current().DiffFindingPR() {
		t.Fatalf("first r: msg = %s", inside(a).Status.Msg().String())
	}
	next := *pr
	next.HeadRefOid = second
	settle(a, a.HandleEvent(event.PullReply{Reply: pullreq.Found{
		Seq:     inside(a).Desk.Diff().PrSeq(),
		Num:     7,
		Refresh: true,
		Right:   gitdiff.RightWork,
		Pr:      &next,
	}}))
	if got := inside(a).Desk.Diff().Pr().HeadRefOid; got != second {
		t.Fatalf("the pull request shown still has the old head %s, want %s", got, second)
	}
	if s := *review.PartsForTest(inside(a).Review).Sync; !s.Known || s.Behind != 1 || s.Ahead != 0 || s.Text().String() != dict.Current().GitHubPRUpdated() {
		t.Fatalf("after the push: sync = %+v, text = %s", s, s.Text().String())
	}

	// r again pulls
	effs := reload(a)
	if inside(a).Status.Msg().String() != dict.Current().DiffPulling() {
		t.Fatalf("second r: msg = %s", inside(a).Status.Msg().String())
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

// A checkout that ends after the person went to compare with HEAD opens no pull
// request, but the editor is on the new branch and says so.
func TestCheckoutEndsAfterGoingToHead(t *testing.T) {
	a, file := prApp(t)
	pr := *inside(a).Desk.Diff().Pr()
	pr.Number, pr.HeadRefName = 8, "other"
	if prFound(a, &pr, false); inside(a).Status.Msg().String() != dict.Current().DiffCheckout(8) {
		t.Fatalf("setup: msg = %s", inside(a).Status.Msg().String())
	}
	seq := inside(a).Desk.Diff().PrSeq()
	settle(a, a.Diffs().Open(gitdiff.BaseHead))
	gitIn(t, a.Facts().Root, "checkout", "-q", "-b", "other", "main") // what the checkout does
	settle(a, a.HandleEvent(event.PullReply{Reply: pullreq.CheckedOut{Seq: seq, PR: &pr, Right: gitdiff.RightWork, Err: nil}}))
	if inside(a).Pulls.Branch() != "other" || inside(a).Status.Msg().String() != dict.Current().DiffSwitched(8, "other") {
		t.Errorf("on branch %s, msg = %s", inside(a).Pulls.Branch(), inside(a).Status.Msg().String())
	}
	if inside(a).Desk.Diff().PrShown() || *gitdiff.PartsForTest(inside(a).Desk.Diff()).Loading || inside(a).Desk.Diff().Head() != gitOut(t, a.Facts().Root, "rev-parse", "HEAD") {
		t.Errorf("the pull request is shown: %v, compared with %s", inside(a).Desk.Diff().PrShown(), inside(a).Desk.Diff().Head())
	}
	if disk, _ := os.ReadFile(file); a.Facts().Cur.Text().Buf.Text() != string(disk) {
		t.Error("the open file is not the one of the new branch")
	}
}
