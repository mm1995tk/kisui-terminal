package gitdiff_test

import (
	"errors"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

func file(path, status string) *diff.File {
	f := diff.File{NewPath: path, OldPath: "", Status: status, Hunks: nil, Added: 0, Deleted: 0}
	return &f
}

// pull is pull request num, whose head is branch.
func pull(num int, branch string) *prdata.Info {
	info := prdata.Info{
		ID:          "",
		Number:      num,
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: branch,
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string `json:"login"`
		}{Login: ""},
		Host: "",
	}
	return &info
}

// summaries are pull requests nums as a list has them.
func summaries(nums ...int) []prdata.Summary {
	out := make([]prdata.Summary, len(nums))
	for i, n := range nums {
		out[i] = prdata.Summary{
			ID:          "",
			Number:      n,
			Title:       "t",
			HeadRefName: "b",
			IsDraft:     n == 9,
			Author: struct {
				Login string `json:"login"`
			}{Login: "me"},
		}
	}
	return out
}

// loaded is the list of files read for the mode as it is.
func loaded(g *gitdiff.State, err error, files ...*diff.File) gitdiff.Loaded {
	return gitdiff.Loaded{
		Gen:      g.Gen(),
		Base:     g.Base(),
		Right:    g.RightSide(),
		Head:     "h",
		Rev:      "r",
		Pr:       g.Pr(),
		Files:    files,
		Stale:    nil,
		StaleAll: false,
		Drift:    synced,
		Err:      err,
	}
}

// synced is a HEAD that has no remote to differ from.
var synced = gitdiff.HeadDrift{Ref: "", PR: false, Sync: prdata.Sync{Known: false, Ahead: 0, Behind: 0, NotFetched: false}}

func closed() *gitdiff.State {
	g := gitdiff.NewState()
	return &g
}

// showing is diff mode with files read.
func showing(files ...*diff.File) *gitdiff.State {
	g := closed()
	g.Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
	g.Apply(loaded(g, nil, files...), "/top")
	return g
}

// list is the list of changes as it is drawn, all of it.
func list(g *gitdiff.State) gitdiff.ChangesList {
	return g.Changes(0, len(g.Rows()), 0, func(string) gitdiff.FileNotes {
		return gitdiff.FileNotes{Viewed: false, Threads: 0, Marks: 0}
	})
}

// folder is the path of the folder that is selected, "" when a file is.
func folder(g *gitdiff.State) string { return g.Rows()[g.SelRow()].Path }

// last is the last of outs, which are n.
func last(t *testing.T, outs []gitdiff.Outcome, n int) gitdiff.Outcome {
	t.Helper()
	if len(outs) != n {
		t.Fatalf("outcomes = %#v, want %d", outs, n)
	}
	return outs[n-1]
}

// notice is the message of the first of outs, a Notice.
func notice(t *testing.T, outs []gitdiff.Outcome) msg.Msg {
	t.Helper()
	if len(outs) == 0 {
		t.Fatal("nothing is said")
	}
	n, ok := outs[0].(gitdiff.Notice)
	if !ok {
		t.Fatalf("outcomes = %#v", outs)
	}
	return n.Msg
}

// Opening the mode reads the list, the same pair again reads it again without
// calling it opened, and closing leaves nothing to read.
func TestOpenReloadClose(t *testing.T) {
	g := closed()
	outs := g.Open(gitdiff.BaseHead)
	if last(t, outs, 2) != (gitdiff.Read{Gen: 1, Base: gitdiff.BaseHead, Right: gitdiff.RightWork, PR: nil}) || outs[0] != (gitdiff.Opened{}) || !g.On() || !list(g).Loading {
		t.Fatalf("opened: %#v, %+v", outs, g)
	}
	g.Apply(loaded(g, nil, file("a.go", "modified")), "/top")
	if last(t, g.Open(gitdiff.BaseHead), 1) != (gitdiff.Read{Gen: 2, Base: gitdiff.BaseHead, Right: gitdiff.RightWork, PR: nil}) || list(g).Loading {
		t.Error("the same pair does not just read the list again")
	}
	if g.Cross(g.FileAt("/top/a.go"), true); !g.Left() {
		t.Fatal("setup: the cursor is not on the left side")
	}
	outs = g.Toggle()
	if len(outs) != 2 || outs[0] != (gitdiff.Closed{}) || g.On() || g.Left() {
		t.Errorf("closed: %#v", outs)
	}
	if outs := g.Command("off"); outs != nil {
		t.Errorf("closing it twice: %#v", outs)
	}
	if !dicttest.Is(notice(t, g.Command("sideways")), dict.Dict.DiffUsage) {
		t.Error("an unknown word is taken")
	}
}

