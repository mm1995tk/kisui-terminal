package state_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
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
func gitDiffApp(t *testing.T) (*editor, string) {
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
	inside(a).Desk.Diff().Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
	readChanges(a, gitdiff.BaseHead, gitdiff.RightWork, nil)
	return a, file
}

func TestDiffViewFollowsEdits(t *testing.T) {
	a, _ := gitDiffApp(t)
	tb := a.Facts().Cur.Text()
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

func openNewFile(t *testing.T, a *editor) *desk.DiffView {
	t.Helper()
	for i, f := range inside(a).Desk.Diff().Files() {
		if f.Path() == "new.txt" {
			*gitdiff.PartsForTest(inside(a).Desk.Diff()).Sel = i
		}
	}
	a.Diffs().OpenChange(inside(a).Desk.Diff().File())
	dv := a.DiffSides().DiffFor(a.Facts().Cur.Text())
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
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Base = gitdiff.BasePR
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Rev = "other"
	if dv := a.DiffSides().DiffFor(a.Facts().Cur.Text()); !dv.Single() || dv.Rev() != "other" {
		t.Errorf("view not rebuilt after switching to PR: %+v", dv)
	}
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Base = gitdiff.BaseHead
	if dv := a.DiffSides().DiffFor(a.Facts().Cur.Text()); !dv.Single() {
		t.Error("view not single after switching back to HEAD")
	}
}

func TestToggleGitDiffAndKeys(t *testing.T) {
	a, _ := gitDiffApp(t)
	inside(a).Desk.Diff().Close()
	a.Diffs().Toggle()
	if !a.Facts().DiffOn {
		t.Fatal("not on")
	}
	a.SetFocus(regions.FocusChanges)
	readChanges(a, gitdiff.BaseHead, gitdiff.RightWork, nil)
	a.HandleKey(textKey("s"))
	if inside(a).Desk.Diff().Split() {
		t.Errorf("s did not switch to unified")
	}
	a.HandleKey(textKey("j"))
	if *gitdiff.PartsForTest(inside(a).Desk.Diff()).Sel != 1 {
		t.Errorf("sel = %d", *gitdiff.PartsForTest(inside(a).Desk.Diff()).Sel)
	}
	gen := inside(a).Desk.Diff().Gen()
	if a.HandleKey(textKey("r")); inside(a).Desk.Diff().Gen() == gen {
		t.Error("r does not read the list again")
	}
	a.Diffs().Toggle()
	if a.Facts().DiffOn || a.Facts().Focus == regions.FocusChanges {
		t.Errorf("not turned off: on=%v focus=%v", a.Facts().DiffOn, a.Facts().Focus)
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
	inside(a).Desk.Diff().Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
	readChanges(a, gitdiff.BaseHead, gitdiff.RightWork, nil)

	tb := a.Facts().Cur.Text()
	tb.Preview().Restore(markdown.PreviewFull)
	if inside(a).Desk.DiffFileOf(tb) == nil || inside(a).Desk.FullPreview(tb) {
		t.Fatalf("diffFile %v fullPreview %v", inside(a).Desk.DiffFileOf(tb), inside(a).Desk.FullPreview(tb))
	}
	ver := tb.Buf.Version
	for _, k := range []string{"i", "Z"} {
		a.HandleEditKey(a.Facts().Cur.Tab, textKey(k))
	}
	if tb.Buf.Version == ver {
		t.Fatal("editing was blocked while the diff is visible")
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
	if !a.Facts().DiffOn || inside(a).Desk.Diff().Base() != gitdiff.BaseHead {
		t.Errorf(":gitdiff with the PR base shown: on=%v base=%s", a.Facts().DiffOn, inside(a).Desk.Diff().Base())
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
	if inside(a).Desk.Diff().Base() != gitdiff.BaseHead {
		t.Errorf(":gitdiff on kept base %s", inside(a).Desk.Diff().Base())
	}
	a.ExecCommand("gitdiff ")
	if !a.Facts().DiffOn || inside(a).Desk.Diff().Base() != gitdiff.BaseHead {
		t.Error(":gitdiff with HEAD shown closed it instead of reloading")
	}
	a.ExecCommand("gitdiff off")
	if a.Facts().DiffOn {
		t.Error(":gitdiff off did not close")
	}
	if effs := a.ExecCommand("pr 7"); len(effs) != 1 || inside(a).Status.Msg().String() != dict.Current().DiffFindingPR() {
		t.Errorf(":pr 7: effects %#v, the status line says %q", effs, inside(a).Status.Msg())
	}
}

// Space g h and Space g p do not close diff mode: the key of the pair shown
// reloads it, and Space g q closes it whichever pair is shown.
func TestDiffKeysReloadAndSpaceGQCloses(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.Diffs().Open(gitdiff.BaseHead)
	gen := inside(a).Desk.Diff().Gen()
	if cmd := a.Diffs().Open(gitdiff.BaseHead); cmd == nil || !a.Facts().DiffOn || inside(a).Desk.Diff().Gen() == gen {
		t.Errorf("Space g h with HEAD shown: cmd=%v on=%v gen %d→%d", cmd, a.Facts().DiffOn, gen, inside(a).Desk.Diff().Gen())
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
	if !a.Facts().DiffOn || inside(a).Desk.Diff().Base() != gitdiff.BasePR {
		t.Errorf("Space g p with the PR base shown: on=%v base=%s", a.Facts().DiffOn, inside(a).Desk.Diff().Base())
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
		state.SpaceMode(a.State, "g", "q")
		if a.Facts().DiffOn {
			t.Errorf("Space g q with %s shown did not close", base)
		}
	}
}

// The band that says HEAD has drifted from its remote takes a row of the body.
func TestTheBandOfADriftTakesARow(t *testing.T) {
	a, _ := gitDiffApp(t)
	body := a.SideBar().BodyH()
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Drift = gitdiff.HeadDrift{Ref: "origin/main", PR: false, Sync: prdata.Sync{Known: true, Ahead: 1, Behind: 0, NotFetched: false}}
	if got := a.SideBar().BodyH(); got != body-1 {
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
		inside(a).Files.Open(filepath.Join(filepath.Dir(file), "new.txt"))
		for _, tb := range inside(a).Desk.All() {
			tb.Buf.Insert("x")
		}
		gen := inside(a).Desk.Diff().Gen()
		a.Apply(func() []event.Effect { return a.ExecCommand(c.line) })
		if got := inside(a).Desk.Diff().Gen() - gen; got != c.want {
			t.Errorf(":%s: the list was read %d times, want %d", c.line, got, c.want)
		}
	}
}
