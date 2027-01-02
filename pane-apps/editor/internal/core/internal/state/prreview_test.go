package state_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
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
func prApp(t *testing.T) (*editor, string) {
	t.Helper()
	return prAppWith(t, func(lines []string) []string {
		lines[9] = "changed"
		return lines
	})
}

// prAppWith is prApp with the pull request's a.txt made by edit from the
// base's 20 lines (linea … linet).
func prAppWith(t *testing.T, edit func(lines []string) []string) (*editor, string) {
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
	inside(a).Regions.SetFocus(regions.FocusEditor)
	return a, file
}

func TestCommentRefusedOnStaleOrUnsavedFile(t *testing.T) {
	a, _ := prApp(t)
	a.Facts().Cur.Text().Buf.Cur = buffer.Pos{Row: 9, Col: 0}
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Stale = map[string]bool{"a.txt": true}
	state.SpaceMode(a.State, "v", "c")
	if inside(a).Review.Composer() != nil || inside(a).Status.Msg().String() != dict.Current().ReviewLocalChanged() {
		t.Errorf("stale: composer=%v msg=%q", inside(a).Review.Composer() != nil, inside(a).Status.Msg().String())
	}
	state.SpaceMode(a.State, "v", "C")
	if inside(a).Review.Composer() != nil {
		t.Error("file comment on a stale file")
	}
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Stale = nil
	a.Facts().Cur.Text().Buf.Insert("x")
	state.SpaceMode(a.State, "v", "c")
	if inside(a).Review.Composer() != nil || !inside(a).Status.Bad() {
		t.Error("comment on an unsaved buffer")
	}
}

