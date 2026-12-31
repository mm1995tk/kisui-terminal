package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// settle carries out effs as the front end would: each Run is called and its
// event handed to the core, until nothing is left to run.
func settle(a *State, effs []event.Effect) {
	for len(effs) > 0 {
		e := effs[0]
		effs = effs[1:]
		if r, ok := e.(event.Run); ok {
			if ev := r.Run(); ev != nil {
				effs = append(effs, a.Update(ev)...)
			}
		}
	}
}

// prOrigin makes a clone of a repository whose pull request #7 (only as
// refs/pull/7/head on the remote) is one commit ahead of main. The clone is
// on the branch feature, at main. withHead also puts the pull request's head
// in the clone (as origin/feature), as if it had been fetched before.
func prOrigin(t *testing.T, withHead bool) (root string, pr *prdata.Info) {
	t.Helper()
	untrusted(t)
	src := t.TempDir()
	gitIn(t, src, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("a\n"), 0o644)
	gitIn(t, src, "add", ".")
	gitIn(t, src, "commit", "-q", "-m", "base")
	gitIn(t, src, "checkout", "-q", "-b", "feature")
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("b\n"), 0o644)
	gitIn(t, src, "commit", "-q", "-am", "change")
	head := gitOut(t, src, "rev-parse", "HEAD")
	origin := filepath.Join(t.TempDir(), "origin.git")
	gitIn(t, src, "init", "-q", "-b", "main", "--bare", origin)
	gitIn(t, src, "push", "-q", origin, "main", "feature:refs/pull/7/head")
	if withHead {
		gitIn(t, src, "push", "-q", origin, "feature")
	}
	parent := t.TempDir()
	gitIn(t, parent, "clone", "-q", "file://"+origin, "c")
	root = filepath.Join(parent, "c")
	gitIn(t, root, "checkout", "-q", "-b", "feature")
	info := prdata.Info{
		Number:      7,
		State:       "OPEN",
		BaseRefName: "main",
		HeadRefName: "feature",
		HeadRefOid:  head,
		ID:          "",
		Title:       "",
		URL:         "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	return root, &info
}

// hasCommit reports whether the repository at root has commit oid.
func hasCommit(root, oid string) bool {
	_, err := extcmd.Run(root, nil, "git", "cat-file", "-e", oid+"^{commit}")
	return err == nil
}

// prFound hands the core the pull request found, as the lookup would.
func prFound(a *State, pr *prdata.Info, refresh bool) []event.Effect {
	*gitdiff.PartsForTest(a.desk.Diff()).PrSeq++
	return a.HandleEvent(event.PullReply{Reply: pullreq.Found{
		Seq:     a.desk.Diff().PrSeq(),
		Num:     pr.Number,
		Refresh: refresh,
		Right:   gitdiff.RightWork,
		Pr:      pr,
	}})
}

