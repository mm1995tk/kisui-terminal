package state

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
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
func prApp(t *testing.T) (*State, string) {
	t.Helper()
	return prAppWith(t, func(lines []string) []string {
		lines[9] = "changed"
		return lines
	})
}

// prAppWith is prApp with the pull request's a.txt made by edit from the
// base's 20 lines (linea … linet).
func prAppWith(t *testing.T, edit func(lines []string) []string) (*State, string) {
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
	a.Diffs().Show(gitdiff.BasePR, pr)
	readChanges(a, gitdiff.BasePR, gitdiff.RightWork, pr)
	a.regions.SetFocus(regions.FocusEditor)
	return a, file
}

func TestCommentRefusedOnStaleOrUnsavedFile(t *testing.T) {
	a, _ := prApp(t)
	a.desk.CurText().Buf.Cur = buffer.Pos{Row: 9, Col: 0}
	*gitdiff.PartsForTest(a.desk.Diff()).Stale = map[string]bool{"a.txt": true}
	SpaceMode(a, "v", "c")
	if a.pulls.Review().Composer() != nil || a.status.Msg().String() != dict.Current().ReviewLocalChanged() {
		t.Errorf("stale: composer=%v msg=%q", a.pulls.Review().Composer() != nil, a.status.Msg().String())
	}
	SpaceMode(a, "v", "C")
	if a.pulls.Review().Composer() != nil {
		t.Error("file comment on a stale file")
	}
	*gitdiff.PartsForTest(a.desk.Diff()).Stale = nil
	a.desk.CurText().Buf.Insert("x")
	SpaceMode(a, "v", "c")
	if a.pulls.Review().Composer() != nil || !a.status.Bad() {
		t.Error("comment on an unsaved buffer")
	}
}

