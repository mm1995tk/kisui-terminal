package state

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// gitDiffApp makes a repository with a committed file a.txt (a..e) whose
// working copy has "b" removed and "x" added after "d", plus an untracked file.
func gitDiffApp(t *testing.T) (*State, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte("a\nb\nc\nd\ne\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	os.WriteFile(file, []byte("a\nc\nd\nx\ne\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("n1\nn2\n"), 0o644)
	a := newCoreAt(dir, file)
	resized(a, 100, 30)
	a.desk.Diff().Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
	readChanges(a, gitdiff.BaseHead, gitdiff.RightWork, nil)
	return a, file
}

func TestDiffViewFollowsEdits(t *testing.T) {
	a, _ := gitDiffApp(t)
	tb := a.desk.CurText()
	if dv := a.DiffSides().DiffFor(tb); dv.Changed()[1] {
		t.Fatalf("line c should be unchanged")
	}
	tb.Buf.SetCursor(1, 0, false)
	tb.Buf.Insert("Z")
	dv := a.DiffSides().DiffFor(tb)
	if !dv.Changed()[1] {
		t.Errorf("edited line is not marked changed: %v", dv.Changed())
	}
}

func openNewFile(t *testing.T, a *State) *desk.DiffView {
	t.Helper()
	for i, f := range a.desk.Diff().Files() {
		if f.Path() == "new.txt" {
			*gitdiff.PartsForTest(a.desk.Diff()).Sel = i
		}
	}
	a.Diffs().OpenChange(a.desk.Diff().File())
	dv := a.DiffSides().DiffFor(a.desk.CurText())
	if dv == nil {
		t.Fatal("no diff view")
	}
	return dv
}

func TestSwitchingBaseRebuildsSingleView(t *testing.T) {
	a, _ := gitDiffApp(t)
	if dv := openNewFile(t, a); !dv.Single() {
		t.Fatal("not single against HEAD")
	}
	*gitdiff.PartsForTest(a.desk.Diff()).Base = gitdiff.BasePR
	*gitdiff.PartsForTest(a.desk.Diff()).Rev = "other"
	if dv := a.DiffSides().DiffFor(a.desk.CurText()); !dv.Single() || dv.Rev() != "other" {
		t.Errorf("view not rebuilt after switching to PR: %+v", dv)
	}
	*gitdiff.PartsForTest(a.desk.Diff()).Base = gitdiff.BaseHead
	if dv := a.DiffSides().DiffFor(a.desk.CurText()); !dv.Single() {
		t.Error("view not single after switching back to HEAD")
	}
}

func TestToggleGitDiffAndKeys(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.desk.Diff().Close()
	a.Diffs().Toggle()
	if !a.desk.Diff().On() {
		t.Fatal("not on")
	}
	a.SetFocus(regions.FocusChanges)
	readChanges(a, gitdiff.BaseHead, gitdiff.RightWork, nil)
	a.handleChangesKey(textKey("s"))
	if a.desk.Diff().Split() {
		t.Errorf("s did not switch to unified")
	}
	a.handleChangesKey(textKey("j"))
	if *gitdiff.PartsForTest(a.desk.Diff()).Sel != 1 {
		t.Errorf("sel = %d", *gitdiff.PartsForTest(a.desk.Diff()).Sel)
	}
	a.Diffs().Toggle()
	if a.desk.Diff().On() || a.regions.Focus() == regions.FocusChanges {
		t.Errorf("not turned off: on=%v focus=%v", a.desk.Diff().On(), a.regions.Focus())
	}
}

func TestGitDiffCommand(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.ExecCommand("gitdiff unified")
	if a.desk.Diff().Split() {
		t.Error("unified")
	}
	a.ExecCommand("gitdiff split")
	if !a.desk.Diff().Split() {
		t.Error("split")
	}
	a.ExecCommand("gitdiff off")
	if a.desk.Diff().On() {
		t.Error("off")
	}
	a.ExecCommand("gitdiff bogus")
	if !a.status.Bad() {
		t.Error("bogus accepted")
	}
}

