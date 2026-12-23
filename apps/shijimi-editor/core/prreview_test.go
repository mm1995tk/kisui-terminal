package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/hang"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prline"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/review"
)

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

// prApp makes a repository whose branch "feature" is the head of pull
// request #7 against "main": a.txt (lines 1..20) has line 10 changed and
// b.txt is added. The working tree equals the head commit, and diff mode
// compares with the pull request's base.
func prApp(t *testing.T) (*Core, string) {
	t.Helper()
	return prAppWith(t, func(lines []string) []string {
		lines[9] = "changed"
		return lines
	})
}

// prAppWith is prApp with the pull request's a.txt made by edit from the
// base's 20 lines (linea … linet).
func prAppWith(t *testing.T, edit func(lines []string) []string) (*Core, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	var lines []string
	for i := 1; i <= 20; i++ {
		lines = append(lines, "line"+string(rune('a'+i-1)))
	}
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	gitIn(t, dir, "checkout", "-q", "-b", "feature")
	lines = edit(lines)
	os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b1\nb2\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "change")
	a := newCoreAt(dir, file)
	resized(a, 120, 40)
	info := prdata.Info{
		ID:          "PR_1",
		Number:      7,
		Title:       "t",
		State:       "OPEN",
		BaseRefName: "main",
		HeadRefName: "feature",
		HeadRefOid:  gitOut(t, dir, "rev-parse", "HEAD"),
		URL:         "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	a.ShowDiff(BasePR, pr)
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BasePR, pr).(ChangesLoadedMsg))
	a.Focus = FocusEditor
	return a, file
}

func TestStaleFilesFollowTheWorkingTree(t *testing.T) {
	a, file := prApp(t)
	if a.Gd.StaleAll || len(a.Gd.Stale) != 0 {
		t.Fatalf("clean tree: staleAll=%v stale=%v", a.Gd.StaleAll, a.Gd.Stale)
	}
	// an edit saved to a.txt makes it stale; undoing it makes it clean again
	orig, _ := os.ReadFile(file)
	os.WriteFile(file, append([]byte("top\n"), orig...), 0o644)
	os.WriteFile(filepath.Join(a.Root, "new.txt"), []byte("n\n"), 0o644)
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BasePR, a.Gd.Pr).(ChangesLoadedMsg))
	if !a.Gd.IsStale("a.txt") || !a.Gd.IsStale("new.txt") || a.Gd.IsStale("b.txt") {
		t.Errorf("after edit: %v", a.Gd.Stale)
	}
	os.WriteFile(file, orig, 0o644)
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BasePR, a.Gd.Pr).(ChangesLoadedMsg))
	if a.Gd.IsStale("a.txt") {
		t.Error("a.txt still stale after undoing the edit")
	}
	// a head commit that is not here: every file is stale
	pr := *a.Gd.Pr
	pr.HeadRefOid = strings.Repeat("1", 40)
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BasePR, &pr).(ChangesLoadedMsg))
	if !a.Gd.StaleAll || !a.Gd.IsStale("b.txt") {
		t.Error("missing head commit did not make files stale")
	}
}

func TestCommentRefusedOnStaleOrUnsavedFile(t *testing.T) {
	a, _ := prApp(t)
	a.CurText().Buf.Cur = buffer.Pos{Row: 9, Col: 0}
	a.Gd.Stale = map[string]bool{"a.txt": true}
	a.ReviewKey("c")
	if a.Review.Composer != nil || tt(a.Status.Msg) != "rv.localchanged()" {
		t.Errorf("stale: composer=%v msg=%q", a.Review.Composer != nil, tt(a.Status.Msg))
	}
	a.ReviewKey("C")
	if a.Review.Composer != nil {
		t.Error("file comment on a stale file")
	}
	a.Gd.Stale = nil
	a.CurText().Buf.Insert("x")
	a.ReviewKey("c")
	if a.Review.Composer != nil || !a.Status.Err {
		t.Error("comment on an unsaved buffer")
	}
}

