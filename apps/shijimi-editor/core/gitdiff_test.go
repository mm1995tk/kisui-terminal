package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/diff"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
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

func TestLoadChangesListsModifiedAndUntracked(t *testing.T) {
	a, _ := gitDiffApp(t)
	var got []string
	for _, f := range a.Gd.Files {
		got = append(got, f.Path()+":"+f.Status)
	}
	if strings.Join(got, ",") != "a.txt:modified,new.txt:added" {
		t.Errorf("files = %v", got)
	}
}

func TestDiffViewRows(t *testing.T) {
	a, _ := gitDiffApp(t)
	tb := a.CurText()
	dv := a.DiffFor(tb)
	if dv == nil {
		t.Fatal("no diff view for a changed file")
	}
	// split: a | (b -> -) | c d | (- -> x) | e
	want := []gitdiff.Row{{
		Old:     0,
		New:     0,
		Changed: false,
		Hunk:    gitdiff.HunkNone,
		Note:    false,
		NoteOf:  0,
		Bubble:  false,
	}, {
		Old:     1,
		New:     -1,
		Changed: true,
		Hunk:    gitdiff.HunkDel,
		Note:    false,
		NoteOf:  0,
		Bubble:  false,
	}, {
		Old:     2,
		New:     1,
		Changed: false,
		Hunk:    gitdiff.HunkNone,
		Note:    false,
		NoteOf:  0,
		Bubble:  false,
	}, {
		Old:     3,
		New:     2,
		Changed: false,
		Hunk:    gitdiff.HunkNone,
		Note:    false,
		NoteOf:  0,
		Bubble:  false,
	}, {
		Old:     -1,
		New:     3,
		Changed: true,
		Hunk:    gitdiff.HunkAdd,
		Note:    false,
		NoteOf:  0,
		Bubble:  false,
	}, {
		Old:     4,
		New:     4,
		Changed: false,
		Hunk:    gitdiff.HunkNone,
		Note:    false,
		NoteOf:  0,
		Bubble:  false,
	}, {
		Old:     5,
		New:     5,
		Changed: false,
		Hunk:    gitdiff.HunkNone,
		Note:    false,
		NoteOf:  0,
		Bubble:  false,
	}}
	if len(dv.Rows) != len(want) {
		t.Fatalf("split rows = %v", dv.Rows)
	}
	for i := range want {
		if dv.Rows[i] != want[i] {
			t.Errorf("split row %d = %v, want %v", i, dv.Rows[i], want[i])
		}
	}
	a.Gd.Split = false
	dv = a.DiffFor(tb)
	if len(dv.Rows) != 7 || dv.Rows[1] != (gitdiff.Row{
		Old:     1,
		New:     -1,
		Changed: true,
		Hunk:    gitdiff.HunkDel,
		Note:    false,
		NoteOf:  0,
		Bubble:  false,
	}) || dv.Rows[4] != (gitdiff.Row{
		Old:     -1,
		New:     3,
		Changed: true,
		Hunk:    gitdiff.HunkAdd,
		Note:    false,
		NoteOf:  0,
		Bubble:  false,
	}) {
		t.Errorf("unified rows = %v", dv.Rows)
	}
	if !dv.Changed[3] || dv.Changed[0] {
		t.Errorf("changed = %v", dv.Changed)
	}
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
	a.gitDiffCommand("unified")
	if a.Gd.Split {
		t.Error("unified")
	}
	a.gitDiffCommand("split")
	if !a.Gd.Split {
		t.Error("split")
	}
	a.gitDiffCommand("off")
	if a.Gd.On {
		t.Error("off")
	}
	a.gitDiffCommand("bogus")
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
	if a.Gd.FileOf(tb) == nil || a.FullPreview(tb) {
		t.Fatalf("diffFile %v fullPreview %v", a.Gd.FileOf(tb), a.FullPreview(tb))
	}
	ver := tb.Buf.Version
	for _, k := range []string{"i", "Z"} {
		a.HandleHelixKey(textKey(k))
	}
	if tb.Buf.Version == ver {
		t.Fatal("editing was blocked while the diff is visible")
	}
}