func TestFullPreviewDoesNotBlockEditingInGitDiff(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	file := filepath.Join(dir, "a.md")
	os.WriteFile(file, []byte("a\nb\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	os.WriteFile(file, []byte("a\nc\n"), 0o644)
	a := newCoreAt(dir, file)
	resized(a, 100, 30)
	a.desk.Diff().Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
	readChanges(a, gitdiff.BaseHead, gitdiff.RightWork, nil)

	tb := a.desk.CurText()
	tb.Preview().Restore(markdown.PreviewFull)
	if a.desk.DiffFileOf(tb) == nil || a.desk.FullPreview(tb) {
		t.Fatalf("diffFile %v fullPreview %v", a.desk.DiffFileOf(tb), a.desk.FullPreview(tb))
	}
	ver := tb.Buf.Version
	for _, k := range []string{"i", "Z"} {
		a.HandleEditKey(a.desk.Cur(), textKey(k))
	}
	if tb.Buf.Version == ver {
		t.Fatal("editing was blocked while the diff is visible")
	}
}

func TestBranchPRsPicksThePR(t *testing.T) {
	a, _ := gitDiffApp(t)
	// none: the list of every pull request is asked for
	if cmd := a.HandleEvent(event.PullReply{Reply: pullreq.OfBranch{
		Seq:   a.desk.Diff().PrSeq(),
		PRs:   nil,
		Err:   nil,
		Right: "",
		Quiet: false,
	}}); cmd == nil || a.desk.Diff().Base() != gitdiff.BaseHead || a.pal.Open() {
		t.Errorf("no PR for the branch: cmd=%v base=%s", cmd, a.desk.Diff().Base())
	}
	// one: it is looked up at once, without a list
	seq := a.desk.Diff().PrSeq()
	if cmd := a.HandleEvent(event.PullReply{Reply: pullreq.OfBranch{
		Seq: seq,
		PRs: []prdata.Summary{{
			Number:      4,
			ID:          "",
			Title:       "",
			HeadRefName: "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
		}},
		Err:   nil,
		Right: "",
		Quiet: false,
	}}); cmd == nil || a.pal.Open() || a.desk.Diff().PrSeq() == seq {
		t.Errorf("one PR: cmd=%v pal=%v", cmd, a.pal.Open())
	}
	// several: a list of just those
	a.HandleEvent(event.PullReply{Reply: pullreq.OfBranch{
		Seq: a.desk.Diff().PrSeq(),
		PRs: []prdata.Summary{{
			Number:      4,
			ID:          "",
			Title:       "",
			HeadRefName: "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
		}, {
			Number:      5,
			ID:          "",
			Title:       "",
			HeadRefName: "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
		}},
		Err:   nil,
		Right: "",
		Quiet: false,
	}})
	if !a.pal.Open() || len(a.pal.Rows()) != 2 {
		t.Errorf("two PRs: open=%v items=%d", a.pal.Open(), len(a.pal.Rows()))
	}
	a.pal.Close()
	// an answer for an older lookup is dropped
	if cmd := a.HandleEvent(event.PullReply{Reply: pullreq.OfBranch{
		Seq: a.desk.Diff().PrSeq() - 1,
		PRs: []prdata.Summary{{
			Number:      4,
			ID:          "",
			Title:       "",
			HeadRefName: "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
		}},
		Err:   nil,
		Right: "",
		Quiet: false,
	}}); cmd != nil {
		t.Error("stale answer used")
	}
}

func TestStalePRLookupIsDropped(t *testing.T) {
	a, _ := gitDiffApp(t)
	cmd := a.ExecCommand("pr 0")
	if cmd == nil {
		t.Fatal("no lookup")
	}
	seq := a.desk.Diff().PrSeq()
	a.comparing().DiffDid(a.desk.Diff().Close()) // Space g h before gh answers
	info := prdata.Info{
		Number:      3,
		BaseRefName: "main",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	a.HandleEvent(event.PullReply{Reply: pullreq.Found{
		Seq:     seq,
		Pr:      &info,
		Num:     0,
		Refresh: false,
		Right:   "",
	}})
	if a.desk.Diff().On() || a.desk.Diff().Base() == gitdiff.BasePR {
		t.Errorf("a lookup answered after closing reopened the mode: on=%v base=%s", a.desk.Diff().On(), a.desk.Diff().Base())
	}
}

func TestGitDiffCommandComparesWithHead(t *testing.T) {
	a, _ := gitDiffApp(t)
	info := prdata.Info{
		Number:      3,
		BaseRefName: "main",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	a.Diffs().Show(gitdiff.BasePR, &info)
	a.ExecCommand("gitdiff ")
	if !a.desk.Diff().On() || a.desk.Diff().Base() != gitdiff.BaseHead {
		t.Errorf(":gitdiff with the PR base shown: on=%v base=%s", a.desk.Diff().On(), a.desk.Diff().Base())
	}
	info2 := prdata.Info{
		Number:      3,
		BaseRefName: "main",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	a.Diffs().Show(gitdiff.BasePR, &info2)
	a.ExecCommand("gitdiff on")
	if a.desk.Diff().Base() != gitdiff.BaseHead {
		t.Errorf(":gitdiff on kept base %s", a.desk.Diff().Base())
	}
	a.ExecCommand("gitdiff ")
	if !a.desk.Diff().On() || a.desk.Diff().Base() != gitdiff.BaseHead {
		t.Error(":gitdiff with HEAD shown closed it instead of reloading")
	}
	a.ExecCommand("gitdiff off")
	if a.desk.Diff().On() {
		t.Error(":gitdiff off did not close")
	}
}

// Space g h and Space g p do not close diff mode: the key of the pair shown
// reloads it, and Space g q closes it whichever pair is shown.
func TestDiffKeysReloadAndSpaceGQCloses(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.Diffs().Open(gitdiff.BaseHead)
	gen := a.desk.Diff().Gen()
	if cmd := a.Diffs().Open(gitdiff.BaseHead); cmd == nil || !a.desk.Diff().On() || a.desk.Diff().Gen() == gen {
		t.Errorf("Space g h with HEAD shown: cmd=%v on=%v gen %d→%d", cmd, a.desk.Diff().On(), gen, a.desk.Diff().Gen())
	}
	info := prdata.Info{
		Number:      3,
		BaseRefName: "main",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	a.Diffs().Show(gitdiff.BasePR, &info)
	a.Diffs().Open(gitdiff.BasePR)
	if !a.desk.Diff().On() || a.desk.Diff().Base() != gitdiff.BasePR {
		t.Errorf("Space g p with the PR base shown: on=%v base=%s", a.desk.Diff().On(), a.desk.Diff().Base())
	}
	for _, base := range []string{gitdiff.BaseHead, gitdiff.BasePR} {
		if base == gitdiff.BaseHead {
			a.Diffs().Show(gitdiff.BaseHead, nil)
		} else {
			info2 := prdata.Info{
				Number:      3,
				BaseRefName: "main",
				ID:          "",
				Title:       "",
				URL:         "",
				HeadRefOid:  "",
				HeadRefName: "",
				State:       "",
				IsDraft:     false,
				Author: struct {
					Login string "json:\"login\""
				}{Login: ""},
				Host: "",
			}
			a.Diffs().Show(gitdiff.BasePR, &info2)
		}
		SpaceMode(a, "g", "q")
		if a.desk.Diff().On() {
			t.Errorf("Space g q with %s shown did not close", base)
		}
	}
}

func TestReloadWithoutGhStillUpdatesList(t *testing.T) {
	a, _ := gitDiffApp(t)
	info := prdata.Info{
		Number:      3,
		BaseRefName: "main",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	a.Diffs().Show(gitdiff.BasePR, &info)
	a.SetFocus(regions.FocusChanges)
	a.handleChangesKey(textKey("r"))
	gen := a.desk.Diff().Gen()
	if cmd := a.HandleEvent(event.PullReply{Reply: pullreq.Found(gitdiff.FindPR{
		Seq:     a.desk.Diff().PrSeq(),
		Num:     3,
		Refresh: true,
		Right:   "",
	}.Found(nil, errString("gh: offline")))}); cmd == nil || a.desk.Diff().Gen() == gen || !a.status.Bad() {
		t.Errorf("r without gh: cmd=%v gen %d→%d msgErr=%v", cmd, gen, a.desk.Diff().Gen(), a.status.Bad())
	}
}

// The band that says HEAD has drifted from its remote takes a row of the body.
func TestTheBandOfADriftTakesARow(t *testing.T) {
	a, _ := gitDiffApp(t)
	body := a.SideBar().bodyH()
	*gitdiff.PartsForTest(a.desk.Diff()).Drift = gitdiff.HeadDrift{Ref: "origin/main", PR: false, Sync: prdata.Sync{Known: true, Ahead: 1, Behind: 0, NotFetched: false}}
	if got := a.SideBar().bodyH(); got != body-1 {
		t.Errorf("%d rows with the band, %d without", got, body)
	}
}

// The list of changes is read again once after files are written, however they were, and
// not when none was.
func TestSavingReadsTheChangesOnce(t *testing.T) {
	for _, c := range []struct {
		line string
		want int
	}{
		{line: "w", want: 1},
		{line: "wa", want: 1},
		{line: "only", want: 0},
	} {
		a, file := gitDiffApp(t)
		a.files().Open(filepath.Join(filepath.Dir(file), "new.txt"))
		for _, tb := range a.desk.All() {
			tb.Buf.Insert("x")
		}
		gen := a.desk.Diff().Gen()
		a.Apply(func() []event.Effect { return a.ExecCommand(c.line) })
		if got := a.desk.Diff().Gen() - gen; got != c.want {
			t.Errorf(":%s: the list was read %d times, want %d", c.line, got, c.want)
		}
	}
}
