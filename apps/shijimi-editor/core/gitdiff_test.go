package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/gitdiff"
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
func gitDiffApp(t *testing.T) (*Core, string) {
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
	a.Gd.On = true
	a.Gd.Base = BaseHead
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BaseHead, nil).(ChangesLoadedMsg))
	return a, file
}

func TestDiffViewFollowsEdits(t *testing.T) {
	a, _ := gitDiffApp(t)
	tb := a.CurText()
	if dv := a.DiffFor(tb); dv.Changed[1] {
		t.Fatalf("line c should be unchanged")
	}
	tb.Buf.SetCursor(1, 0, false)
	tb.Buf.Insert("Z")
	dv := a.DiffFor(tb)
	if !dv.Changed[1] {
		t.Errorf("edited line is not marked changed: %v", dv.Changed)
	}
}

func openNewFile(t *testing.T, a *Core) *DiffView {
	t.Helper()
	for i, f := range a.Gd.Files {
		if f.Path() == "new.txt" {
			a.Gd.Sel = i
		}
	}
	a.OpenChange(a.Gd.File())
	dv := a.DiffFor(a.CurText())
	if dv == nil {
		t.Fatal("no diff view")
	}
	return dv
}

func TestSwitchingBaseRebuildsSingleView(t *testing.T) {
	a, _ := gitDiffApp(t)
	if dv := openNewFile(t, a); !dv.Single {
		t.Fatal("not single against HEAD")
	}
	a.Gd.Base = BasePR
	a.Gd.Rev = "other"
	if dv := a.DiffFor(a.CurText()); !dv.Single || dv.Rev != "other" {
		t.Errorf("view not rebuilt after switching to PR: %+v", dv)
	}
	a.Gd.Base = BaseHead
	if dv := a.DiffFor(a.CurText()); !dv.Single {
		t.Error("view not single after switching back to HEAD")
	}
}

func TestToggleGitDiffAndKeys(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.Gd.On = false
	a.ToggleGitDiff()
	if !a.Gd.On {
		t.Fatal("not on")
	}
	a.SetFocus(FocusChanges)
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BaseHead, nil).(ChangesLoadedMsg))
	a.handleChangesKey(textKey("s"))
	if a.Gd.Split {
		t.Errorf("s did not switch to unified")
	}
	a.handleChangesKey(textKey("j"))
	if a.Gd.Sel != 1 {
		t.Errorf("sel = %d", a.Gd.Sel)
	}
	a.ToggleGitDiff()
	if a.Gd.On || a.Focus == FocusChanges {
		t.Errorf("not turned off: on=%v focus=%v", a.Gd.On, a.Focus)
	}
}

func TestGitDiffCommand(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.ExecCommand("gitdiff unified")
	if a.Gd.Split {
		t.Error("unified")
	}
	a.ExecCommand("gitdiff split")
	if !a.Gd.Split {
		t.Error("split")
	}
	a.ExecCommand("gitdiff off")
	if a.Gd.On {
		t.Error("off")
	}
	a.ExecCommand("gitdiff bogus")
	if !a.Status.Err {
		t.Error("bogus accepted")
	}
}

func TestPRBaseFallsBackToHead(t *testing.T) {
	a, _ := gitDiffApp(t)
	m := ChangesLoadedMsg{
		Gen:      a.Gd.Gen,
		Base:     BasePR,
		Err:      errString("no pr"),
		Right:    "",
		Head:     "",
		Rev:      "",
		Pr:       nil,
		Files:    nil,
		Stale:    nil,
		StaleAll: false,
		Drift: HeadDrift{Ref: "", PR: false, Sync: prdata.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		}}}
	a.Gd.Base = BasePR
	a.ApplyChanges(m)
	if a.Gd.Base != BaseHead || !a.Status.Err {
		t.Errorf("base=%s msgErr=%v", a.Gd.Base, a.Status.Err)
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
	a.Gd.On = true
	a.Gd.Base = BaseHead
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BaseHead, nil).(ChangesLoadedMsg))

	tb := a.CurText()
	tb.Md.Mode = PreviewFull
	if a.DiffFileOf(tb) == nil || a.FullPreview(tb) {
		t.Fatalf("diffFile %v fullPreview %v", a.DiffFileOf(tb), a.FullPreview(tb))
	}
	ver := tb.Buf.Version
	for _, k := range []string{"i", "Z"} {
		a.HandleHelixKey(textKey(k))
	}
	if tb.Buf.Version == ver {
		t.Fatal("editing was blocked while the diff is visible")
	}
}