func TestChangeTreeJoinsSingleChildFolders(t *testing.T) {
	var files []*diff.File
	for _, p := range []string{"internal/diff/inline.go", "README.md", "cmd/shj/main.go", "internal/config/config.go", "internal/ui/a.go", "internal/ui/b/c.go"} {
		file2 := diff.File{
			NewPath: p,
			OldPath: "",
			Status:  "",
			Hunks:   nil,
			Added:   0,
			Deleted: 0,
		}
		files = append(files, &file2)
	}
	ordered, rows := gitdiff.ChangeTree(files)
	var got []string
	for _, r := range rows {
		s := strings.Repeat("  ", r.Depth) + r.Name
		if r.File < 0 {
			s += "/"
		} else if ordered[r.File].Path() == "" {
			t.Errorf("row %q has no file", r.Name)
		}
		got = append(got, s)
	}
	want := []string{
		"cmd/shj/", "  main.go",
		"internal/", "  config/", "    config.go", "  diff/", "    inline.go", "  ui/", "    b/", "      c.go", "    a.go",
		"README.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// files are in the order of the rows, so j/k follows the tree
	var paths []string
	for _, f := range ordered {
		paths = append(paths, f.Path())
	}
	if want := "cmd/shj/main.go,internal/config/config.go,internal/diff/inline.go,internal/ui/b/c.go,internal/ui/a.go,README.md"; strings.Join(paths, ",") != want {
		t.Errorf("order = %v", paths)
	}
}

func TestChangesWheelKeepsSelectionOnScreen(t *testing.T) {
	gitDiff2 := gitDiff{
		On:       false,
		Base:     "",
		Right:    "",
		Head:     "",
		Rev:      "",
		Pr:       nil,
		Split:    false,
		Left:     false,
		Files:    nil,
		Rows:     nil,
		ByAbs:    nil,
		Sel:      0,
		SelDir:   "",
		Closed:   nil,
		Scroll:   0,
		Loading:  false,
		Err:      msg.Msg{Key: "", Args: nil},
		Gen:      0,
		Ticks:    0,
		PrSeq:    0,
		Stale:    nil,
		StaleAll: false,
		Drift: HeadDrift{Ref: "", PR: false, Sync: prdata.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		}},
		Rv: gitdiff.Review{
			Num:     0,
			Threads: nil,
			Pending: nil,
			Viewed:  nil,
			Sync: prdata.Sync{
				Known:      false,
				Ahead:      0,
				Behind:     0,
				NotFetched: false,
			},
			Seq: 0,
		}}
	g := &gitDiff2
	var files []*diff.File
	for i := range 10 {
		file := diff.File{
			NewPath: fmt.Sprintf("d%d/f.go", i),
			OldPath: "",
			Status:  "",
			Hunks:   nil,
			Added:   0,
			Deleted: 0,
		}
		files = append(files, &file)
	}
	g.Files, g.Rows = gitdiff.ChangeTree(files) // folder, file, folder, file, ...
	g.Scroll = 6
	g.KeepSelVisible(3)
	if r := g.SelRow(); r < 6 || r > 8 {
		t.Errorf("scrolled down: row %d", r)
	}
	g.SelectRow(g.RowOf(9))
	g.Scroll = 0
	g.KeepSelVisible(3)
	if r := g.SelRow(); r > 2 {
		t.Errorf("scrolled up: row %d", r)
	}
}