// A comment is on the lines that are selected, or on the whole file, and the mark of a file
// that the host has taken is shown.
func TestCommentOnTheSelectionAndOnTheFile(t *testing.T) {
	a, _ := prApp(t)
	b := a.Facts().Cur.Text().Buf
	write := func(key string) {
		t.Helper()
		if state.SpaceMode(a.State, "v", key); inside(a).Review.Composer() == nil {
			t.Fatalf("nothing is written: %s", inside(a).Status.Msg())
		}
		inside(a).Review.Composer().Input().SetValue("mine")
		a.Update(keys.Key{Code: keys.KeyEnter, Mod: keys.ModCtrl, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
	}
	for _, end := range []buffer.Pos{{Row: 9, Col: 1}, {Row: 10, Col: 0}} { // the second selects whole lines
		start := buffer.Pos{Row: 8, Col: 0}
		b.Anchor, b.Cur = &start, end
		write("c")
	}
	write("C")
	pending := *review.PartsForTest(inside(a).Review).Pending
	if len(pending) != 3 || !pending[2].File {
		t.Fatalf("the comments are %+v", pending)
	}
	for _, p := range pending[:2] {
		if p.Lines != prline.Lines(prline.Head, 9, 10) {
			t.Errorf("a comment on %+v, want lines 9-10", p.Lines)
		}
	}
	a.HandleEvent(event.PullReply{Reply: pullreq.Viewed{Num: 7, Path: "a.txt", Viewed: true, Err: nil}})
	if !(*review.PartsForTest(inside(a).Review).Viewed)["a.txt"] {
		t.Error("the file is not marked as viewed")
	}
	if state.SpaceMode(a.State, "v", "A"); inside(a).Review.Composer() == nil {
		t.Error("an approval is not asked for its words")
	}
}

// s on the card puts the suggestion of the thread in the file.
func TestCardKeyAppliesTheSuggestion(t *testing.T) {
	a, file := prApp(t)
	inside(a).Review.OpenCard(&prdata.Thread{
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
	*review.PartsForTest(inside(a).Review).Threads = []*prdata.Thread{th}
	inside(a).Review.OpenCard(th, "a.txt")
	a.Facts().Cur.Text().Buf.Cur = buffer.Pos{Row: 0, Col: 0}
	a.HandleKey(keys.Key{
		Code:        keys.KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.Facts().Card != nil || a.Facts().Cur.Text().Buf.Cur.Row != 9 {
		t.Errorf("Enter: card=%v row=%d", a.Facts().Card != nil, a.Facts().Cur.Text().Buf.Cur.Row)
	}
	inside(a).Review.OpenCard(th, "a.txt")
	a.HandleKey(textKey("r"))
	if inside(a).Review.Composer() == nil || !dicttest.In(inside(a).Review.Composer().Title().String(), dict.Dict.ReviewReplyLabel) {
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
	if inside(a).Review.Composer() != nil {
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
	if a.Facts().Card != nil {
		t.Error("Esc did not close the card")
	}
	// another key closes the card and goes on to the editor
	inside(a).Review.OpenCard(th, "a.txt")
	a.HandleKey(textKey("l"))
	if a.Facts().Card != nil || a.Facts().Cur.Text().Buf.Cur.Col != 1 {
		t.Errorf("l: card=%v col=%d", a.Facts().Card != nil, a.Facts().Cur.Text().Buf.Cur.Col)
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
	inside(a).Review.OpenOnMark(&thread, inside(a).Desk.RepoPath(a.Facts().Cur.Text().Path()), false)
	a.Facts().Card.ScrollBy(99)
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
	// making the popup keeps the scroll as it was, past the end; Fit brings
	// it back, so that one row up is seen at once
	top := func() int { return popupText(t, popupNamed(t, a, view.PopupCard)).View.Top }
	a.Facts().Card.ScrollBy(-1)
	if top() != last {
		t.Errorf("making the popup changed the scroll: one row up shows row %d", top())
	}
	a.Fit(r)
	a.Facts().Card.ScrollBy(-1)
	if top() != last-1 {
		t.Errorf("one row up after Fit shows row %d, want %d", top(), last-1)
	}
	if !strings.HasPrefix(p.Hint, " r reply  ") {
		t.Errorf("hint = %q", p.Hint)
	}
	row, _ := a.Panes().Texts.DiffOf(a.Facts().Cur.Text()).RowOf(thread.Lines.End())
	if p.At != (view.AtText{ID: a.Facts().Cur.Text().Path(), Row: row, Rows: 1, Col: 0, Above: false}) {
		t.Errorf("a card opened from a mark hangs from its line: %+v", p.At)
	}
	a.Facts().Card.ScrollBy(-99)
	if got := popupText(t, popupNamed(t, a, view.PopupCard)).Lines[0].Spans[0].Text; got != "@r" {
		t.Errorf("first row = %q, want the author", got)
	}
	inside(a).Review.OpenCard(&thread, "a.txt")
	if at := popupNamed(t, a, view.PopupCard).At; at != (view.AtPlace{Place: view.PlaceHead}) {
		t.Errorf("a card whose thread is not on the line of the cursor hangs from nothing: %+v", at)
	}
}

// While the comment editor is open, key releases are not asked for: a
// terminal that reports them loses the text an IME commits with Enter.
func TestComposerAsksNoKeyReleases(t *testing.T) {
	a, _ := prApp(t)
	inside(a).EditKeys.BackToNormal()
	if !a.Facts().WantsReleases {
		t.Fatal("releases are not asked for before composing")
	}
	state.SpaceMode(a.State, "v", "S")
	if inside(a).Review.Composer() == nil {
		t.Fatal("no editor for the review body")
	}
	if a.Facts().WantsReleases {
		t.Error("key releases asked for while composing")
	}
}

// When the list of changes cannot be read any more, diff mode goes back to
// comparing with HEAD, and shows no pull request. What is being written for the
// pull request by then, and what its open card does, still go to it.
func TestReviewGoesOutAfterTheListFailed(t *testing.T) {
	press := func(a *editor, code rune, mod keys.Mod) []event.Effect {
		return a.Update(keys.Key{Code: code, Mod: mod, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
	}
	write := func(a *editor) []event.Effect {
		inside(a).Review.Composer().Input().SetValue("looks fine")
		return press(a, keys.KeyEnter, keys.ModCtrl)
	}
	card := func(a *editor) {
		if state.SpaceMode(a.State, "v", "t"); a.Facts().Card == nil {
			t.Fatal("setup: no card")
		}
	}
	for _, c := range []struct {
		what string
		open func(a *editor)                // before the list fails
		send func(a *editor) []event.Effect // after it
	}{
		{
			what: "a review",
			open: func(a *editor) { state.SpaceMode(a.State, "v", "S") },
			send: write,
		},
		{
			what: "a reply",
			open: func(a *editor) { card(a); press(a, 'r', 0) },
			send: write,
		},
		{
			what: "a thread resolved",
			open: card,
			send: func(a *editor) []event.Effect { return press(a, 'x', 0) },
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
			*review.PartsForTest(inside(a).Review).Threads = []*prdata.Thread{&thread}
			a.Facts().Cur.Text().Buf.Cur = buffer.Pos{Row: 9, Col: 0}
			c.open(a)
			gitIn(t, a.Facts().Root, "branch", "-q", "-D", "main")
			settle(a, a.Diffs().Reload())
			if inside(a).Desk.Diff().PrShown() || !inside(a).Status.Bad() {
				t.Fatalf("setup: the list was read: %s", inside(a).Status.Msg().String())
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
	press := func(a *editor, code rune, mod keys.Mod) []event.Effect {
		return a.Update(keys.Key{Code: code, Mod: mod, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
	}
	comes := map[string]func(a *editor, pr *prdata.Info){
		"found": func(a *editor, pr *prdata.Info) { prFound(a, pr, false) },
		"checked out": func(a *editor, pr *prdata.Info) {
			a.HandleEvent(event.PullReply{Reply: pullreq.CheckedOut{Seq: inside(a).Desk.Diff().PrSeq(), PR: pr, Right: gitdiff.RightWork, Err: nil}})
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
				a.Facts().Cur.Text().Buf.Cur = buffer.Pos{Row: 9, Col: 0}
				if state.SpaceMode(a.State, "v", c.key); inside(a).Review.Composer() == nil {
					t.Fatalf("setup: nothing is written: %s", inside(a).Status.Msg().String())
				}
				inside(a).Review.Composer().Input().SetValue("mine")
				other := *inside(a).Desk.Diff().Pr()
				other.Number, other.ID = 8, "PR_8"
				come(a, &other)
				if inside(a).Desk.Diff().Pr().Number != 7 || inside(a).Review.Composer() == nil {
					t.Fatalf("#%d is shown, writing %v", inside(a).Desk.Diff().Pr().Number, inside(a).Review.Composer() != nil)
				}
				effs := press(a, keys.KeyEnter, keys.ModCtrl)
				if *review.PartsForTest(inside(a).Review).Num != 7 || len(*review.PartsForTest(inside(a).Review).Pending) != c.waiting {
					t.Errorf("#%d has %d comments waiting", *review.PartsForTest(inside(a).Review).Num, len(*review.PartsForTest(inside(a).Review).Pending))
				}
				if c.key == "S" {
					if sent, ok := pullReply(t, effs).(pullreq.Sent); !ok || sent.Num != 7 {
						t.Errorf("sent: %+v", sent)
					}
				}
				if !inside(a).Ask.Asking() || inside(a).Ask.Current().Prompt.String() != dict.Current().DiffDiscardWriting(7, 8) {
					t.Fatalf("asked: %+v", inside(a).Ask.Current())
				}
				press(a, 'y', 0)
				if inside(a).Desk.Diff().Pr().Number != 8 || *review.PartsForTest(inside(a).Review).Num != 8 || len(*review.PartsForTest(inside(a).Review).Pending) != 0 {
					t.Errorf("after y: #%d is shown, #%d has %d comments", inside(a).Desk.Diff().Pr().Number, *review.PartsForTest(inside(a).Review).Num, len(*review.PartsForTest(inside(a).Review).Pending))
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
				a.Facts().Cur.Text().Buf.Cur = buffer.Pos{Row: row, Col: 0}
				if state.SpaceMode(a.State, "v", "c"); inside(a).Review.Composer() == nil {
					t.Fatalf("setup: nothing is written: %s", inside(a).Status.Msg().String())
				}
				inside(a).Review.Composer().Input().SetValue("mine")
				a.Update(keys.Key{Code: keys.KeyEnter, Mod: keys.ModCtrl, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
			}
			if before > 0 {
				write(9)
			}
			other := *inside(a).Desk.Diff().Pr()
			other.Number, other.ID, other.HeadRefName = 8, "PR_8", "other"
			prFound(a, &other, false)
			if before > 0 {
				pressKeys(a, "y") // the comment is given up
			}
			ended := event.PullReply{Reply: pullreq.CheckedOut{Seq: inside(a).Desk.Diff().PrSeq(), PR: &other, Right: gitdiff.RightWork, Err: nil}}
			write(8)
			a.HandleEvent(ended)
			want := dict.Current().DiffDiscardComments(7, before+1, 8)
			if inside(a).Desk.Diff().Pr().Number != 7 || !inside(a).Ask.Asking() || inside(a).Ask.Current().Prompt.String() != want {
				t.Fatalf("#%d is shown, asked %+v, want %s", inside(a).Desk.Diff().Pr().Number, inside(a).Ask.Current(), want)
			}
			if ops.AnswerKey(inside(a).Ask, "n"); inside(a).Desk.Diff().Pr().Number != 7 || len(*review.PartsForTest(inside(a).Review).Pending) != before+1 {
				t.Errorf("after n: #%d is shown with %d comments", inside(a).Desk.Diff().Pr().Number, len(*review.PartsForTest(inside(a).Review).Pending))
			}
			if want := fmt.Sprintf(dict.Current().DiffSwitched(8, "%s"), inside(a).Pulls.Branch()); inside(a).Status.Msg().String() != want {
				t.Errorf("after n: msg = %s, want %s", inside(a).Status.Msg().String(), want)
			}
		})
	}
}
