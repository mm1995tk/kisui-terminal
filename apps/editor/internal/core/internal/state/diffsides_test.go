package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// sidesApp is prApp with work not committed yet: a.txt has its first line
// changed in the working tree (HEAD still has "linea") and u.txt is a file git
// does not track. The diff mode is the pull request's base <- working tree.
func sidesApp(t *testing.T) (*State, string) {
	t.Helper()
	a, file := prApp(t)
	orig, _ := os.ReadFile(file)
	os.WriteFile(file, []byte("local"+strings.TrimPrefix(string(orig), "linea")), 0o644)
	os.WriteFile(filepath.Join(a.root, "u.txt"), []byte("u\n"), 0o644)
	if err := a.desk.CurTab().Reload(); err != nil {
		t.Fatal(err)
	}
	loadSides(a)
	return a, file
}

// loadSides reads the list of the sides diff mode has now, as the answer of
// Diffs.Reload would, and ends the round (which gives the tabs their HEAD view).
func loadSides(a *State) {
	a.Apply(func() []event.Effect {
		readChanges(a, a.desk.Diff().Base(), *gitdiff.PartsForTest(a.desk.Diff()).Right, a.desk.Diff().Pr())
		return nil
	})
}

func changedPaths(a *State) string {
	var got []string
	for _, f := range a.desk.Diff().Files() {
		got = append(got, f.Path())
	}
	return strings.Join(got, ",")
}

// Space g x goes round PR base <- working tree, PR base <- HEAD and HEAD <-
// working tree, and each pair lists its own changes.
func TestCycleSides(t *testing.T) {
	a, _ := sidesApp(t)
	if a.desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BasePR, Right: gitdiff.RightWork}) || changedPaths(a) != "a.txt,b.txt,u.txt" {
		t.Fatalf("PR <- work: sides=%v files=%s", a.desk.Diff().Sides(), changedPaths(a))
	}
	if a.desk.Cur().ReadOnlyShown() || a.desk.Cur().Buf.Lines[0] == nil || string(a.desk.Cur().Buf.Lines[0]) != "local" {
		t.Fatalf("PR <- work shows %q (read-only %v)", string(a.desk.Cur().Buf.Lines[0]), a.desk.Cur().ReadOnlyShown())
	}

	pressKeys(a, "space", "g", "x")
	if a.desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BasePR, Right: gitdiff.RightHead}) || !*gitdiff.PartsForTest(a.desk.Diff()).Loading {
		t.Fatalf("Space g x: sides=%v loading=%v", a.desk.Diff().Sides(), *gitdiff.PartsForTest(a.desk.Diff()).Loading)
	}
	loadSides(a)
	// what is not committed is not in the list: no u.txt
	if changedPaths(a) != "a.txt,b.txt" {
		t.Errorf("PR <- HEAD: files=%s", changedPaths(a))
	}
	h := a.desk.Cur()
	if !h.ReadOnlyShown() || string(h.Buf.Lines[0]) != "linea" || h == a.desk.CurTab() {
		t.Fatalf("PR <- HEAD shows %q (read-only %v)", string(h.Buf.Lines[0]), h.ReadOnlyShown())
	}
	if string(a.desk.CurTab().Buf.Lines[0]) != "local" {
		t.Error("the file's own buffer changed")
	}
	dv := a.DiffSides().DiffFor(h)
	if dv == nil || dv.Rows()[dv.NewRow(9)].Changed != true || dv.Rows()[dv.NewRow(0)].Changed {
		t.Error("the diff of HEAD does not mark line 10 alone")
	}

	// HEAD <- working tree
	pressKeys(a, "space", "g", "x")
	if a.desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BaseHead, Right: gitdiff.RightWork}) {
		t.Fatalf("Space g x: sides=%v", a.desk.Diff().Sides())
	}
	loadSides(a)
	if changedPaths(a) != "a.txt,u.txt" || a.desk.Cur().ReadOnlyShown() || len(a.desk.Heads()) != 0 {
		t.Errorf("HEAD <- work: files=%s read-only=%v", changedPaths(a), a.desk.Cur().ReadOnlyShown())
	}

	// back to the pull request: the branch's pull request is looked up first
	if cmd := a.Diffs().CycleSides(); cmd == nil || a.desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BaseHead, Right: gitdiff.RightWork}) {
		t.Fatalf("Space g x from HEAD: cmd=%v sides=%v", cmd, a.desk.Diff().Sides())
	}
	a.HandleEvent(event.PullReply{Reply: pullreq.OfBranch{
		Seq: a.desk.Diff().PrSeq(),
		PRs: []prdata.Summary{{
			Number:      7,
			ID:          "",
			Title:       "",
			HeadRefName: "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
		}},
		Quiet: true,
		Err:   nil,
		Right: "",
	}})
	info := prdata.Info{
		ID:          "PR_1",
		Number:      7,
		State:       "OPEN",
		BaseRefName: "main",
		HeadRefName: "feature",
		HeadRefOid:  gitOut(t, a.root, "rev-parse", "HEAD"),
		Title:       "",
		URL:         "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	a.HandleEvent(event.PullReply{Reply: pullreq.Found{
		Seq:     a.desk.Diff().PrSeq(),
		Num:     7,
		Pr:      pr,
		Refresh: false,
		Right:   "",
	}})
	if a.desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BasePR, Right: gitdiff.RightWork}) || a.desk.Diff().Pr() != pr {
		t.Errorf("after the lookup: sides=%v pr=%v", a.desk.Diff().Sides(), a.desk.Diff().Pr())
	}
}