func TestBranchPRsPicksThePR(t *testing.T) {
	a, _ := gitDiffApp(t)
	// none: the list of every pull request is asked for
	if cmd := a.handleBranchPRs(branchPRsMsg{
		seq:   a.Gd.PrSeq,
		prs:   nil,
		err:   nil,
		right: "",
		quiet: false,
	}); cmd == nil || a.Gd.Base != BaseHead || a.Pal.Open {
		t.Errorf("no PR for the branch: cmd=%v base=%s", cmd, a.Gd.Base)
	}
	// one: it is looked up at once, without a list
	seq := a.Gd.PrSeq
	if cmd := a.handleBranchPRs(branchPRsMsg{
		seq: seq,
		prs: []prdata.Summary{{
			Number:      4,
			ID:          "",
			Title:       "",
			HeadRefName: "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
		}},
		err:   nil,
		right: "",
		quiet: false,
	}); cmd == nil || a.Pal.Open || a.Gd.PrSeq == seq {
		t.Errorf("one PR: cmd=%v pal=%v", cmd, a.Pal.Open)
	}
	// several: a list of just those
	a.handleBranchPRs(branchPRsMsg{
		seq: a.Gd.PrSeq,
		prs: []prdata.Summary{{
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
		err:   nil,
		right: "",
		quiet: false,
	})
	if !a.Pal.Open || len(a.Pal.pickAll) != 2 {
		t.Errorf("two PRs: open=%v items=%d", a.Pal.Open, len(a.Pal.pickAll))
	}
	a.Pal.Close()
	// an answer for an older lookup is dropped
	if cmd := a.handleBranchPRs(branchPRsMsg{
		seq: a.Gd.PrSeq - 1,
		prs: []prdata.Summary{{
			Number:      4,
			ID:          "",
			Title:       "",
			HeadRefName: "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
		}},
		err:   nil,
		right: "",
		quiet: false,
	}); cmd != nil {
		t.Error("stale answer used")
	}
}

func TestPRLookupFails(t *testing.T) {
	a, _ := gitDiffApp(t)
	if cmd := a.HandlePRFound(PrFoundMsg{
		Seq:     a.Gd.PrSeq,
		Num:     5,
		err:     errString("not found"),
		Refresh: false,
		Right:   "",
		Pr:      nil,
	}); cmd != nil || !a.Status.Err {
		t.Errorf(":pr 5 failing: cmd=%v msgErr=%v", cmd, a.Status.Err)
	}
}

func TestBarRange(t *testing.T) {
	// rows that fit: one per cell
	if lo, hi := BarRange(2, 10, 5); lo != 2 || hi != 3 {
		t.Errorf("fit: %d %d", lo, hi)
	}
	if lo, hi := BarRange(7, 10, 5); lo != 5 || hi != 5 {
		t.Errorf("past the end: %d %d", lo, hi)
	}
	// 100 rows on 10 cells: 10 each, covering every row once
	next := 0
	for i := range 10 {
		lo, hi := BarRange(i, 10, 100)
		if lo != next || hi-lo != 10 {
			t.Errorf("cell %d: %d %d", i, lo, hi)
		}
		next = hi
	}
}

func TestChangeBarKinds(t *testing.T) {
	diffView := DiffView{Rows: []gitdiff.Row{
		{
			Hunk:    gitdiff.HunkNone,
			Old:     0,
			New:     0,
			Changed: false,
			Note:    false,
			NoteOf:  0,
			Bubble:  false,
		}, {
			Hunk:    gitdiff.HunkAdd,
			Old:     0,
			New:     0,
			Changed: false,
			Note:    false,
			NoteOf:  0,
			Bubble:  false,
		}, {
			Hunk:    gitdiff.HunkNone,
			Old:     0,
			New:     0,
			Changed: false,
			Note:    false,
			NoteOf:  0,
			Bubble:  false,
		}, {
			Hunk:    gitdiff.HunkDel,
			Old:     0,
			New:     0,
			Changed: false,
			Note:    false,
			NoteOf:  0,
			Bubble:  false,
		},
		{
			Hunk:    gitdiff.HunkMod,
			Old:     0,
			New:     0,
			Changed: false,
			Note:    false,
			NoteOf:  0,
			Bubble:  false,
		}, {
			Hunk:    gitdiff.HunkNone,
			Old:     0,
			New:     0,
			Changed: false,
			Note:    false,
			NoteOf:  0,
			Bubble:  false,
		}, {
			Hunk:    gitdiff.HunkAdd,
			Old:     0,
			New:     0,
			Changed: false,
			Note:    false,
			NoteOf:  0,
			Bubble:  false,
		}, {
			Hunk:    gitdiff.HunkDel,
			Old:     0,
			New:     0,
			Changed: false,
			Note:    false,
			NoteOf:  0,
			Bubble:  false,
		},
	},
		Rev:      "",
		Path:     "",
		Old:      nil,
		Lexer:    nil,
		Single:   false,
		Split:    false,
		NewIdx:   nil,
		OldIdx:   nil,
		Changed:  nil,
		OldSpans: nil,
		NewSpans: nil,
		Hunks:    nil,
		Sub:      0,
		SubRow:   0, Left: nil}
	dv := &diffView
	if got := BarKinds(len(dv.Rows), 8, gitdiff.HunksOf(dv.Rows)); got[1] != style.MarkAdded || got[3] != style.MarkDeleted || got[4] != style.MarkModified || got[0] != "" {
		t.Errorf("1:1 = %v", got)
	}
	// 2 rows per cell: an add and a delete together count as a rewrite
	if got := BarKinds(len(dv.Rows), 4, gitdiff.HunksOf(dv.Rows)); got[0] != style.MarkAdded || got[1] != style.MarkDeleted || got[2] != style.MarkModified || got[3] != style.MarkModified {
		t.Errorf("2:1 = %v", got)
	}
}

func TestDiffRowsHunkKinds(t *testing.T) {
	a, file := gitDiffApp(t)
	os.WriteFile(file, []byte("a\nB\nc\nd\nx\ne\n"), 0o644) // b rewritten, x added
	a.checkDiskChanges()
	tb := a.CurText()
	tb.Buf.Lines[1] = []rune("B")
	tb.Buf.Version++
	dv := a.DiffFor(tb)
	if dv.Rows[1].Hunk != gitdiff.HunkMod || dv.NewIdx[4] < 0 || dv.Rows[dv.NewIdx[4]].Hunk != gitdiff.HunkAdd {
		t.Errorf("rows = %v", dv.Rows)
	}
}

func TestInlineSpansFollowEdits(t *testing.T) {
	a, file := gitDiffApp(t)
	os.WriteFile(file, []byte("alpha beta\nc\n"), 0o644)
	gitIn(t, a.Root, "commit", "-qam", "two")
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BaseHead, nil).(ChangesLoadedMsg))
	tb := a.CurText()
	tb.Buf.Lines = [][]rune{[]rune("alpha gamma"), []rune("c")}
	tb.Buf.Version++
	file2 := diff.File{
		NewPath: "a.txt",
		Status:  "modified",
		OldPath: "",
		Hunks:   nil,
		Added:   0,
		Deleted: 0,
	}
	a.Gd.ByAbs[file] = &file2
	tb.Dv = nil
	dv := a.DiffFor(tb)
	if got := dv.NewSpans[0]; len(got) != 1 || got[0] != (diff.Span{Start: 6, End: 10}) {
		t.Errorf("new spans = %v", got)
	}
	if got := dv.OldSpans[0]; len(got) != 1 || got[0] != (diff.Span{Start: 6, End: 9}) {
		t.Errorf("old spans = %v", got)
	}
	// an edit recomputes the spans
	tb.Buf.Lines[0] = []rune("alpha betaX")
	tb.Buf.Version++
	dv = a.DiffFor(tb)
	if got := dv.NewSpans[0]; len(got) != 1 || got[0] != (diff.Span{Start: 10, End: 11}) {
		t.Errorf("after edit: new spans = %v", got)
	}
	if _, ok := dv.OldSpans[0]; ok {
		t.Errorf("after edit: old spans = %v (insertion only)", dv.OldSpans[0])
	}
	// an unrelated line is marked as a whole
	tb.Buf.Lines[0] = []rune("zzzzzzzzzzzzzz")
	tb.Buf.Version++
	dv = a.DiffFor(tb)
	if len(dv.NewSpans) != 0 || len(dv.OldSpans) != 0 {
		t.Errorf("unrelated: %v %v", dv.OldSpans, dv.NewSpans)
	}
}