func TestInHunk(t *testing.T) {
	a, _ := prApp(t)
	dv := a.DiffFor(a.CurText())
	for row, want := range map[int]bool{5: false, 6: true, 9: true, 12: true, 13: false} {
		if got := inHunk(dv, row); got != want {
			t.Errorf("row %d: %v", row, got)
		}
	}
}

func TestSuggestion(t *testing.T) {
	thread := prdata.Thread{Lines: prline.Lines(prline.Head, 2, 3), Comments: []prdata.Comment{
		{Body: "前\n```suggestion\nold\n```", Author: "", Created: time.Time{}},
		{Body: "直しました\n```suggestion\nnew1\nnew2\n```\n後", Author: "", Created: time.Time{}},
	},
		ID:       "",
		Path:     "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th := &thread
	if got := review.Suggestion(th); strings.Join(got, "|") != "new1|new2" {
		t.Errorf("got %q", got)
	}
	thread2 := prdata.Thread{
		Lines:    prline.Line(prline.Head, 1),
		Comments: []prdata.Comment{{Body: "```suggestion\n```", Author: "", Created: time.Time{}}},
		ID:       "",
		Path:     "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	if got := review.Suggestion(&thread2); got == nil || len(got) != 0 {
		t.Errorf("empty suggestion: %q", got)
	}
	thread3 := prdata.Thread{
		Lines:    prline.Line(prline.Head, 1),
		Comments: []prdata.Comment{{Body: "```go\nx\n```", Author: "", Created: time.Time{}}},
		ID:       "",
		Path:     "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	if review.Suggestion(&thread3) != nil {
		t.Error("a go block is not a suggestion")
	}
}

func TestCardKeys(t *testing.T) {
	a, _ := prApp(t)
	thread := prdata.Thread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    prline.Line(prline.Head, 10),
		Comments: []prdata.Comment{{Author: "r", Body: "x", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th := &thread
	a.Review.Threads = []*prdata.Thread{th}
	prCard := PrCard{
		Thread:    th,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.Review.Card = &prCard
	a.CurText().Buf.Cur = buffer.Pos{Row: 0, Col: 0}
	a.HandleKey(keys.Key{
		Code:        keys.KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.Review.Card != nil || a.CurText().Buf.Cur.Row != 9 {
		t.Errorf("Enter: card=%v row=%d", a.Review.Card != nil, a.CurText().Buf.Cur.Row)
	}
	prCard2 := PrCard{
		Thread:    th,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.Review.Card = &prCard2
	a.HandleKey(textKey("r"))
	if a.Review.Composer == nil || !strings.HasPrefix(tt(a.Review.Composer.Title), "rv.replylabel") {
		t.Fatal("r did not open a reply")
	}
	a.HandleKey(keys.Key{
		Code:        keys.KeyEsc,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.Review.Composer != nil {
		t.Error("Esc did not close the editor")
	}
	a.HandleKey(keys.Key{
		Code:        keys.KeyEsc,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.Review.Card != nil {
		t.Error("Esc did not close the card")
	}
	// another key closes the card and goes on to the editor
	prCard3 := PrCard{
		Thread:    th,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.Review.Card = &prCard3
	a.HandleKey(textKey("l"))
	if a.Review.Card != nil || a.CurText().Buf.Cur.Col != 1 {
		t.Errorf("l: card=%v col=%d", a.Review.Card != nil, a.CurText().Buf.Cur.Col)
	}
}

func TestSyncText(t *testing.T) {
	for _, c := range []struct {
		s    prdata.Sync
		want string
	}{
		{s: prdata.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		}, want: ""},
		{s: prdata.Sync{
			Known:      true,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		}, want: ""},
		{s: prdata.Sync{
			Known:      true,
			Behind:     2,
			Ahead:      0,
			NotFetched: false,
		}, want: "gh.prupdated()"},
		{s: prdata.Sync{
			Known:      true,
			Ahead:      3,
			Behind:     0,
			NotFetched: false,
		}, want: "gh.unpushed(3)"},
		{s: prdata.Sync{
			Known:      true,
			Ahead:      1,
			Behind:     1,
			NotFetched: false,
		}, want: "gh.diverged()"},
	} {
		if got := tt(c.s.Text()); got != c.want {
			t.Errorf("%+v: %q", c.s, got)
		}
	}
}

func TestReviewSentDropsSentComments(t *testing.T) {
	a, _ := prApp(t)
	thread := prdata.Thread{
		Pending:  true,
		ID:       "",
		Path:     "",
		Lines:    prline.Range{},
		File:     false,
		Resolved: false,
		Outdated: false,
		Comments: nil,
	}
	thread2 := prdata.Thread{
		Pending:  true,
		ID:       "",
		Path:     "",
		Lines:    prline.Range{},
		File:     false,
		Resolved: false,
		Outdated: false,
		Comments: nil,
	}
	t1, t2 := &thread, &thread2
	a.Review.Pending = []*prdata.Thread{t1, t2}
	a.HandleEvent(reviewSentMsg{
		Num:     7,
		Done:    msg.S("ok"),
		Threads: []*prdata.Thread{t1},
		Err:     nil,
	})
	if len(a.Review.Pending) != 1 || a.Review.Pending[0] != t2 {
		t.Errorf("pending = %v", a.Review.Pending)
	}
	a.HandleEvent(reviewSentMsg{
		Num:     7,
		Err:     errString("boom"),
		Threads: []*prdata.Thread{t2},
		Done:    msg.Msg{Key: "", Args: nil},
	})
	if len(a.Review.Pending) != 1 || !a.Status.Err {
		t.Error("a failed send dropped comments")
	}
}

func TestSubmitNeedsSomething(t *testing.T) {
	a, _ := prApp(t)
	a.ReviewKey("S")
	if a.Review.Composer == nil {
		t.Fatal("no editor for the review body")
	}
	if cmd := a.HandleComposerKey(keys.Key{
		Code:        keys.KeyEnter,
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}); cmd != nil || !a.Status.Err {
		t.Error("empty comment-only review was sent")
	}
	a.ReviewKey("A")
	if cmd := a.HandleComposerKey(keys.Key{
		Code:        keys.KeyEnter,
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}); cmd == nil {
		t.Error("approval without a body was not sent")
	}
}

func TestLateAnswersForAnotherPRAreDropped(t *testing.T) {
	a, _ := prApp(t)
	a.HandleEvent(viewedMsg{
		Num:    99,
		Path:   "a.txt",
		Viewed: true,
		Err:    nil,
	})
	if a.Review.Viewed["a.txt"] {
		t.Error("viewed answer of another PR applied")
	}
	a.HandleEvent(viewedMsg{
		Num:    7,
		Path:   "a.txt",
		Viewed: true,
		Err:    nil,
	})
	if !a.Review.Viewed["a.txt"] {
		t.Error("viewed answer not applied")
	}
	thread := prdata.Thread{
		Pending:  true,
		ID:       "",
		Path:     "",
		Lines:    prline.Range{},
		File:     false,
		Resolved: false,
		Outdated: false,
		Comments: nil,
	}
	p := &thread
	a.Review.Pending = []*prdata.Thread{p}
	if cmd := a.HandleEvent(reviewSentMsg{
		Num:     99,
		Threads: []*prdata.Thread{p},
		Done:    msg.Msg{Key: "", Args: nil},
		Err:     nil,
	}); cmd != nil || len(a.Review.Pending) != 1 {
		t.Error("send answer of another PR applied")
	}
	// review loads: an older one or one for another PR is dropped; the open
	// card follows its thread into the new data
	thread2 := prdata.Thread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    prline.Line(prline.Head, 10),
		Comments: []prdata.Comment{{Body: "old", Author: "", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	old := &thread2
	prCard := PrCard{
		Thread:    old,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.Review.Card = &prCard
	a.Review.Seq = 5
	thread3 := prdata.Thread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    prline.Line(prline.Head, 10),
		Comments: []prdata.Comment{{Body: "old", Author: "", Created: time.Time{}}, {Body: "reply", Author: "", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	fresh := &thread3
	a.HandleEvent(prReviewMsg{
		Seq:  4,
		Num:  7,
		Data: prdata.Review{Threads: []*prdata.Thread{fresh}, Viewed: nil},
		Sync: prdata.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		},
		Err: nil,
	})
	a.HandleEvent(prReviewMsg{
		Seq:  5,
		Num:  8,
		Data: prdata.Review{Threads: []*prdata.Thread{fresh}, Viewed: nil},
		Sync: prdata.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		},
		Err: nil,
	})
	if len(a.Review.Threads) != 0 {
		t.Fatal("stale review load applied")
	}
	a.HandleEvent(prReviewMsg{
		Seq:  5,
		Num:  7,
		Data: prdata.Review{Threads: []*prdata.Thread{fresh}, Viewed: nil},
		Sync: prdata.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		},
		Err: nil,
	})
	if len(a.Review.Threads) != 1 || a.Review.Card == nil || a.Review.Card.Thread != fresh {
		t.Error("card not moved to the reloaded thread")
	}
}

func TestInHunkAroundDeletion(t *testing.T) {
	// base 1..10, buffer has line 5 deleted: the deletion sits between buffer
	// lines 3 and 4 (0-based); 3 lines of context on each side make rows 1..6
	// the hunk
	diffView := DiffView{
		Rev:      "",
		Path:     "",
		Old:      nil,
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
	dv := &diffView
	for i := 1; i <= 10; i++ {
		dv.Old = append(dv.Old, fmt.Sprint(i))
	}
	b := buffer.New()
	b.Insert("1\n2\n3\n4\n6\n7\n8\n9\n10")
	dv.Build(b, false, hang.Rows{Notes: nil, Bubble: hang.Bubble{After: 0, Rows: 0}}, 0)
	for row, want := range map[int]bool{0: false, 1: true, 3: true, 6: true, 7: false} {
		if got := inHunk(dv, row); got != want {
			t.Errorf("row %d: %v", row, got)
		}
	}
}

func TestApplyEmptySuggestionDeletesLines(t *testing.T) {
	a, file := prApp(t)
	thread := prdata.Thread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    prline.Lines(prline.Head, 10, 11),
		Comments: []prdata.Comment{{Body: "```suggestion\n```", Author: "", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th := &thread
	a.Review.Threads = []*prdata.Thread{th}
	prCard := PrCard{
		Thread:    th,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.Review.Card = &prCard
	a.HandleKey(textKey("s"))
	data, _ := os.ReadFile(file)
	if !strings.Contains(string(data), "linei\nlinel\n") || strings.Contains(string(data), "changed") {
		t.Errorf("file = %q", data)
	}
	// the last line: the line break before it goes
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BasePR, a.Gd.Pr).(ChangesLoadedMsg))
	gitIn(t, a.Root, "commit", "-qam", "x")
	a.Gd.Pr.HeadRefOid = gitOut(t, a.Root, "rev-parse", "HEAD")
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BasePR, a.Gd.Pr).(ChangesLoadedMsg))
	n := len(a.CurText().Buf.Lines) // the empty line after the last newline counts
	thread2 := prdata.Thread{
		ID:       "U",
		Path:     "a.txt",
		Lines:    prline.Line(prline.Head, n-1),
		Comments: []prdata.Comment{{Body: "```suggestion\n```", Author: "", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th2 := &thread2
	prCard2 := PrCard{
		Thread:    th2,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.Review.Card = &prCard2
	a.HandleKey(textKey("s"))
	data, _ = os.ReadFile(file)
	if !strings.HasSuffix(string(data), "lines\n") {
		t.Errorf("last line not removed: %q", data[len(data)-20:])
	}
}

func TestEnterOnBaseSideThreadDoesNotMove(t *testing.T) {
	a, _ := prApp(t)
	thread := prdata.Thread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    prline.Line(prline.Base, 15),
		Comments: []prdata.Comment{{Body: "x", Author: "", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th := &thread
	prCard := PrCard{
		Thread:    th,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.Review.Card = &prCard
	a.CurText().Buf.Cur = buffer.Pos{Row: 2, Col: 0}
	a.HandleKey(keys.Key{
		Code:        keys.KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.CurText().Buf.Cur.Row != 2 {
		t.Errorf("moved to %d", a.CurText().Buf.Cur.Row)
	}
}

func TestSSHDetection(t *testing.T) {
	for _, k := range []string{"SSH_CONNECTION", "SSH_TTY"} {
		t.Setenv("SSH_CONNECTION", "")
		t.Setenv("SSH_TTY", "")
		if IsRemoteSession() {
			t.Fatal("not remote")
		}
		t.Setenv(k, "x")
		if !IsRemoteSession() {
			t.Fatalf("%s must mean remote", k)
		}
	}
}

func TestCardOverlay(t *testing.T) {
	a, _ := prApp(t)
	thread := prdata.Thread{ID: "T", Path: "a.txt", Lines: prline.Line(prline.Head, 11), Comments: []prdata.Comment{
		{Author: "r", Body: "one\n\ntwo\n\nthree\n\nfour", Created: time.Time{}},
		{Author: "me", Body: "reply", Created: time.Time{}},
	},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th := &thread
	prCard := PrCard{
		Thread:    th,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.Review.Card = &prCard
	a.Review.Card.ScrollBy(99)
	ov := a.CardOverlay(a.Review.Card, 40, 4)
	if ov.Kind != popup.OverlayReviewCard || ov.View == nil || ov.View.Rows != 4 || ov.View.Cols != 40 {
		t.Fatalf("overlay = %+v", ov)
	}
	if ov.View.Top != ov.View.Total-4 || len(ov.Lines) != 4 || ov.Lines[0].No != ov.View.Top {
		t.Errorf("view = %+v, %d lines (scroll is clamped to the last page)", *ov.View, len(ov.Lines))
	}
	// drawing keeps the scroll as it was, past the end; FitCard brings it back,
	// so that one row up is seen at once
	a.Review.Card.ScrollBy(-1)
	if top := a.CardOverlay(a.Review.Card, 40, 4).View.Top; top != ov.View.Top {
		t.Errorf("CardOverlay changed the scroll: one row up shows row %d", top)
	}
	a.FitCard(40, 4)
	a.Review.Card.ScrollBy(-1)
	if top := a.CardOverlay(a.Review.Card, 40, 4).View.Top; top != ov.View.Top-1 {
		t.Errorf("one row up after FitCard shows row %d, want %d", top, ov.View.Top-1)
	}
	if !strings.HasPrefix(tt(ov.Hint), "rv.hint.reply1") {
		t.Errorf("hint = %q", ov.Hint)
	}
	if ov.Pane != a.CurText().Path() || ov.At == nil || ov.At.Row != 10 {
		t.Errorf("a card in the pane of its file hangs on a line: %+v", ov)
	}
	a.Review.Card.ScrollBy(-99)
	ov = a.CardOverlay(a.Review.Card, 40, 4)
	if got := ov.Lines[0].Spans[0].Text; got != "@r" {
		t.Errorf("first row = %q, want the author", got)
	}
}

// While the comment editor is open, key releases are not asked for: a
// terminal that reports them loses the text an IME commits with Enter.
func TestComposerAsksNoKeyReleases(t *testing.T) {
	a, _ := prApp(t)
	a.Helix.Mode = ModeNormal
	if !a.WantKeyReleases() {
		t.Fatal("releases are not asked for before composing")
	}
	a.ReviewKey("S")
	if a.Review.Composer == nil {
		t.Fatal("no editor for the review body")
	}
	if a.WantKeyReleases() {
		t.Error("key releases asked for while composing")
	}
}
