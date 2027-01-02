package state_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// sidesApp is prApp with work not committed yet: a.txt has its first line
// changed in the working tree (HEAD still has "linea") and u.txt is a file git
// does not track. The diff mode is the pull request's base <- working tree.
func sidesApp(t *testing.T) (*editor, string) {
	t.Helper()
	a, file := prApp(t)
	orig, _ := os.ReadFile(file)
	os.WriteFile(file, []byte("local"+strings.TrimPrefix(string(orig), "linea")), 0o644)
	os.WriteFile(filepath.Join(a.Facts().Root, "u.txt"), []byte("u\n"), 0o644)
	if err := inside(a).Desk.CurTab().Reload(); err != nil {
		t.Fatal(err)
	}
	loadSides(a)
	return a, file
}

// loadSides reads the list of the sides diff mode has now, as the answer of
// Diffs.Reload would, and ends the round (which gives the tabs their HEAD view).
func loadSides(a *editor) {
	a.Apply(func() []event.Effect {
		readChanges(a, inside(a).Desk.Diff().Base(), *gitdiff.PartsForTest(inside(a).Desk.Diff()).Right, inside(a).Desk.Diff().Pr())
		return nil
	})
}

func changedPaths(a *editor) string {
	var got []string
	for _, f := range inside(a).Desk.Diff().Files() {
		got = append(got, f.Path())
	}
	return strings.Join(got, ",")
}

// Space g x goes round PR base <- working tree, PR base <- HEAD and HEAD <-
// working tree, and each pair lists its own changes.
func TestCycleSides(t *testing.T) {
	a, _ := sidesApp(t)
	if inside(a).Desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BasePR, Right: gitdiff.RightWork}) || changedPaths(a) != "a.txt,b.txt,u.txt" {
		t.Fatalf("PR <- work: sides=%v files=%s", inside(a).Desk.Diff().Sides(), changedPaths(a))
	}
	if a.Facts().Cur.Tab.ReadOnlyShown() || a.Facts().Cur.Tab.Buf.Lines[0] == nil || string(a.Facts().Cur.Tab.Buf.Lines[0]) != "local" {
		t.Fatalf("PR <- work shows %q (read-only %v)", string(a.Facts().Cur.Tab.Buf.Lines[0]), a.Facts().Cur.Tab.ReadOnlyShown())
	}

	pressKeys(a, "space", "g", "x")
	if inside(a).Desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BasePR, Right: gitdiff.RightHead}) || !*gitdiff.PartsForTest(inside(a).Desk.Diff()).Loading {
		t.Fatalf("Space g x: sides=%v loading=%v", inside(a).Desk.Diff().Sides(), *gitdiff.PartsForTest(inside(a).Desk.Diff()).Loading)
	}
	loadSides(a)
	// what is not committed is not in the list: no u.txt
	if changedPaths(a) != "a.txt,b.txt" {
		t.Errorf("PR <- HEAD: files=%s", changedPaths(a))
	}
	h := a.Facts().Cur.Tab
	if !h.ReadOnlyShown() || string(h.Buf.Lines[0]) != "linea" || h == inside(a).Desk.CurTab() {
		t.Fatalf("PR <- HEAD shows %q (read-only %v)", string(h.Buf.Lines[0]), h.ReadOnlyShown())
	}
	if string(inside(a).Desk.CurTab().Buf.Lines[0]) != "local" {
		t.Error("the file's own buffer changed")
	}
	dv := a.DiffSides().DiffFor(h)
	if dv == nil || dv.Rows()[dv.NewRow(9)].Changed != true || dv.Rows()[dv.NewRow(0)].Changed {
		t.Error("the diff of HEAD does not mark line 10 alone")
	}

	// HEAD <- working tree
	pressKeys(a, "space", "g", "x")
	if inside(a).Desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BaseHead, Right: gitdiff.RightWork}) {
		t.Fatalf("Space g x: sides=%v", inside(a).Desk.Diff().Sides())
	}
	loadSides(a)
	if changedPaths(a) != "a.txt,u.txt" || a.Facts().Cur.Tab.ReadOnlyShown() || len(inside(a).Desk.Heads()) != 0 {
		t.Errorf("HEAD <- work: files=%s read-only=%v", changedPaths(a), a.Facts().Cur.Tab.ReadOnlyShown())
	}

	// back to the pull request: the branch's pull request is looked up first
	if cmd := a.Diffs().CycleSides(); cmd == nil || inside(a).Desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BaseHead, Right: gitdiff.RightWork}) {
		t.Fatalf("Space g x from HEAD: cmd=%v sides=%v", cmd, inside(a).Desk.Diff().Sides())
	}
	a.HandleEvent(event.PullReply{Reply: pullreq.OfBranch{
		Seq: inside(a).Desk.Diff().PrSeq(),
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
		HeadRefOid:  gitOut(t, a.Facts().Root, "rev-parse", "HEAD"),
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
		Seq:     inside(a).Desk.Diff().PrSeq(),
		Num:     7,
		Pr:      pr,
		Refresh: false,
		Right:   "",
	}})
	if inside(a).Desk.Diff().Sides() != (gitdiff.Sides{Left: gitdiff.BasePR, Right: gitdiff.RightWork}) || inside(a).Desk.Diff().Pr() != pr {
		t.Errorf("after the lookup: sides=%v pr=%v", inside(a).Desk.Diff().Sides(), inside(a).Desk.Diff().Pr())
	}
}