// ":gitdiff pr" and ":gitdiff pr-head" open the pair they name, and read its list again when it
// is shown already.
func TestCommandOfAPullRequest(t *testing.T) {
	for word, right := range map[string]string{"pr": gitdiff.RightWork, "pr-head": gitdiff.RightHead} {
		g, pr := closed(), pull(7, "b")
		outs := g.Command(word)
		if last(t, outs, 2) != (gitdiff.FindBranchPR{Seq: g.PrSeq(), Right: right, Quiet: true}) || g.On() {
			t.Errorf("%s: %#v, on %v", word, outs, g.On())
		}
		g.Show(gitdiff.BasePR, right, pr)
		if outs := g.Command(word); len(outs) != 1 || outs[0] != (gitdiff.Read{Gen: g.Gen(), Base: gitdiff.BasePR, Right: right, PR: pr}) {
			t.Errorf("%s again: %#v", word, outs)
		}
	}
}

// ":gitdiff" with a word chooses how the changes are shown.
func TestCommandOfTheLayout(t *testing.T) {
	g := showing()
	for word, split := range map[string]bool{"unified": false, "split": true} {
		if g.Command(word); g.Split() != split || !g.On() {
			t.Errorf("%s: side by side %v, on %v", word, g.Split(), g.On())
		}
	}
}

// A list read for sides that are not compared any more is dropped. When the
// list of a pull request cannot be read, the mode goes back to HEAD.
func TestApplyTheLastListOnly(t *testing.T) {
	g := closed()
	g.Show(gitdiff.BasePR, gitdiff.RightHead, pull(7, "b"))
	old := loaded(g, nil, file("a.go", "modified"))
	g.Reload()
	if outs := g.Apply(old, "/top"); outs != nil || !list(g).Loading || g.Files() != nil {
		t.Errorf("an older list was taken: %#v", outs)
	}
	outs := g.Apply(loaded(g, errors.New("no")), "/top")
	if n, ok := last(t, outs, 1).(gitdiff.Notice); !ok || !n.Bad {
		t.Errorf("not told: %#v", outs)
	}
	if list(g).Loading || g.Pr() != nil || g.Sides() != (gitdiff.Sides{Left: gitdiff.BaseHead, Right: gitdiff.RightWork}) {
		t.Errorf("after an error: %+v", g)
	}
}

// Space g x goes round the pairs. The pull request shown is kept; without one
// the branch's is looked up first, and the pair stays until it is found.
func TestCycle(t *testing.T) {
	g := closed()
	if outs := g.Cycle(); outs != nil {
		t.Errorf("closed: %#v", outs)
	}
	pr := pull(7, "b")
	g.Show(gitdiff.BasePR, gitdiff.RightWork, pr)
	g.Cycle()
	if g.Sides() != (gitdiff.Sides{Left: gitdiff.BasePR, Right: gitdiff.RightHead}) || g.Pr() != pr {
		t.Errorf("sides = %v", g.Sides())
	}
	g.Cycle()
	if g.Sides() != (gitdiff.Sides{Left: gitdiff.BaseHead, Right: gitdiff.RightWork}) {
		t.Errorf("sides = %v", g.Sides())
	}
	outs := g.Cycle()
	if last(t, outs, 2) != (gitdiff.FindBranchPR{Seq: g.PrSeq(), Right: gitdiff.RightWork, Quiet: true}) || g.Sides() != (gitdiff.Sides{Left: gitdiff.BaseHead, Right: gitdiff.RightWork}) {
		t.Errorf("from HEAD: %#v", outs)
	}
}