// In a folder that is not trusted, opening a pull request asks first and
// fetches nothing until it is answered. Not trusted, it opens without
// fetching, says it cannot compare, and does not ask again.
func TestUntrustedPRAsksAndDeclines(t *testing.T) {
	root, pr := prOrigin(t, false)
	a := newCoreAt(root, "")
	defer a.Close()
	if a.trust.Ask() != nil || a.trust.Restricted() {
		t.Fatal("setup: the folder asked when it opened")
	}
	if cmd := prFound(a, pr, false); cmd != nil || a.trust.Ask() == nil || a.trust.Ask().Reason != trust.OnPR {
		t.Fatalf("not asked: cmd = %v", cmd)
	}
	if a.desk.Diff().PrShown() || hasCommit(root, pr.HeadRefOid) {
		t.Fatal("opened or fetched before the answer")
	}
	var lines []string
	for _, l := range popupText(t, popupNamed(t, a, view.PopupTrust)).Lines {
		lines = append(lines, spansText(l.Spans))
	}
	if all := strings.Join(lines, "\n"); !dicttest.In(all, dict.Dict.TrustPRFetch) || dicttest.In(all, dict.Dict.TrustRestricted) {
		t.Fatalf("the question does not explain the fetch:\n%s", all)
	}
	settle(a, a.comparing().PullDid(a.folderTrust().Key("esc")))
	if !a.desk.Diff().PrShown() || hasCommit(root, pr.HeadRefOid) {
		t.Fatalf("shown = %v, fetched = %v", a.desk.Diff().PrShown(), hasCommit(root, pr.HeadRefOid))
	}
	if a.trust.Restricted() {
		t.Fatal("Don't trust put the folder in restricted mode")
	}
	if got := (*review.PartsForTest(a.pulls.Review()).Sync).Text().String(); got != dict.Current().GitHubNotFetchedNoHead() {
		t.Fatalf("status = %q", got)
	}
	// r: not asked again, still not fetched
	settle(a, prFound(a, pr, true))
	if a.trust.Ask() != nil || hasCommit(root, pr.HeadRefOid) || !(*review.PartsForTest(a.pulls.Review()).Sync).NotFetched {
		t.Fatalf("asked = %v, fetched = %v", a.trust.Ask() != nil, hasCommit(root, pr.HeadRefOid))
	}
	// :trust then fetches the pull request shown
	a.ExecCommand("trust")
	settle(a, trustIt(a))
	if !hasCommit(root, pr.HeadRefOid) || (*review.PartsForTest(a.pulls.Review()).Sync).NotFetched || !(*review.PartsForTest(a.pulls.Review()).Sync).Known {
		t.Fatalf("not fetched after :trust: sync = %+v", *review.PartsForTest(a.pulls.Review()).Sync)
	}
}

// trustIt answers Trust to the question.
func trustIt(a *State) []event.Effect {
	a.folderTrust().Key("j") // from Don't trust, the last row, to the first one
	return a.comparing().PullDid(a.folderTrust().Key("enter"))
}

// Trusting the folder when the pull request opens fetches it and compares.
func TestUntrustedPRTrustFetches(t *testing.T) {
	root, pr := prOrigin(t, false)
	a := newCoreAt(root, "")
	defer a.Close()
	prFound(a, pr, false)
	settle(a, trustIt(a))
	if !a.desk.Diff().PrShown() || !hasCommit(root, pr.HeadRefOid) {
		t.Fatal("not fetched after Trust")
	}
	if s := *review.PartsForTest(a.pulls.Review()).Sync; !s.Known || s.NotFetched || s.Text().String() != dict.Current().GitHubPRUpdated() {
		t.Fatalf("sync = %+v", s)
	}
	if prFound(a, pr, true); a.trust.Ask() != nil {
		t.Fatal("asked in a trusted folder")
	}
}

// With the head already in the repository, not fetching still says the
// comparison may be old, before the note that the pull request moved on; r
// then reads the pull request again without pulling.
func TestUntrustedPRWithHeadDoesNotPull(t *testing.T) {
	root, pr := prOrigin(t, true)
	gitIn(t, root, "branch", "-q", "--set-upstream-to=origin/feature")
	a := newCoreAt(root, "")
	defer a.Close()
	prFound(a, pr, false)
	settle(a, a.comparing().PullDid(a.folderTrust().Key("esc")))
	s := *review.PartsForTest(a.pulls.Review()).Sync
	if !s.Known || s.Behind != 1 || s.Text().String() != dict.Current().GitHubNotFetchedStale() {
		t.Fatalf("sync = %+v, text = %s", s, s.Text().String())
	}
	before := gitOut(t, root, "rev-parse", "HEAD")
	cmd := a.comparing().PullDid(a.pulls.Reload(&a.desk))
	if cmd == nil || a.status.Msg().String() != dict.Current().DiffFindingPR() {
		t.Fatalf("r: msg = %s", a.status.Msg().String())
	}
	if gitOut(t, root, "rev-parse", "HEAD") != before {
		t.Fatal("r pulled")
	}
	// the lookup answers: the review is read again, without asking
	if settle(a, a.HandleEvent(event.PullReply{Reply: pullreq.Found{
		Seq:     a.desk.Diff().PrSeq(),
		Num:     7,
		Refresh: true,
		Right:   gitdiff.RightWork,
		Pr:      pr,
	}})); a.trust.Ask() != nil || !a.desk.Diff().PrShown() {
		t.Fatal("r asked or closed the pull request")
	}
	if gitOut(t, root, "rev-parse", "HEAD") != before {
		t.Fatal("r pulled")
	}
}