func TestBranchPRsPicksThePR(t *testing.T) {
	a, _ := gitDiffApp(t)
	// none: the list of every pull request is asked for
	if cmd := a.HandleEvent(branchPRsMsg{
		Seq:   a.Gd.PrSeq,
		PRs:   nil,
		Err:   nil,
		Right: "",
		Quiet: false,
	}); cmd == nil || a.Gd.Base != BaseHead || a.Pal.Open {
		t.Errorf("no PR for the branch: cmd=%v base=%s", cmd, a.Gd.Base)
	}
	// one: it is looked up at once, without a list
	seq := a.Gd.PrSeq
	if cmd := a.HandleEvent(branchPRsMsg{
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
	}); cmd == nil || a.Pal.Open || a.Gd.PrSeq == seq {
		t.Errorf("one PR: cmd=%v pal=%v", cmd, a.Pal.Open)
	}
	// several: a list of just those
	a.HandleEvent(branchPRsMsg{
		Seq: a.Gd.PrSeq,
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
	})
	if !a.Pal.Open || len(a.Pal.Rows) != 2 {
		t.Errorf("two PRs: open=%v items=%d", a.Pal.Open, len(a.Pal.Rows))
	}
	a.Pal.Close()
	// an answer for an older lookup is dropped
	if cmd := a.HandleEvent(branchPRsMsg{
		Seq: a.Gd.PrSeq - 1,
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
	}); cmd != nil {
		t.Error("stale answer used")
	}
}

func TestPRLookupFails(t *testing.T) {
	a, _ := gitDiffApp(t)
	if cmd := a.HandlePRFound(PrFoundMsg(gitdiff.FindPR{
		Seq:     a.Gd.PrSeq,
		Num:     5,
		Refresh: false,
		Right:   "",
	}.Found(nil, errString("not found")))); cmd != nil || !a.Status.Err {
		t.Errorf(":pr 5 failing: cmd=%v msgErr=%v", cmd, a.Status.Err)
	}
}

func TestStalePRLookupIsDropped(t *testing.T) {
	a, _ := gitDiffApp(t)
	cmd := a.ExecCommand("pr 0")
	if cmd == nil {
		t.Fatal("no lookup")
	}
	seq := a.Gd.PrSeq
	a.closeDiff() // Space g h before gh answers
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
	a.HandlePRFound(PrFoundMsg{
		Seq:     seq,
		Pr:      &info,
		Num:     0,
		Refresh: false,
		Right:   "",
	})
	if a.Gd.On || a.Gd.Base == BasePR {
		t.Errorf("a lookup answered after closing reopened the mode: on=%v base=%s", a.Gd.On, a.Gd.Base)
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
	a.ShowDiff(BasePR, &info)
	a.ExecCommand("gitdiff ")
	if !a.Gd.On || a.Gd.Base != BaseHead {
		t.Errorf(":gitdiff with the PR base shown: on=%v base=%s", a.Gd.On, a.Gd.Base)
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
	a.ShowDiff(BasePR, &info2)
	a.ExecCommand("gitdiff on")
	if a.Gd.Base != BaseHead {
		t.Errorf(":gitdiff on kept base %s", a.Gd.Base)
	}
	a.ExecCommand("gitdiff ")
	if !a.Gd.On || a.Gd.Base != BaseHead {
		t.Error(":gitdiff with HEAD shown closed it instead of reloading")
	}
	a.ExecCommand("gitdiff off")
	if a.Gd.On {
		t.Error(":gitdiff off did not close")
	}
}

// Space g h and Space g p do not close diff mode: the key of the pair shown
// reloads it, and Space g q closes it whichever pair is shown.
func TestDiffKeysReloadAndSpaceGQCloses(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.OpenDiff(BaseHead)
	gen := a.Gd.Gen
	if cmd := a.OpenDiff(BaseHead); cmd == nil || !a.Gd.On || a.Gd.Gen == gen {
		t.Errorf("Space g h with HEAD shown: cmd=%v on=%v gen %d→%d", cmd, a.Gd.On, gen, a.Gd.Gen)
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
	a.ShowDiff(BasePR, &info)
	a.OpenDiff(BasePR)
	if !a.Gd.On || a.Gd.Base != BasePR {
		t.Errorf("Space g p with the PR base shown: on=%v base=%s", a.Gd.On, a.Gd.Base)
	}
	for _, base := range []string{BaseHead, BasePR} {
		if base == BaseHead {
			a.ShowDiff(BaseHead, nil)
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
			a.ShowDiff(BasePR, &info2)
		}
		a.SpaceMode("g", "q")
		if a.Gd.On {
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
	a.ShowDiff(BasePR, &info)
	a.SetFocus(FocusChanges)
	a.handleChangesKey(textKey("r"))
	gen := a.Gd.Gen
	if cmd := a.HandlePRFound(PrFoundMsg(gitdiff.FindPR{
		Seq:     a.Gd.PrSeq,
		Num:     3,
		Refresh: true,
		Right:   "",
	}.Found(nil, errString("gh: offline")))); cmd == nil || a.Gd.Gen == gen || !a.Status.Err {
		t.Errorf("r without gh: cmd=%v gen %d→%d msgErr=%v", cmd, gen, a.Gd.Gen, a.Status.Err)
	}
}

// The band that says HEAD has drifted from its remote takes a row of the body.
func TestTheBandOfADriftTakesARow(t *testing.T) {
	a, _ := gitDiffApp(t)
	body := a.BodyH()
	a.Gd.Drift = HeadDrift{Ref: "origin/main", PR: false, Sync: prdata.Sync{Known: true, Ahead: 1, Behind: 0, NotFetched: false}}
	if got := a.BodyH(); got != body-1 {
		t.Errorf("%d rows with the band, %d without", got, body)
	}
}