// The branch's only pull request is looked up at once, one of several is
// picked, and with none every open one is listed, unless only a word is wanted.
func TestTakeBranchPRs(t *testing.T) {
	answer := func(g *gitdiff.State, quiet bool, nums ...int) gitdiff.BranchPRs {
		return gitdiff.BranchPRs{Seq: g.PrSeq(), PRs: summaries(nums...), Right: gitdiff.RightHead, Quiet: quiet, Err: nil}
	}
	g := closed()
	g.Open(gitdiff.BasePR)
	stale := answer(g, false, 4)
	outs := g.TakeBranchPRs(stale)
	if last(t, outs, 2) != (gitdiff.FindPR{Seq: g.PrSeq(), Num: 4, Refresh: false, Right: gitdiff.RightHead}) {
		t.Errorf("one: %#v", outs)
	}
	if outs := g.TakeBranchPRs(stale); outs != nil {
		t.Errorf("an answer from before the lookup: %#v", outs)
	}
	pick, ok := last(t, g.TakeBranchPRs(answer(g, false, 4, 9)), 1).(gitdiff.PickPR)
	if !ok || len(pick.Rows) != 2 || pick.Rows[1].Label.String() != "#9 t [draft]" {
		t.Fatalf("two: %#v", pick)
	}
	outs = g.Picked(pick.Rows[1])
	if last(t, outs, 2) != (gitdiff.FindPR{Seq: g.PrSeq(), Num: 9, Refresh: false, Right: gitdiff.RightHead}) {
		t.Errorf("picked: %#v", outs)
	}
	if outs := g.TakeBranchPRs(answer(g, false)); last(t, outs, 2) != (gitdiff.ListPRs{Right: gitdiff.RightHead}) {
		t.Errorf("none: %#v", outs)
	}
	outs = g.TakeBranchPRs(answer(g, true))
	if last(t, outs, 1); !dicttest.Is(notice(t, outs), dict.Dict.DiffNoBranchPRHead) {
		t.Errorf("none, quiet: %#v", outs)
	}
	if !dicttest.Is(notice(t, g.TakePRs(gitdiff.PRList{PRs: nil, Right: "", Err: nil})), dict.Dict.DiffNoOpenPRs) {
		t.Error("an empty list is not told")
	}
}

// A pull request of another branch needs a switch. The one shown, looked up
// again, keeps its list on screen; another one opens afresh.
func TestOpenFound(t *testing.T) {
	g := closed()
	pr := pull(7, "b")
	found := func(outs []gitdiff.Outcome) gitdiff.Found {
		f, ok := last(t, outs, 1).(gitdiff.Found)
		if !ok {
			t.Fatalf("outcomes = %#v", outs)
		}
		return f
	}
	lookup := func(refresh bool) gitdiff.FindPR {
		return gitdiff.FindPR{Seq: g.PrSeq(), Num: 7, Refresh: refresh, Right: gitdiff.RightHead}
	}
	f := found(g.TakePR(lookup(false).Found(pr, nil)))
	if last(t, g.OpenFound(f, "main"), 1) != (gitdiff.Switch{PR: pr, Right: gitdiff.RightHead}) || g.On() {
		t.Error("opened on another branch")
	}
	outs := g.OpenFound(f, "b")
	if last(t, outs, 3) != (gitdiff.ReadReview{}) || outs[0] != (gitdiff.Opened{}) || g.Pr() != pr || g.RightSide() != gitdiff.RightHead {
		t.Errorf("opened: %#v", outs)
	}
	g.Apply(loaded(g, nil, file("a.go", "modified")), "/top")
	newer := pull(7, "b")
	outs = g.OpenFound(found(g.TakePR(lookup(true).Found(newer, nil))), "main")
	if last(t, outs, 2) != (gitdiff.ReadReview{}) || g.Pr() != newer || list(g).Loading || len(g.Files()) != 1 {
		t.Errorf("looked up again: %#v", outs)
	}
	// it cannot be looked up again: the list is still read
	outs = g.TakePR(lookup(true).Found(nil, errors.New("offline")))
	if _, ok := last(t, outs, 2).(gitdiff.Read); !ok {
		t.Errorf("offline: %#v", outs)
	}
	outs = g.TakePR(lookup(false).Found(nil, errors.New("not found")))
	if n, ok := last(t, outs, 1).(gitdiff.Notice); !ok || !n.Bad {
		t.Errorf("not found: %#v", outs)
	}
	stale := lookup(false).Found(pr, nil)
	g.Close()
	if outs := g.TakePR(stale); outs != nil {
		t.Errorf("found after the mode closed: %#v", outs)
	}
}