func TestInlineBudgetBoundsOneBuild(t *testing.T) {
	a, file := gitDiffApp(t)
	tb := a.CurText()
	var oldLines []string
	tb.Buf.Lines = nil
	for i := range 5000 {
		s := fmt.Sprintf("%03d %s", i, strings.Repeat("abcdefghij", 10))
		oldLines = append(oldLines, s)
		tb.Buf.Lines = append(tb.Buf.Lines, []rune(s+"X"))
	}
	tb.Buf.Version++
	file2 := diff.File{
		NewPath: "a.txt",
		Status:  "modified",
		OldPath: "",
		Hunks:   nil,
		Added:   0,
		Deleted: 0,
	}
	a.Gd.ByAbs[file] = &file2
	diffView := DiffView{
		Rev:      a.Gd.Rev,
		Old:      oldLines,
		Path:     "",
		Lexer:    nil,
		Single:   false,
		Split:    false,
		Rows:     nil,
		NewIdx:   nil,
		OldIdx:   nil,
		Changed:  nil,
		OldSpans: nil,
		NewSpans: nil,
		Hunks:    nil,
		Sub:      0,
		SubRow:   0, Left: nil}
	tb.Dv = &diffView
	dv := a.DiffFor(tb)
	if n := len(dv.NewSpans); n == 0 || n >= 5000 {
		t.Errorf("first build compared %d of 5000 pairs", n)
	}
	// later builds go on from the pairs already compared
	tb.Buf.Version++
	dv = a.DiffFor(tb)
	if n := len(dv.NewSpans); n <= 0 {
		t.Errorf("second build: %d", n)
	}
}

func TestStalePRLookupIsDropped(t *testing.T) {
	a, _ := gitDiffApp(t)
	cmd := a.findPR(0, RightWork)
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
		err:     nil,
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
	a.gitDiffCommand("")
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
	a.gitDiffCommand("on")
	if a.Gd.Base != BaseHead {
		t.Errorf(":gitdiff on kept base %s", a.Gd.Base)
	}
	a.gitDiffCommand("")
	if !a.Gd.On || a.Gd.Base != BaseHead {
		t.Error(":gitdiff with HEAD shown closed it instead of reloading")
	}
	a.gitDiffCommand("off")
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
	if cmd := a.HandlePRFound(PrFoundMsg{
		Seq:     a.Gd.PrSeq,
		Num:     3,
		Refresh: true,
		err:     errString("gh: offline"),
		Right:   "",
		Pr:      nil,
	}); cmd == nil || a.Gd.Gen == gen || !a.Status.Err {
		t.Errorf("r without gh: cmd=%v gen %d→%d msgErr=%v", cmd, gen, a.Gd.Gen, a.Status.Err)
	}
}