// A comment is on the lines that are selected, or on the whole file, and the mark of a file
// that the host has taken is shown.
func TestCommentOnTheSelectionAndOnTheFile(t *testing.T) {
	a, _ := prApp(t)
	b := a.desk.CurText().Buf
	write := func(key string) {
		t.Helper()
		if SpaceMode(a, "v", key); a.pulls.Review().Composer() == nil {
			t.Fatalf("nothing is written: %s", a.status.Msg())
		}
		a.pulls.Review().Composer().Input().SetValue("mine")
		a.Update(keys.Key{Code: keys.KeyEnter, Mod: keys.ModCtrl, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
	}
	for _, end := range []buffer.Pos{{Row: 9, Col: 1}, {Row: 10, Col: 0}} { // the second selects whole lines
		start := buffer.Pos{Row: 8, Col: 0}
		b.Anchor, b.Cur = &start, end
		write("c")
	}
	write("C")
	pending := *review.PartsForTest(a.pulls.Review()).Pending
	if len(pending) != 3 || !pending[2].File {
		t.Fatalf("the comments are %+v", pending)
	}
	for _, p := range pending[:2] {
		if p.Lines != prline.Lines(prline.Head, 9, 10) {
			t.Errorf("a comment on %+v, want lines 9-10", p.Lines)
		}
	}
	a.HandleEvent(event.PullReply{Reply: pullreq.Viewed{Num: 7, Path: "a.txt", Viewed: true, Err: nil}})
	if !(*review.PartsForTest(a.pulls.Review()).Viewed)["a.txt"] {
		t.Error("the file is not marked as viewed")
	}
	if SpaceMode(a, "v", "A"); a.pulls.Review().Composer() == nil {
		t.Error("an approval is not asked for its words")
	}
}

// s on the card puts the suggestion of the thread in the file.
func TestCardKeyAppliesTheSuggestion(t *testing.T) {
	a, file := prApp(t)
	a.pulls.Review().OpenCard(&prdata.Thread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    prline.Lines(prline.Head, 10, 11),
		Comments: []prdata.Comment{{Body: "```suggestion\n```", Author: "", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}, "a.txt")
	a.HandleKey(textKey("s"))
	data, _ := os.ReadFile(file)
	if !strings.Contains(string(data), "linei\nlinel\n") || strings.Contains(string(data), "changed") {
		t.Errorf("file = %q", data)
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
	*review.PartsForTest(a.pulls.Review()).Threads = []*prdata.Thread{th}
	a.pulls.Review().OpenCard(th, "a.txt")
	a.desk.CurText().Buf.Cur = buffer.Pos{Row: 0, Col: 0}
	a.HandleKey(keys.Key{
		Code:        keys.KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.pulls.Review().Card() != nil || a.desk.CurText().Buf.Cur.Row != 9 {
		t.Errorf("Enter: card=%v row=%d", a.pulls.Review().Card() != nil, a.desk.CurText().Buf.Cur.Row)
	}
	a.pulls.Review().OpenCard(th, "a.txt")
	a.HandleKey(textKey("r"))
	if a.pulls.Review().Composer() == nil || !dicttest.In(a.pulls.Review().Composer().Title().String(), dict.Dict.ReviewReplyLabel) {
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
	if a.pulls.Review().Composer() != nil {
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
	if a.pulls.Review().Card() != nil {
		t.Error("Esc did not close the card")
	}
	// another key closes the card and goes on to the editor
	a.pulls.Review().OpenCard(th, "a.txt")
	a.HandleKey(textKey("l"))
	if a.pulls.Review().Card() != nil || a.desk.CurText().Buf.Cur.Col != 1 {
		t.Errorf("l: card=%v col=%d", a.pulls.Review().Card() != nil, a.desk.CurText().Buf.Cur.Col)
	}
}

func TestCardPopup(t *testing.T) {
	a, _ := prApp(t)
	thread := prdata.Thread{ID: "T", Path: "a.txt", Lines: prline.Line(prline.Head, 11), Comments: []prdata.Comment{
		{Author: "r", Body: strings.Repeat("words\n\n", 20), Created: time.Time{}},
		{Author: "me", Body: "reply", Created: time.Time{}},
	},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	a.pulls.Review().OpenOnMark(&thread, a.desk.RepoPath(a.desk.CurText().Path()), false)
	a.pulls.Review().Card().ScrollBy(99)
	r := popupRoom()
	p := popupNamed(t, a, view.PopupCard)
	text := popupText(t, p)
	rows := text.View.Rows
	if text.ID != "T" || rows != r.Main.Rows*2/3-2 || text.View.Cols != r.Main.Width-6 {
		t.Fatalf("text = %+v", text)
	}
	last := text.View.Total - rows
	if text.View.Top != last || len(text.Lines) != rows || text.Lines[0].No != last {
		t.Errorf("view = %+v, %d lines (scroll is clamped to the last page)", text.View, len(text.Lines))
	}
	// making the popup keeps the scroll as it was, past the end; fitPopups brings
	// it back, so that one row up is seen at once
	top := func() int { return popupText(t, popupNamed(t, a, view.PopupCard)).View.Top }
	a.pulls.Review().Card().ScrollBy(-1)
	if top() != last {
		t.Errorf("making the popup changed the scroll: one row up shows row %d", top())
	}
	a.fitPopups(r)
	a.pulls.Review().Card().ScrollBy(-1)
	if top() != last-1 {
		t.Errorf("one row up after fitPopups shows row %d, want %d", top(), last-1)
	}
	if !strings.HasPrefix(p.Hint, " r reply  ") {
		t.Errorf("hint = %q", p.Hint)
	}
	row, _ := a.texts().DiffOf(a.desk.CurText()).RowOf(thread.Lines.End())
	if p.At != (view.AtText{ID: a.desk.CurText().Path(), Row: row, Rows: 1, Col: 0, Above: false}) {
		t.Errorf("a card opened from a mark hangs from its line: %+v", p.At)
	}
	a.pulls.Review().Card().ScrollBy(-99)
	if got := popupText(t, popupNamed(t, a, view.PopupCard)).Lines[0].Spans[0].Text; got != "@r" {
		t.Errorf("first row = %q, want the author", got)
	}
	a.pulls.Review().OpenCard(&thread, "a.txt")
	if at := popupNamed(t, a, view.PopupCard).At; at != (view.AtPlace{Place: view.PlaceHead}) {
		t.Errorf("a card whose thread is not on the line of the cursor hangs from nothing: %+v", at)
	}
}

// While the comment editor is open, key releases are not asked for: a
// terminal that reports them loses the text an IME commits with Enter.
func TestComposerAsksNoKeyReleases(t *testing.T) {
	a, _ := prApp(t)
	a.editKeys.BackToNormal()
	if !a.textKeys().WantsReleases() {
		t.Fatal("releases are not asked for before composing")
	}
	SpaceMode(a, "v", "S")
	if a.pulls.Review().Composer() == nil {
		t.Fatal("no editor for the review body")
	}
	if a.textKeys().WantsReleases() {
		t.Error("key releases asked for while composing")
	}
}

// When the list of changes cannot be read any more, diff mode goes back to
// comparing with HEAD, and shows no pull request. What is being written for the
// pull request by then, and what its open card does, still go to it.
func TestReviewGoesOutAfterTheListFailed(t *testing.T) {
	press := func(a *State, code rune, mod keys.Mod) []event.Effect {
		return a.Update(keys.Key{Code: code, Mod: mod, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
	}
	write := func(a *State) []event.Effect {
		a.pulls.Review().Composer().Input().SetValue("looks fine")
		return press(a, keys.KeyEnter, keys.ModCtrl)
	}
	card := func(a *State) {
		if SpaceMode(a, "v", "t"); a.pulls.Review().Card() == nil {
			t.Fatal("setup: no card")
		}
	}
	for _, c := range []struct {
		what string
		open func(a *State)                // before the list fails
		send func(a *State) []event.Effect // after it
	}{
		{
			what: "a review",
			open: func(a *State) { SpaceMode(a, "v", "S") },
			send: write,
		},
		{
			what: "a reply",
			open: func(a *State) { card(a); press(a, 'r', 0) },
			send: write,
		},
		{
			what: "a thread resolved",
			open: card,
			send: func(a *State) []event.Effect { return press(a, 'x', 0) },
		},
	} {
		t.Run(c.what, func(t *testing.T) {
			fakeGH(t, "{}")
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
			*review.PartsForTest(a.pulls.Review()).Threads = []*prdata.Thread{&thread}
			a.desk.CurText().Buf.Cur = buffer.Pos{Row: 9, Col: 0}
			c.open(a)
			gitIn(t, a.root, "branch", "-q", "-D", "main")
			settle(a, a.Diffs().Reload())
			if a.desk.Diff().PrShown() || !a.status.Bad() {
				t.Fatalf("setup: the list was read: %s", a.status.Msg().String())
			}
			sent, ok := pullReply(t, c.send(a)).(pullreq.Sent)
			if !ok || sent.Num != 7 {
				t.Errorf("sent: %+v", sent)
			}
		})
	}
}

// Another pull request that is found, or whose branch is checked out, while
// something is being written for the one shown does not take it over: it opens
// after the comment editor closes, once the person agrees to lose what is not
// sent.
func TestWritingKeepsItsPullRequest(t *testing.T) {
	press := func(a *State, code rune, mod keys.Mod) []event.Effect {
		return a.Update(keys.Key{Code: code, Mod: mod, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
	}
	comes := map[string]func(a *State, pr *prdata.Info){
		"found": func(a *State, pr *prdata.Info) { prFound(a, pr, false) },
		"checked out": func(a *State, pr *prdata.Info) {
			a.HandleEvent(event.PullReply{Reply: pullreq.CheckedOut{Seq: a.desk.Diff().PrSeq(), PR: pr, Right: gitdiff.RightWork, Err: nil}})
		},
	}
	for how, come := range comes {
		for _, c := range []struct {
			key     string // what is written: a comment on a line, or a review
			waiting int    // the comments of #7 that are not sent after it
		}{
			{key: "c", waiting: 1},
			{key: "S", waiting: 0},
		} {
			t.Run(how+" "+c.key, func(t *testing.T) {
				fakeGH(t, "{}")
				a, _ := prApp(t)
				a.desk.CurText().Buf.Cur = buffer.Pos{Row: 9, Col: 0}
				if SpaceMode(a, "v", c.key); a.pulls.Review().Composer() == nil {
					t.Fatalf("setup: nothing is written: %s", a.status.Msg().String())
				}
				a.pulls.Review().Composer().Input().SetValue("mine")
				other := *a.desk.Diff().Pr()
				other.Number, other.ID = 8, "PR_8"
				come(a, &other)
				if a.desk.Diff().Pr().Number != 7 || a.pulls.Review().Composer() == nil {
					t.Fatalf("#%d is shown, writing %v", a.desk.Diff().Pr().Number, a.pulls.Review().Composer() != nil)
				}
				effs := press(a, keys.KeyEnter, keys.ModCtrl)
				if *review.PartsForTest(a.pulls.Review()).Num != 7 || len(*review.PartsForTest(a.pulls.Review()).Pending) != c.waiting {
					t.Errorf("#%d has %d comments waiting", *review.PartsForTest(a.pulls.Review()).Num, len(*review.PartsForTest(a.pulls.Review()).Pending))
				}
				if c.key == "S" {
					if sent, ok := pullReply(t, effs).(pullreq.Sent); !ok || sent.Num != 7 {
						t.Errorf("sent: %+v", sent)
					}
				}
				if !a.ask.Asking() || a.ask.Current().Prompt.String() != dict.Current().DiffDiscardWriting(7, 8) {
					t.Fatalf("asked: %+v", a.ask.Current())
				}
				press(a, 'y', 0)
				if a.desk.Diff().Pr().Number != 8 || *review.PartsForTest(a.pulls.Review()).Num != 8 || len(*review.PartsForTest(a.pulls.Review()).Pending) != 0 {
					t.Errorf("after y: #%d is shown, #%d has %d comments", a.desk.Diff().Pr().Number, *review.PartsForTest(a.pulls.Review()).Num, len(*review.PartsForTest(a.pulls.Review()).Pending))
				}
			})
		}
	}
}

// A comment finished during the switch to another pull request's branch is
// asked about too, also when the ones written before it were given up.
func TestCommentWrittenDuringTheSwitch(t *testing.T) {
	for before := range 2 {
		t.Run(strconv.Itoa(before)+" given up before", func(t *testing.T) {
			a, _ := prApp(t)
			write := func(row int) {
				a.desk.CurText().Buf.Cur = buffer.Pos{Row: row, Col: 0}
				if SpaceMode(a, "v", "c"); a.pulls.Review().Composer() == nil {
					t.Fatalf("setup: nothing is written: %s", a.status.Msg().String())
				}
				a.pulls.Review().Composer().Input().SetValue("mine")
				a.Update(keys.Key{Code: keys.KeyEnter, Mod: keys.ModCtrl, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
			}
			if before > 0 {
				write(9)
			}
			other := *a.desk.Diff().Pr()
			other.Number, other.ID = 8, "PR_8"
			a.comparing().PullDid(a.pulls.Checkout(&a.desk, &other, false, gitdiff.RightWork))
			ended := event.PullReply{Reply: pullreq.CheckedOut{Seq: a.desk.Diff().PrSeq(), PR: &other, Right: gitdiff.RightWork, Err: nil}}
			write(8)
			a.HandleEvent(ended)
			want := dict.Current().DiffDiscardComments(7, before+1, 8)
			if a.desk.Diff().Pr().Number != 7 || !a.ask.Asking() || a.ask.Current().Prompt.String() != want {
				t.Fatalf("#%d is shown, asked %+v, want %s", a.desk.Diff().Pr().Number, a.ask.Current(), want)
			}
			if ops.AnswerKey(&a.ask, "n"); a.desk.Diff().Pr().Number != 7 || len(*review.PartsForTest(a.pulls.Review()).Pending) != before+1 {
				t.Errorf("after n: #%d is shown with %d comments", a.desk.Diff().Pr().Number, len(*review.PartsForTest(a.pulls.Review()).Pending))
			}
			if want := fmt.Sprintf(dict.Current().DiffSwitched(8, "%s"), a.pulls.Branch()); a.status.Msg().String() != want {
				t.Errorf("after n: msg = %s, want %s", a.status.Msg().String(), want)
			}
		})
	}
}