// The pull request opens once its branch is checked out, and is looked up again
// once it is pulled. A failure is told, and one of a step left behind is not.
func TestCheckoutAndPull(t *testing.T) {
	g := closed()
	pr := pull(7, "b")
	outs := g.Checkout(pr, true, gitdiff.RightWork)
	if last(t, outs, 2) != (gitdiff.Checkout{Seq: g.PrSeq(), PR: pr, Stash: true, Right: gitdiff.RightWork}) {
		t.Fatalf("checkout: %#v", outs)
	}
	done := gitdiff.CheckedOut{Seq: g.PrSeq(), PR: pr, Right: gitdiff.RightWork, Err: nil}
	failed := gitdiff.CheckedOut{Seq: g.PrSeq(), PR: pr, Right: gitdiff.RightWork, Err: errors.New("no")}
	if last(t, g.TakeCheckout(failed, "main"), 1); g.On() {
		t.Error("opened though the checkout failed")
	}
	outs = g.TakeCheckout(done, "b")
	if n, ok := last(t, outs, 4).(gitdiff.Notice); !ok || !dicttest.Is(n.Msg, dict.Dict.DiffSwitched) || g.Pr() != pr {
		t.Errorf("checked out: %#v", outs)
	}
	outs = g.RefreshPR(true)
	if last(t, outs, 2) != (gitdiff.Pull{Seq: g.PrSeq()}) {
		t.Fatalf("pull: %#v", outs)
	}
	last(t, g.TakePull(gitdiff.Pulled{Seq: g.PrSeq(), Err: errors.New("no")}), 1)
	outs = g.TakePull(gitdiff.Pulled{Seq: g.PrSeq(), Err: nil})
	if last(t, outs, 2) != (gitdiff.FindPR{Seq: g.PrSeq(), Num: 7, Refresh: true, Right: gitdiff.RightWork}) {
		t.Errorf("pulled: %#v", outs)
	}
}

// The end of a checkout or a pull that diff mode did not wait for (it went to
// HEAD, or closed) opens nothing, but is told, and the list is read again.
func TestLateCheckoutAndPull(t *testing.T) {
	no := msg.ErrOf(msg.S("no"))
	for what, c := range map[string]struct {
		took func(g *gitdiff.State) []gitdiff.Outcome
		says any
		bad  bool
	}{
		"checkout": {
			took: func(g *gitdiff.State) []gitdiff.Outcome {
				return g.TakeCheckout(gitdiff.CheckedOut{Seq: g.PrSeq() - 1, PR: pull(7, "b"), Right: gitdiff.RightWork, Err: nil}, "b")
			},
			says: dict.Dict.DiffSwitched,
			bad:  false,
		},
		"checkout failed": {
			took: func(g *gitdiff.State) []gitdiff.Outcome {
				return g.TakeCheckout(gitdiff.CheckedOut{Seq: g.PrSeq() - 1, PR: pull(7, "b"), Right: gitdiff.RightWork, Err: no}, "main")
			},
			says: "no",
			bad:  true,
		},
		"pull": {
			took: func(g *gitdiff.State) []gitdiff.Outcome {
				return g.TakePull(gitdiff.Pulled{Seq: g.PrSeq() - 1, Err: nil})
			},
			says: dict.Dict.DiffPulled,
			bad:  false,
		},
		"pull failed": {
			took: func(g *gitdiff.State) []gitdiff.Outcome {
				return g.TakePull(gitdiff.Pulled{Seq: g.PrSeq() - 1, Err: no})
			},
			says: "no",
			bad:  true,
		},
	} {
		g := showing()
		outs := c.took(g)
		if last(t, outs, 2) != (gitdiff.Read{Gen: g.Gen(), Base: gitdiff.BaseHead, Right: gitdiff.RightWork, PR: nil}) || g.Pr() != nil {
			t.Errorf("%s, against HEAD: %#v", what, outs)
		}
		if n, ok := outs[0].(gitdiff.Notice); !ok || !dicttest.Is(n.Msg, c.says) || n.Bad != c.bad {
			t.Errorf("%s says %#v", what, outs[0])
		}
		shown := pull(9, "c")
		g.Show(gitdiff.BasePR, gitdiff.RightHead, shown)
		if outs := c.took(g); last(t, outs, 3) != (gitdiff.ReadReview{}) || g.Pr() != shown {
			t.Errorf("%s, with #9 shown: %#v", what, outs)
		}
		g.Close()
		if outs := c.took(g); !dicttest.Is(notice(t, outs), c.says) || len(outs) != 1 || g.On() {
			t.Errorf("%s, closed: %#v", what, outs)
		}
	}
}