func TestChangesFolderCollapse(t *testing.T) {
	gitDiff2 := gitDiff{
		On:       false,
		Base:     "",
		Right:    "",
		Head:     "",
		Rev:      "",
		Pr:       nil,
		Split:    false,
		Left:     false,
		Files:    nil,
		Rows:     nil,
		ByAbs:    nil,
		Sel:      0,
		SelDir:   "",
		Closed:   nil,
		Scroll:   0,
		Loading:  false,
		Err:      msg.Msg{Key: "", Args: nil},
		Gen:      0,
		Ticks:    0,
		PrSeq:    0,
		Stale:    nil,
		StaleAll: false,
		Drift: HeadDrift{Ref: "", PR: false, Sync: prdata.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		}},
		Rv: gitdiff.Review{
			Num:     0,
			Threads: nil,
			Pending: nil,
			Viewed:  nil,
			Sync: prdata.Sync{
				Known:      false,
				Ahead:      0,
				Behind:     0,
				NotFetched: false,
			},
			Seq: 0,
		}}
	g := &gitDiff2
	var files []*diff.File
	for _, p := range []string{"a/x.go", "a/y.go", "b/z.go"} {
		file := diff.File{
			NewPath: p,
			OldPath: "",
			Status:  "",
			Hunks:   nil,
			Added:   0,
			Deleted: 0,
		}
		files = append(files, &file)
	}
	g.Files, g.Rows = gitdiff.ChangeTree(files) // a, x, y, b, z
	g.SelectRow(g.RowOf(1))                     // a/y.go
	g.SetFolder(g.FolderRow("a"), false)
	if g.SelDir != "a" || len(g.Vis()) != 3 {
		t.Fatalf("selDir = %q, vis = %v", g.SelDir, g.Vis())
	}
	g.Move(1) // skips the files of the closed folder
	if g.SelDir != "b" {
		t.Errorf("j from a: selDir = %q, sel = %d", g.SelDir, g.Sel)
	}
	g.Move(1)
	if g.SelDir != "" || g.File().Path() != "b/z.go" {
		t.Errorf("j from b: selDir = %q", g.SelDir)
	}
	g.SetFolder(g.FolderRow("a"), true)
	if len(g.Vis()) != 5 || g.SelDir != "" {
		t.Errorf("open: vis = %v, selDir = %q", g.Vis(), g.SelDir)
	}
}

func TestChangesReloadKeepsFolderState(t *testing.T) {
	a, _ := gitDiffApp(t)
	g := &a.Gd
	load := func(paths ...string) {
		var files []*diff.File
		for _, p := range paths {
			file := diff.File{
				NewPath: p,
				OldPath: "",
				Status:  "",
				Hunks:   nil,
				Added:   0,
				Deleted: 0,
			}
			files = append(files, &file)
		}
		g.Gen++
		a.ApplyChanges(ChangesLoadedMsg{
			Gen:      g.Gen,
			Base:     g.Base,
			Rev:      g.Rev,
			Files:    files,
			Right:    "",
			Head:     "",
			Pr:       nil,
			Stale:    nil,
			StaleAll: false,
			Drift: HeadDrift{Ref: "", PR: false, Sync: prdata.Sync{
				Known:      false,
				Ahead:      0,
				Behind:     0,
				NotFetched: false,
			}},
			Err: nil})
	}
	load("a/x.go", "b/y.go", "c/z.go")
	g.SelectRow(g.RowOf(1)) // b/y.go
	g.SetFolder(g.FolderRow("c"), false)
	g.SelectRow(g.FolderRow("c"))
	load("a/x.go", "b/y.go", "c/z.go")
	if g.SelDir != "c" || !g.Closed["c"] {
		t.Errorf("after reload: selDir = %q, closed = %v", g.SelDir, g.Closed)
	}
	// the selected file goes away and the next one is in the closed folder
	g.SelectRow(g.RowOf(1))
	load("a/x.go", "c/z.go")
	if vis := g.Vis(); gitdiff.VisPos(vis, g.SelRow()) < 0 || vis[gitdiff.VisPos(vis, g.SelRow())] != g.SelRow() {
		t.Errorf("selection hidden: row %d, vis %v", g.SelRow(), vis)
	}
}