// Not trusted, a pull request of another branch is not checked out, and the
// changes are not stashed.
func TestUntrustedPROfAnotherBranchIsNotCheckedOut(t *testing.T) {
	root, pr := prOrigin(t, false)
	gitIn(t, root, "checkout", "-q", "main")
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("dirty\n"), 0o644)
	a := newCoreAt(root, "")
	defer a.Close()
	prFound(a, pr, false)
	if a.trust.Ask() == nil {
		t.Fatal("not asked")
	}
	settle(a, a.comparing().PullDid(a.folderTrust().Key("esc")))
	if a.ask.Asking() || !a.status.Bad() || a.status.Msg().String() != dict.Current().DiffUntrustedSwitch(7) {
		t.Fatalf("confirm = %v, msg = %s", a.ask.Asking(), a.status.Msg().String())
	}
	if a.pulls.Branch() != "main" || gitOut(t, root, "stash", "list") != "" {
		t.Fatal("checked out or stashed")
	}
	// even asked directly
	if settle(a, a.comparing().PullDid(a.pulls.Checkout(&a.desk, pr, true, gitdiff.RightWork))); gitOut(t, root, "stash", "list") != "" {
		t.Fatal("stashed")
	}
}

// A folder in restricted mode asks too, and keeps restricted mode when it is
// not trusted for the pull request.
func TestRestrictedPRAsks(t *testing.T) {
	root, pr := prOrigin(t, false)
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte("[editor]\n"), 0o644)
	a := newCoreAt(root, "")
	defer a.Close()
	a.folderTrust().Key("esc") // the question when it opened
	if !a.trust.Restricted() || a.trust.Ask() != nil {
		t.Fatal("setup: not in restricted mode")
	}
	prFound(a, pr, false)
	if a.trust.Ask() == nil || a.trust.Ask().Reason != trust.OnPR {
		t.Fatal("not asked")
	}
	settle(a, a.comparing().PullDid(a.folderTrust().Key("esc")))
	if !a.trust.Restricted() || !a.desk.Diff().PrShown() || hasCommit(root, pr.HeadRefOid) {
		t.Fatalf("restricted = %v, shown = %v", a.trust.Restricted(), a.desk.Diff().PrShown())
	}
}

// What waits for the answer is dropped when another lookup came meanwhile.
func TestTrustAnswerDropsAStalePR(t *testing.T) {
	root, pr := prOrigin(t, false)
	a := newCoreAt(root, "")
	defer a.Close()
	prFound(a, pr, false)
	*gitdiff.PartsForTest(a.desk.Diff()).PrSeq++ // diff mode closed, or another lookup started
	if settle(a, trustIt(a)); a.desk.Diff().PrShown() || hasCommit(root, pr.HeadRefOid) {
		t.Fatal("the stale pull request was opened")
	}
	if !trust.IsTrusted(a.build().Config, root) {
		t.Fatal("not trusted")
	}
}

// A question for another reason that comes while the pull request's is open
// does not drop the pull request.
func TestTrustQuestionKeepsThePR(t *testing.T) {
	root, pr := prOrigin(t, false)
	a := newCoreAt(root, "")
	defer a.Close()
	prFound(a, pr, false)
	// project settings made meanwhile: restricted mode, asked again
	os.MkdirAll(filepath.Join(root, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(root, ".shijimi-editor", "config.toml"), []byte("[editor]\n"), 0o644)
	a.ExecCommand("config-reload")
	a.ExecCommand("trust")
	if q := a.trust.Ask(); !a.trust.Restricted() || q == nil || q.Reason != trust.OnPR {
		t.Fatal("the question lost the pull request")
	}
	settle(a, trustIt(a))
	if a.trust.Restricted() || !a.desk.Diff().PrShown() || !hasCommit(root, pr.HeadRefOid) {
		t.Fatal("the pull request was not opened after Trust")
	}
}