// When the list of the pull request could not be read while it was pulled, diff
// mode compares with HEAD by the time the pull ends: there is no pull request
// to look up again, but HEAD has moved.
func TestPulledAfterTheListFailed(t *testing.T) {
	g := closed()
	g.Show(gitdiff.BasePR, gitdiff.RightWork, pull(7, "b"))
	g.RefreshPR(true)
	failed := loaded(g, errors.New("no"))
	failed.Base = gitdiff.BasePR
	if g.Apply(failed, ""); g.PrShown() {
		t.Fatal("setup: the pull request is still shown")
	}
	outs := g.TakePull(gitdiff.Pulled{Seq: g.PrSeq(), Err: nil})
	if last(t, outs, 1) != (gitdiff.Read{Gen: g.Gen(), Base: gitdiff.BaseHead, Right: gitdiff.RightWork, PR: nil}) {
		t.Errorf("pulled: %#v", outs)
	}
}

// The list is read again every third tick, and at once when a file changed.
func TestTick(t *testing.T) {
	g := closed()
	if outs := g.Tick(true); outs != nil {
		t.Errorf("closed: %#v", outs)
	}
	g = showing()
	reads := 0
	for range 6 {
		reads += len(g.Tick(false))
	}
	if reads != 2 || len(g.Tick(true)) != 1 {
		t.Errorf("read %d times in 6 ticks", reads)
	}
}

// The cursor goes to the left side only where there is one.
func TestCross(t *testing.T) {
	g := showing(file("a.go", "modified"), file("new.go", "added"))
	if turned, why := g.Cross(g.FileAt("/top/new.go"), true); turned || !dicttest.Is(why, dict.Dict.DiffNoLeft) {
		t.Errorf("a new file: %v %q", turned, why)
	}
	a := g.FileAt("/top/a.go")
	if turned, why := g.Cross(a, true); !why.IsZero() || !turned || !g.Left() {
		t.Errorf("to the left: %v %q", turned, why)
	}
	if turned, why := g.Cross(a, true); !why.IsZero() || turned {
		t.Errorf("there already: %v %q", turned, why)
	}
	if last(t, g.ToggleSplit(), 1) != (gitdiff.Follow{}) || g.Left() || g.Split() {
		t.Error("the unified diff has a left side")
	}
	if _, why := g.Cross(a, true); why.IsZero() {
		t.Error("crossed in the unified diff")
	}
}

// Enter opens a file, or opens and closes a folder; a file that is gone has
// nothing to open. A press on a row does the same.
func TestChooseInTheList(t *testing.T) {
	g := showing(file("d/x.go", "modified"), file("d/y.go", "deleted")) // d, x, y
	if g.FileAt("/top/d/y.go") != nil || g.FileAt("/top/d/x.go") == nil {
		t.Error("the files with a diff are wrong")
	}
	g.Cross(g.FileAt("/top/d/x.go"), true)
	if last(t, g.Enter(), 1) != (gitdiff.Chosen{Path: "d/x.go"}) || g.Left() {
		t.Error("the selected file is not opened on the right side")
	}
	g.Move(1)
	if !dicttest.Is(notice(t, g.Peek()), dict.Dict.DiffDeleted) {
		t.Error("a deleted file is opened")
	}
	g.Parent() // to the folder
	g.Parent() // closes it
	if folder(g) != "d" || len(g.Vis()) != 1 {
		t.Fatalf("selected %q, %d rows", folder(g), len(g.Vis()))
	}
	if g.Enter(); len(g.Vis()) != 3 {
		t.Error("Enter does not open the folder")
	}
	if outs := g.Click(0); outs != nil || len(g.Vis()) != 1 {
		t.Errorf("a press on the folder: %#v, %d rows", outs, len(g.Vis()))
	}
	g.Click(0)
	if last(t, g.Click(1), 1) != (gitdiff.Chosen{Path: "d/x.go"}) || g.Click(3) != nil {
		t.Error("a press on a file does not open it")
	}
}