// Without a pull request of the branch, Space g x stays at HEAD <- working tree
// and says why.
func TestCycleSidesWithoutPR(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.Diffs().CycleSides()
	if a.HandleEvent(event.PullReply{Reply: pullreq.OfBranch{
		Seq:   a.desk.Diff().PrSeq(),
		Quiet: true,
		PRs:   nil,
		Err:   nil,
		Right: "",
	}}) != nil {
		t.Error("the list of every pull request was asked for")
	}
	if a.desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BaseHead, Right: gitdiff.RightWork}) || !dicttest.In(a.status.Msg().String(), dict.Dict.DiffNoBranchPRHead) {
		t.Errorf("sides=%v msg=%q", a.desk.Diff().Sides(), a.status.Msg().String())
	}
}

// The right side HEAD cannot be edited or saved; the file stays as it is.
func TestHeadSideIsReadOnly(t *testing.T) {
	a, file := sidesApp(t)
	a.regions.SetFocus(regions.FocusEditor)
	pressKeys(a, "space", "g", "x")
	loadSides(a)
	h := a.desk.Cur()
	pressKeys(a, "i", "z", "esc", "d")
	if string(h.Buf.Lines[0]) != "linea" || h.Buf.Dirty {
		t.Errorf("HEAD view edited: %q dirty=%v", string(h.Buf.Lines[0]), h.Buf.Dirty)
	}
	if !a.status.Bad() || !dicttest.In(a.status.Msg().String(), dict.Dict.DiffReadOnly) {
		t.Errorf("msg = %q", a.status.Msg().String())
	}
	a.Update(keys.Key{
		Code:        's',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if got, _ := os.ReadFile(file); !strings.HasPrefix(string(got), "local") {
		t.Errorf("the file was written: %q", got)
	}
	// closing closes the file's tab, not the view
	a.Closing().Close(true)
	if len(a.desk.All()) != 0 || a.desk.Cur() != nil {
		t.Errorf("tabs left: %d", len(a.desk.All()))
	}
}

// ":w <path>" on the HEAD view is refused: no file is made, and the view
// stays the HEAD of its file, with its diff.
func TestHeadSideRefusesSaveAs(t *testing.T) {
	a, file := sidesApp(t)
	a.Diffs().CycleSides()
	loadSides(a)
	a.ExecCommand("w other.txt")
	if _, err := os.Stat(filepath.Join(a.root, "other.txt")); err == nil {
		t.Error("other.txt was written")
	}
	if h := a.desk.Cur(); !h.ReadOnlyShown() || h.Buf.Path != file || a.desk.DiffFileOf(h) == nil {
		t.Errorf("HEAD view after :w: path=%q diff=%v", h.Buf.Path, a.desk.DiffFileOf(h) != nil)
	}
	if !a.status.Bad() || !dicttest.In(a.status.Msg().String(), dict.Dict.BufferReadOnly) {
		t.Errorf("msg = %q", a.status.Msg().String())
	}
}

// A replacement in the whole project changes the file, also while its HEAD
// view is shown in its place; the HEAD view stays as HEAD has it.
func TestReplaceWhileHeadSideShown(t *testing.T) {
	a, file := sidesApp(t)
	a.Diffs().CycleSides()
	loadSides(a)
	h := a.desk.Cur()
	hit := search.Hit{
		Path:  file,
		Row:   0,
		Line:  "local",
		Spans: [][2]int{{0, 5}},
		Repls: []string{"LOCAL"},
		New:   "",
		Skip:  false,
	}
	a.search.Res().Hits = []*search.Hit{&hit}
	a.SearchWindow().Did(a.search.ReplaceAll())
	if a.status.Bad() {
		t.Fatalf("msg = %q", a.status.Msg().String())
	}
	if got := string(a.desk.CurTab().Buf.Lines[0]); got != "LOCAL" {
		t.Errorf("the file's line = %q", got)
	}
	if got := string(h.Buf.Lines[0]); got != "linea" || h.Buf.Refused {
		t.Errorf("the HEAD view: %q refused=%v", got, h.Buf.Refused)
	}
}

// The pull request looked up opens with the right side its lookup asked for
// (":gitdiff pr-head": HEAD), carried in the answer.
func TestPRFoundOpensWithItsRightSide(t *testing.T) {
	a, _ := gitDiffApp(t)
	gitIn(t, a.root, "checkout", "-q", "-b", "feature")
	pullreq.PartsForTest(&a.pulls).Repo.ReadBranch(a.root)
	a.ExecCommand("gitdiff pr-head")
	info := prdata.Info{
		Number:      7,
		BaseRefName: "HEAD",
		HeadRefName: "feature",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	a.HandleEvent(event.PullReply{Reply: pullreq.Found{
		Seq:     a.desk.Diff().PrSeq(),
		Num:     7,
		Right:   gitdiff.RightHead,
		Pr:      pr,
		Refresh: false,
	}})
	if a.desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BasePR, Right: gitdiff.RightHead}) {
		t.Errorf("sides = %v", a.desk.Diff().Sides())
	}
	a.HandleEvent(event.PullReply{Reply: pullreq.Found{
		Seq:     a.desk.Diff().PrSeq(),
		Num:     7,
		Pr:      pr,
		Refresh: false,
		Right:   "",
	}})
	if a.desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BasePR, Right: gitdiff.RightWork}) {
		t.Errorf("no Right: sides = %v", a.desk.Diff().Sides())
	}
}

// HEAD on the right is refused edits like the left side of a diff, and insert
// mode ends when the side typed in becomes HEAD.
func TestHeadCannotBeEdited(t *testing.T) {
	a, _ := sidesApp(t)
	pressKeys(a, "i")
	if a.editKeys.Mode() != editkeys.Insert {
		t.Fatal("setup: i does not begin to insert in the working tree")
	}
	a.Apply(func() []event.Effect { return a.Diffs().CycleSides() })
	loadSides(a)
	if !a.desk.Cur().ReadOnlyShown() || a.editKeys.Mode() != editkeys.Normal {
		t.Fatalf("HEAD shown: %v, mode %v", a.desk.Cur().ReadOnlyShown(), a.editKeys.Mode())
	}
	file := a.desk.CurTab().Buf.Text()
	checkRefused(t, a, a.desk.Cur(), dict.Current().DiffReadOnly())
	a.Update(keys.Paste{Content: "pasted"})
	if got := a.status.Msg().String(); got != dict.Current().DiffReadOnly() {
		t.Errorf("paste: the status line says %q", got)
	}
	if got := a.desk.CurTab().Buf.Text(); got != file {
		t.Errorf("the file changed: %q", got)
	}
}