// The right side HEAD cannot be edited or saved; the file stays as it is.
func TestHeadSideIsReadOnly(t *testing.T) {
	a, file := sidesApp(t)
	inside(a).Regions.SetFocus(regions.FocusEditor)
	pressKeys(a, "space", "g", "x")
	loadSides(a)
	h := a.Facts().Cur.Tab
	pressKeys(a, "i", "z", "esc", "d")
	if string(h.Buf.Lines[0]) != "linea" || h.Buf.Dirty {
		t.Errorf("HEAD view edited: %q dirty=%v", string(h.Buf.Lines[0]), h.Buf.Dirty)
	}
	if !inside(a).Status.Bad() || !dicttest.In(inside(a).Status.Msg().String(), dict.Dict.DiffReadOnly) {
		t.Errorf("msg = %q", inside(a).Status.Msg().String())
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
	if len(inside(a).Desk.All()) != 0 || a.Facts().Cur.Tab != nil {
		t.Errorf("tabs left: %d", len(inside(a).Desk.All()))
	}
}

// ":w <path>" on the HEAD view is refused: no file is made, and the view
// stays the HEAD of its file, with its diff.
func TestHeadSideRefusesSaveAs(t *testing.T) {
	a, file := sidesApp(t)
	a.Diffs().CycleSides()
	loadSides(a)
	a.ExecCommand("w other.txt")
	if _, err := os.Stat(filepath.Join(a.Facts().Root, "other.txt")); err == nil {
		t.Error("other.txt was written")
	}
	if h := a.Facts().Cur.Tab; !h.ReadOnlyShown() || h.Buf.Path != file || inside(a).Desk.DiffFileOf(h) == nil {
		t.Errorf("HEAD view after :w: path=%q diff=%v", h.Buf.Path, inside(a).Desk.DiffFileOf(h) != nil)
	}
	if !inside(a).Status.Bad() || !dicttest.In(inside(a).Status.Msg().String(), dict.Dict.BufferReadOnly) {
		t.Errorf("msg = %q", inside(a).Status.Msg().String())
	}
}

// A replacement in the whole project changes the file, also while its HEAD
// view is shown in its place; the HEAD view stays as HEAD has it.
func TestReplaceWhileHeadSideShown(t *testing.T) {
	a, file := sidesApp(t)
	a.Diffs().CycleSides()
	loadSides(a)
	h := a.Facts().Cur.Tab
	hit := search.Hit{
		Path:  file,
		Row:   0,
		Line:  "local",
		Spans: [][2]int{{0, 5}},
		Repls: []string{"LOCAL"},
		New:   "",
		Skip:  false,
	}
	inside(a).Search.Res().Hits = []*search.Hit{&hit}
	a.SearchWindow().Did(inside(a).Search.ReplaceAll())
	if inside(a).Status.Bad() {
		t.Fatalf("msg = %q", inside(a).Status.Msg().String())
	}
	if got := string(inside(a).Desk.CurTab().Buf.Lines[0]); got != "LOCAL" {
		t.Errorf("the file's line = %q", got)
	}
	if got := string(h.Buf.Lines[0]); got != "linea" || h.Buf.Refused {
		t.Errorf("the HEAD view: %q refused=%v", got, h.Buf.Refused)
	}
}

// HEAD on the right is refused edits like the left side of a diff, and insert
// mode ends when the side typed in becomes HEAD.
func TestHeadCannotBeEdited(t *testing.T) {
	a, _ := sidesApp(t)
	pressKeys(a, "i")
	if inside(a).EditKeys.Mode() != editkeys.Insert {
		t.Fatal("setup: i does not begin to insert in the working tree")
	}
	a.Apply(func() []event.Effect { return a.Diffs().CycleSides() })
	loadSides(a)
	if !a.Facts().Cur.Tab.ReadOnlyShown() || inside(a).EditKeys.Mode() != editkeys.Normal {
		t.Fatalf("HEAD shown: %v, mode %v", a.Facts().Cur.Tab.ReadOnlyShown(), inside(a).EditKeys.Mode())
	}
	file := inside(a).Desk.CurTab().Buf.Text()
	checkRefused(t, a, a.Facts().Cur.Tab, dict.Current().DiffReadOnly())
	a.Update(keys.Paste{Content: "pasted"})
	if got := inside(a).Status.Msg().String(); got != dict.Current().DiffReadOnly() {
		t.Errorf("paste: the status line says %q", got)
	}
	if got := inside(a).Desk.CurTab().Buf.Text(); got != file {
		t.Errorf("the file changed: %q", got)
	}
}
