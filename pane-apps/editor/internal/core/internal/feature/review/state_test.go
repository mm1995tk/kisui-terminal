package review_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// pull is pull request num on host ("" is GitHub).
func pull(num int, host string) *prdata.Info {
	info := prdata.Info{
		ID:          "PR",
		Number:      num,
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string `json:"login"`
		}{Login: ""},
		Host: host,
	}
	return &info
}

// thread is a thread of a.go on lines at that says bodies.
func thread(id string, at prline.Range, bodies ...string) *prdata.Thread {
	t := prdata.Thread{
		ID:       id,
		Path:     "a.go",
		Lines:    at,
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  id == "",
		Comments: make([]prdata.Comment, len(bodies)),
	}
	for i, b := range bodies {
		t.Comments[i] = prdata.Comment{Author: "r", Body: b, Created: time.Time{}}
	}
	return &t
}

// reviewing is the review of pull request 7 with threads read.
func reviewing(threads ...*prdata.Thread) *review.State {
	s := review.NewState()
	s.Show(pull(7, ""))
	read(&s, pull(7, ""), threads...)
	return &s
}

// read has the review of pr, the pull request shown, read again, with threads.
func read(s *review.State, pr *prdata.Info, threads ...*prdata.Thread) {
	for _, o := range s.Load(pr) {
		if l, ok := o.(review.Load); ok {
			s.Take(review.Loaded{Seq: l.Seq, Num: pr.Number, Sync: s.Sync(), Data: prdata.Review{Threads: threads, Viewed: nil}, Err: nil}, pr)
		}
	}
}

// pending is the comments on a.go that are not sent yet.
func pending(s *review.State) []*prdata.Thread {
	return slices.DeleteFunc(s.ThreadsIn("a.go"), func(t *prdata.Thread) bool { return !t.Pending })
}

// comment writes a comment that says text on line of a.go, which is not sent yet.
func comment(t *testing.T, s *review.State, line int, text string) *prdata.Thread {
	t.Helper()
	s.CommentOnLines(spot(head(line), true), pull(7, ""), you)
	write(t, s, text)
	written := pending(s)
	if len(written) == 0 {
		t.Fatal("no comment was written")
	}
	return written[len(written)-1]
}

// notice checks that outs is one Notice, and gives its message.
func notice(t *testing.T, outs []review.Outcome) msg.Msg {
	t.Helper()
	if len(outs) != 1 {
		t.Fatalf("outcomes = %#v", outs)
	}
	n, ok := outs[0].(review.Notice)
	if !ok {
		t.Fatalf("outcomes = %#v", outs)
	}
	return n.Msg
}

// write types text in the comment editor and submits it.
func write(t *testing.T, s *review.State, text string) []review.Outcome {
	t.Helper()
	if s.Composer() == nil {
		t.Fatal("no comment editor")
	}
	s.Composer().Input().SetValue(text)
	return s.Key(press(keys.KeyEnter, keys.ModCtrl))
}

func press(code rune, mod keys.Mod) keys.Key {
	return keys.Key{Code: code, Mod: mod, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false}
}

func you() string { return "you" }

func head(line int) prline.Range { return prline.Line(prline.Head, line) }

func spot(at prline.Range, inDiff bool, text ...string) review.Spot {
	return review.Spot{Path: "a.go", Lines: at, InDiff: inDiff, Text: text}
}

// Another pull request starts afresh; the same one, and HEAD, keep what was
// read and written, also a comment being written. The card closes either way.
func TestShowKeepsOrDropsTheReview(t *testing.T) {
	theirs := thread("T", head(3), "x")
	s := reviewing(theirs)
	comment(t, s, 4, "mine")
	s.Compose(msg.S("t"), "", nil, nil)
	if n, writing := s.Discards(7); n != 0 || writing {
		t.Errorf("the same one discards %d, writing %v", n, writing)
	}
	if n, writing := s.Discards(8); n != 1 || !writing {
		t.Errorf("another one discards %d, writing %v", n, writing)
	}
	for _, pr := range []*prdata.Info{nil, pull(7, "")} {
		s.OpenCard(theirs, "a.go")
		s.Show(pr)
		if s.Card() != nil || len(s.ThreadsIn("a.go")) != 2 || len(pending(s)) != 1 || s.Num() != 7 || s.Composer() == nil {
			t.Fatalf("shown again: %+v", s)
		}
	}
	if pr := pull(7, ""); !slices.Equal(s.Load(pr), []review.Outcome{review.Load{Seq: 2, PR: pr}}) {
		t.Error("the loads are counted from the start again")
	}
	other := pull(8, "")
	s.Show(other)
	if s.Num() != 8 || len(s.ThreadsIn("a.go")) != 0 || s.Composer() != nil {
		t.Errorf("another pull request: %+v", s)
	}
	if !slices.Equal(s.Load(other), []review.Outcome{review.Load{Seq: 1, PR: other}}) {
		t.Error("the loads of another pull request go on from those of the last one")
	}
}

// Only the last load of the pull request shown is taken. The open card goes on
// with its thread as it was read, and closes when the thread is gone.
func TestTakeTheLastLoadOnly(t *testing.T) {
	was, fresh := thread("T", head(3), "x"), thread("T", head(3), "x", "reply")
	s := reviewing(was)
	pr := pull(7, "")
	s.Load(pr)
	load, ok := s.Load(pr)[0].(review.Load)
	if !ok || load.PR != pr {
		t.Fatal("nothing to load")
	}
	loaded := func(seq, num int, err error, threads ...*prdata.Thread) review.Loaded {
		return review.Loaded{
			Seq:  seq,
			Num:  num,
			Sync: prdata.Sync{Known: true, Ahead: 0, Behind: 2, NotFetched: false},
			Data: prdata.Review{Threads: threads, Viewed: nil},
			Err:  err,
		}
	}
	s.OpenCard(was, "a.go")
	for what, outs := range map[string][]review.Outcome{
		"an older load":           s.Take(loaded(load.Seq-1, 7, nil, fresh), pull(7, "")),
		"another pull request":    s.Take(loaded(load.Seq, 8, nil, fresh), pull(7, "")),
		"another one shown since": s.Take(loaded(load.Seq, 7, nil, fresh), pull(8, "")),
		"none shown since":        s.Take(loaded(load.Seq, 7, nil, fresh), nil),
	} {
		if outs != nil || s.ThreadsIn("a.go")[0] != was || s.Sync().Known {
			t.Fatalf("%s was taken: %#v", what, outs)
		}
	}
	outs := s.Take(loaded(load.Seq, 7, errors.New("no"), fresh), pull(7, ""))
	if len(outs) != 2 || outs[1] != (review.Reread{}) || s.ThreadsIn("a.go")[0] != was || s.Sync().Behind != 2 {
		t.Errorf("a review that could not be read: %#v", outs)
	}
	if n, ok := outs[0].(review.Notice); !ok || !n.Bad {
		t.Errorf("the error is not told: %#v", outs)
	}
	outs = s.Take(loaded(load.Seq, 7, nil, fresh), pull(7, ""))
	if len(outs) != 1 || outs[0] != (review.Reread{}) || s.Card() == nil || s.Card().Thread() != fresh {
		t.Errorf("taken: %#v, card %+v", outs, s.Card())
	}
	s.Take(loaded(load.Seq, 7, nil), pull(7, ""))
	if s.Card() != nil {
		t.Error("the card of a thread that is gone stays")
	}
}

// The thread with its mark on the row of the cursor opens, or the only one of
// the file; otherwise the person picks one.
func TestOpenThread(t *testing.T) {
	one, two := thread("1", head(3), "first\nmore"), thread("2", prline.Line(prline.Base, 3), "x")
	s := reviewing(one)
	if key := notice(t, s.OpenThread("", nil)); !dicttest.Is(key, dict.Dict.ReviewOpenFile) {
		t.Errorf("no file: %s", key)
	}
	if key := notice(t, s.OpenThread("b.go", nil)); !dicttest.Is(key, dict.Dict.ReviewNoComments) {
		t.Errorf("no threads: %s", key)
	}
	if outs := s.OpenThread("a.go", nil); outs != nil || s.Card() == nil || s.Card().Thread() != one {
		t.Errorf("the only thread: %#v, card %+v", outs, s.Card())
	}
	s = reviewing(one, two)
	if outs := s.OpenThread("a.go", []prline.Range{prline.Line(prline.Base, 3)}); outs != nil || s.Card().Thread() != two {
		t.Errorf("the thread of the cursor line: %#v, card %+v", outs, s.Card())
	}
	s.CloseCard()
	outs := s.OpenThread("a.go", []prline.Range{head(9)})
	pick, ok := outs[0].(review.Pick)
	if !ok || len(outs) != 1 || len(pick.Rows) != 2 || s.Card() != nil {
		t.Fatalf("two threads: %#v", outs)
	}
	if label := pick.Rows[0].Label.String(); !strings.HasSuffix(label, "first") {
		t.Errorf("the row of a thread is %q, want its first line", label)
	}
	s.Picked(pick.Rows[1])
	if s.Card() == nil || s.Card().Thread() != two || s.Card().Path() != "a.go" {
		t.Errorf("picked: card %+v", s.Card())
	}
}

// A comment is kept until the review is sent, on the lines the cursor was on
// when it was started.
func TestCommentOnLines(t *testing.T) {
	s := reviewing()
	pr := pull(7, "")
	outs := s.CommentOnLines(spot(prline.Lines(prline.Head, 3, 4), true, "old"), pr, you)
	if len(outs) != 1 || outs[0] != (review.Composing{}) {
		t.Fatalf("outcomes = %#v", outs)
	}
	if outs := write(t, s, "  "); outs != nil || s.Composer() == nil {
		t.Errorf("an empty comment was taken: %#v", outs)
	}
	if key := notice(t, write(t, s, " why? ")); !dicttest.Is(key, dict.Dict.ReviewCommentAdded) || s.Composer() != nil {
		t.Errorf("written: %s", key)
	}
	if len(pending(s)) != 1 {
		t.Fatalf("pending = %v", pending(s))
	}
	if p := pending(s)[0]; !p.Pending || p.File || p.Lines != prline.Lines(prline.Head, 3, 4) || p.Comments[0].Body != "why?" || p.Comments[0].Author != "you" {
		t.Errorf("the comment is %+v", p)
	}
	s.CommentOnFile("a.go", pr, you)
	write(t, s, "all of it")
	if len(pending(s)) != 2 || !pending(s)[1].File || pending(s)[1].Lines.HasLine() {
		t.Errorf("a comment on a file: %+v", pending(s))
	}
	if key := s.Note("a.go", false); !dicttest.Is(key, dict.Dict.ReviewFileThreadCount) {
		t.Errorf("the note of the file is %s", key)
	}
	if s.Unsent().IsZero() {
		t.Error("the unsent comments are not told")
	}
	// Esc leaves everything as it was
	s.CommentOnFile("a.go", pr, you)
	if key := notice(t, s.Key(press(keys.KeyEscape, 0))); !dicttest.Is(key, dict.Dict.ReviewInputCancelled) || s.Composer() != nil || len(pending(s)) != 2 {
		t.Errorf("Esc: %s, %d pending", key, len(pending(s)))
	}
}

// What a host does not take is refused before anything is written.
func TestCommentsAHostDoesNotTake(t *testing.T) {
	run := prline.Lines(prline.Head, 3, 4)
	for _, c := range []struct {
		host string
		at   review.Spot
		want any
	}{
		{host: "", at: spot(run, false), want: dict.Dict.ReviewOutOfDiff},
		{host: prdata.GitLab, at: spot(run, false), want: dict.Dict.ReviewOutOfDiffNear},
		{host: prdata.Forgejo, at: spot(run, true), want: dict.Dict.ForgejoNoRange},
	} {
		s := reviewing()
		if key := notice(t, s.CommentOnLines(c.at, pull(7, c.host), you)); !dicttest.Is(key, c.want) || s.Composer() != nil {
			t.Errorf("host %q: %s", c.host, key)
		}
	}
	s := reviewing()
	if key := notice(t, s.CommentOnFile("a.go", pull(7, prdata.Forgejo), you)); !dicttest.Is(key, dict.Dict.ForgejoNoFile) || s.Composer() != nil {
		t.Errorf("a file on Forgejo: %s", key)
	}
}

// Ctrl+S puts the lines in a block, on a line of its own.
func TestSuggestionBlock(t *testing.T) {
	s := reviewing()
	s.CommentOnLines(spot(head(3), true, "a", "b"), pull(7, ""), you)
	s.Composer().Input().InsertString("see")
	s.Key(press('s', keys.ModCtrl))
	if got := s.Composer().Input().Value(); got != "see\n```suggestion\na\nb\n```\n" {
		t.Errorf("the block is %q", got)
	}
	s.CommentOnLines(spot(prline.Line(prline.Base, 3), true), pull(7, ""), you)
	if key := notice(t, s.Key(press('s', keys.ModCtrl))); !dicttest.Is(key, dict.Dict.ReviewSuggestOnLine) || s.Composer().Input().Value() != "" {
		t.Errorf("without lines: %s", key)
	}
}

// A review goes out with the comments that wait when it is submitted. They
// leave the list only when it was sent, with those written since staying.
func TestSendTheReview(t *testing.T) {
	s := reviewing()
	first := comment(t, s, 3, "one")
	if outs := s.StartSend(review.RequestChanges, pull(7, "")); len(outs) != 1 || outs[0] != (review.Composing{}) {
		t.Fatalf("outcomes = %#v", outs)
	}
	outs := write(t, s, "")
	if len(outs) != 2 {
		t.Fatalf("outcomes = %#v", outs)
	}
	send, ok := outs[1].(review.Send)
	if !ok || send.Verdict != review.RequestChanges || send.Body != "" || !slices.Equal(send.Threads, pending(s)) {
		t.Fatalf("to send: %#v", outs[1])
	}
	later := comment(t, s, 5, "two")
	s.OpenCard(first, "a.go")
	outs = s.TakeSent(send.Sent(7, msg.ErrOf(msg.S("no"))), pull(7, ""))
	if key := notice(t, outs); key.String() != "no" || !outs[0].(review.Notice).Bad || len(pending(s)) != 2 || s.Card() == nil {
		t.Errorf("a failed send: %#v, %d pending", outs, len(pending(s)))
	}
	shown := pull(7, "")
	outs = s.TakeSent(send.Sent(7, nil), shown)
	if len(outs) != 2 || outs[1] != (review.Load{Seq: 2, PR: shown}) || !slices.Equal(pending(s), []*prdata.Thread{later}) || s.Card() != nil {
		t.Errorf("sent: %#v, pending %v", outs, pending(s))
	}
	// it went to a pull request that is not shown any more
	if key := notice(t, s.TakeSent(send.SentAs(7, msg.S("but")), pull(8, ""))); key.String() != "but" {
		t.Errorf("another one is shown: %s", key)
	}
}

// A review that says nothing is not sent, but for an approval.
func TestSendNeedsSomething(t *testing.T) {
	for v, want := range map[review.Verdict]bool{review.Approve: true, review.RequestChanges: false, review.CommentOnly: false} {
		s := reviewing()
		s.StartSend(v, pull(7, ""))
		outs := write(t, s, "")
		_, sent := outs[len(outs)-1].(review.Send)
		if sent != want {
			t.Errorf("%s without a word: %#v", v, outs)
		}
	}
}

// What is sent goes to the pull request that the review belongs to, as it was
// last read, also when diff mode compares with HEAD by then.
func TestSendToThePullRequestOfTheReview(t *testing.T) {
	s := reviewing()
	s.StartSend(review.Approve, pull(7, ""))
	last := pull(7, "")
	s.Load(last)
	s.Show(nil)
	outs := write(t, s, "")
	if send, ok := outs[len(outs)-1].(review.Send); !ok || send.PR != last {
		t.Errorf("to send: %#v", outs)
	}
}

// The keys of a card: a comment that is not sent yet is edited and deleted, a
// thread of the host is replied to and resolved.
func TestCardKeys(t *testing.T) {
	theirs, pr := thread("T", head(3), "x"), pull(7, "")
	s := reviewing(theirs)
	s.Show(pr)
	mine := comment(t, s, 4, "mine")
	s.OpenCard(mine, "a.go")
	s.EditCard(nil)
	if v := s.Composer().Input().Value(); v != "mine" {
		t.Errorf("editing starts from %q", v)
	}
	if outs := write(t, s, "better"); outs != nil || mine.Comments[0].Body != "better" {
		t.Errorf("edited: %#v, %q", outs, mine.Comments[0].Body)
	}
	if key := notice(t, s.DeleteCard()); !dicttest.Is(key, dict.Dict.ReviewDeletedUnsent) || s.Card() != nil || len(pending(s)) != 0 {
		t.Errorf("deleted: %s, %d pending", key, len(pending(s)))
	}
	s.OpenCard(theirs, "a.go")
	s.ReplyCard()
	if outs := write(t, s, "ok"); len(outs) != 2 || outs[1] != (review.Reply{PR: pr, ID: "T", Body: "ok"}) {
		t.Errorf("reply: %#v", outs)
	}
	if outs := s.ResolveCard(); len(outs) != 1 || outs[0] != (review.Resolve{PR: pr, ID: "T", Resolve: true}) {
		t.Errorf("resolve: %#v", outs)
	}
	theirs.Resolved = true
	outs := s.ResolveCard()
	if len(outs) != 1 || outs[0] != (review.Resolve{PR: pr, ID: "T", Resolve: false}) {
		t.Errorf("reopen: %#v", outs)
	}
	if r, ok := outs[0].(review.Resolve); !ok || !dicttest.Is(r.Sent(7, nil).Done, dict.Dict.ReviewReopened) {
		t.Errorf("reopened: %#v", outs)
	}
}

// Enter on a card moves to the line of the file; lines of the base count in
// another version of it.
func TestGotoThread(t *testing.T) {
	gone := thread("T", prline.None(prline.Head), "x")
	gone.Outdated = true
	for _, c := range []struct {
		th   *prdata.Thread
		line int
	}{
		{th: thread("T", prline.Lines(prline.Head, 3, 5), "x"), line: 5},
		{th: thread("T", prline.Line(prline.Base, 3), "x"), line: 0},
		{th: gone, line: 0},
	} {
		s := reviewing(c.th)
		s.OpenCard(c.th, "a.go")
		if outs := s.GotoThread(); len(outs) != 1 || outs[0] != (review.Goto{Path: "a.go", Line: c.line}) || s.Card() != nil {
			t.Errorf("%+v: %#v", c.th.Lines, outs)
		}
	}
}

// The last block of a thread is its suggestion. A thread of the base has none:
// its lines are not in the file.
func TestSuggestion(t *testing.T) {
	th := thread("T", prline.Lines(prline.Head, 2, 3),
		"前\n```suggestion\nold\n```", "直しました\n```suggestion\nnew1\nnew2\n```\n後")
	if got := review.Suggestion(th); !slices.Equal(got, []string{"new1", "new2"}) {
		t.Errorf("got %q", got)
	}
	if got := review.Suggestion(thread("T", head(1), "```suggestion\n```")); got == nil || len(got) != 0 {
		t.Errorf("empty suggestion: %q", got)
	}
	if review.Suggestion(thread("T", head(1), "```go\nx\n```")) != nil {
		t.Error("a go block is not a suggestion")
	}
	if review.Suggestion(thread("T", prline.Line(prline.Base, 1), "```suggestion\nx\n```")) != nil {
		t.Error("a suggestion on a line of the base can be applied")
	}
}

// A suggestion replaces the lines of its thread; an empty one takes them out
// with their line break.
func TestApplySuggestion(t *testing.T) {
	file := [][]rune{[]rune("a"), []rune("bb"), []rune("c")}
	for _, c := range []struct {
		at, block  string
		lines      prline.Range
		start, end [2]int
		text       string
		ok         bool
	}{
		{at: "one line", lines: head(2), block: "B\nB2\n", start: [2]int{1, 0}, end: [2]int{1, 2}, text: "B\nB2", ok: true},
		{at: "delete in the middle", lines: head(2), block: "", start: [2]int{1, 0}, end: [2]int{2, 0}, text: "", ok: true},
		{at: "delete the last", lines: head(3), block: "", start: [2]int{1, 2}, end: [2]int{2, 1}, text: "", ok: true},
		{at: "past the end", lines: head(4), block: "B\n", start: [2]int{0, 0}, end: [2]int{0, 0}, text: "", ok: false},
	} {
		th := thread("T", c.lines, "```suggestion\n"+c.block+"```")
		s := reviewing(th)
		s.OpenCard(th, "a.go")
		if key := notice(t, s.ApplySuggestion(true)); !dicttest.Is(key, dict.Dict.ReviewSuggestionLocal) {
			t.Errorf("%s, stale: %s", c.at, key)
		}
		outs := s.ApplySuggestion(false)
		apply, ok := outs[0].(review.Apply)
		if !ok || apply.Path != "a.go" || s.Card() == nil {
			t.Fatalf("%s: %#v", c.at, outs)
		}
		edit, _, ok := apply.Edit(file)
		got := [2][2]int{{edit.Start.Row, edit.Start.Col}, {edit.End.Row, edit.End.Col}}
		if ok != c.ok || got != [2][2]int{c.start, c.end} || edit.Text != c.text {
			t.Errorf("%s: %+v, %v", c.at, edit, ok)
		}
	}
}

// The mark of a file as viewed is the host's; where the editor keeps it, the
// words say so. An answer for another pull request is dropped.
func TestViewed(t *testing.T) {
	s, pr := reviewing(), pull(7, "")
	if key := notice(t, s.ToggleViewed("", pull(7, ""))); !dicttest.Is(key, dict.Dict.ReviewOpenFile) {
		t.Errorf("no file: %s", key)
	}
	if outs := s.ToggleViewed("a.go", pr); len(outs) != 1 || outs[0] != (review.SetViewed{PR: pr, Path: "a.go", Viewed: true}) {
		t.Errorf("mark: %#v", outs)
	}
	set := review.ViewedSet{Num: 7, Path: "a.go", Viewed: true, Err: nil}
	off := review.ViewedSet{Num: 7, Path: "a.go", Viewed: false, Err: nil}
	if outs := s.TakeViewed(set, pull(8, "")); outs != nil || s.IsViewed("a.go") {
		t.Errorf("another pull request: %#v", outs)
	}
	for host, want := range map[string]any{"": dict.Dict.ReviewViewedOn, prdata.GitLab: dict.Dict.ReviewViewedOnLocal, prdata.Forgejo: dict.Dict.ReviewViewedOnLocalForgejo} {
		if key := notice(t, s.TakeViewed(off, pull(7, host))); !dicttest.Is(key, dict.Dict.ReviewViewedOff) || s.IsViewed("a.go") {
			t.Errorf("host %q, not viewed: %s", host, key)
		}
		if key := notice(t, s.TakeViewed(set, pull(7, host))); !dicttest.Is(key, want) || !s.IsViewed("a.go") {
			t.Errorf("host %q: %s", host, key)
		}
	}
	if outs := s.ToggleViewed("a.go", pr); len(outs) != 1 || outs[0] != (review.SetViewed{PR: pr, Path: "a.go", Viewed: false}) {
		t.Errorf("take the mark away: %#v", outs)
	}
}

// A card shows the rows in view, and its scroll stops at the last page.
func TestCardScroll(t *testing.T) {
	s := reviewing()
	s.OpenCard(thread("T", head(3), "x"), "a.go")
	c := s.Card()
	c.ScrollBy(-1)
	if top, rows := c.InView(10, 4); top != 0 || rows != 4 {
		t.Errorf("the top: %d rows from %d", rows, top)
	}
	c.ScrollBy(99)
	if top, rows := c.InView(10, 4); top != 6 || rows != 4 {
		t.Errorf("past the end: %d rows from %d", rows, top)
	}
	if top, _ := c.InView(200, 4); top != 99 {
		t.Errorf("more rows came: from %d, want where it was scrolled to", top)
	}
	if top, rows := c.InView(3, 4); top != 0 || rows != 3 {
		t.Errorf("all of it fits: %d rows from %d", rows, top)
	}
	c.Fit(10, 4)
	if top, _ := c.InView(200, 4); top != 6 {
		t.Errorf("after Fit, more rows came: from %d", top)
	}
}

// Writing after a switch to another pull request started is told from what was
// given up then: a new comment, one edited again, and one being written.
func TestWroteSinceLeaving(t *testing.T) {
	for _, c := range []struct {
		what string
		do   func(s *review.State, given *prdata.Thread)
		want bool
	}{
		{
			what: "nothing",
			do:   func(*review.State, *prdata.Thread) {},
			want: false,
		},
		{
			what: "a new comment",
			do:   func(s *review.State, _ *prdata.Thread) { comment(t, s, 5, "new") },
			want: true,
		},
		{
			what: "one being written",
			do:   func(s *review.State, given *prdata.Thread) { s.OpenCard(given, "a.go"); s.EditCard(nil) },
			want: true,
		},
		{
			what: "one edited",
			do: func(s *review.State, given *prdata.Thread) {
				s.OpenCard(given, "a.go")
				s.EditCard(nil)
				write(t, s, "again")
			},
			want: true,
		},
		{
			what: "one deleted",
			do:   func(s *review.State, given *prdata.Thread) { s.OpenCard(given, "a.go"); s.DeleteCard() },
			want: false,
		},
	} {
		s := reviewing()
		given := comment(t, s, 4, "mine")
		comment(t, s, 3, "too")
		s.Leave()
		if c.do(s, given); s.WroteSinceLeaving() != c.want {
			t.Errorf("%s: written since: %v, want %v", c.what, !c.want, c.want)
		}
	}
}

// A card that the pointer rested on takes no keys and goes with the pointer; one that
// was opened with a key or a press takes them, and stays until it is closed.
func TestWhoOpenedTheCard(t *testing.T) {
	th, other := thread("T", head(3), "x"), thread("U", head(4), "y")
	for _, c := range []struct {
		what            string
		open            func(s *review.State)
		keys, onMark    bool
		staysForPointer bool
	}{
		{what: "a key", open: func(s *review.State) { s.OpenThread("a.go", []prline.Range{head(3)}) }, keys: true, onMark: false, staysForPointer: true},
		{what: "a press on the mark", open: func(s *review.State) { s.OpenOnMark(th, "a.go", false) }, keys: true, onMark: true, staysForPointer: true},
		{what: "the pointer", open: func(s *review.State) { s.RestOnMark(th, "a.go") }, keys: false, onMark: true, staysForPointer: false},
	} {
		s := reviewing(th, other)
		c.open(s)
		if s.Card() == nil || s.Card().Thread() != th {
			t.Fatalf("%s: card %+v", c.what, s.Card())
		}
		if s.CardTakesKeys() != c.keys || s.PointerCard() == c.keys || s.Card().OnMark() != c.onMark {
			t.Errorf("%s: takes keys %v, by the pointer %v, on the mark %v", c.what, s.CardTakesKeys(), s.PointerCard(), s.Card().OnMark())
		}
		// resting on the mark of the thread that is shown changes nothing
		if was := s.Card(); s.RestOnMark(th, "a.go") || s.Card() != was {
			t.Errorf("%s: the card opened again", c.what)
		}
		if s.ClosePointerCard(); (s.Card() != nil) != c.staysForPointer {
			t.Errorf("%s: the pointer going leaves card %+v", c.what, s.Card())
		}
		if !s.RestOnMark(other, "a.go") || s.Card().Thread() != other || s.CardTakesKeys() {
			t.Errorf("%s: then resting on another mark: card %+v", c.what, s.Card())
		}
	}
}

// A card open while the review is read again goes on as it was opened: one the pointer
// opened still takes no keys and closes with the pointer, and one on a mark stays there.
func TestCardStaysAsItWasOpenedOnReread(t *testing.T) {
	old := thread("T", head(3), "x")
	for _, c := range []struct {
		what         string
		open         func(s *review.State)
		keys, onMark bool
	}{
		{what: "a key", open: func(s *review.State) { s.OpenCard(old, "a.go") }, keys: true, onMark: false},
		{what: "a press on the mark", open: func(s *review.State) { s.OpenOnMark(old, "a.go", false) }, keys: true, onMark: true},
		{what: "the pointer", open: func(s *review.State) { s.RestOnMark(old, "a.go") }, keys: false, onMark: true},
	} {
		s := reviewing(old)
		c.open(s)
		again := thread("T", head(3), "x")
		read(s, pull(7, ""), again)
		if s.Card() == nil || s.Card().Thread() != again {
			t.Fatalf("%s: card %+v", c.what, s.Card())
		}
		if s.CardTakesKeys() != c.keys || s.Card().OnMark() != c.onMark {
			t.Errorf("%s: after the review is read again: takes keys %v, on the mark %v", c.what, s.CardTakesKeys(), s.Card().OnMark())
		}
	}
}

// The card gives way to the comment editor, and is there again after it.
func TestCardUnderTheCommentEditor(t *testing.T) {
	s := review.NewState()
	if s.CardShown() || s.CardTakesKeys() || s.PointerCard() || s.Composing() {
		t.Error("something is open at the start")
	}
	s.OpenCard(thread("T", head(3), "x"), "a.go")
	s.ReplyCard()
	if s.CardShown() || !s.Composing() || s.Card() == nil {
		t.Errorf("replying: the card is shown %v, writing %v, card %+v", s.CardShown(), s.Composing(), s.Card())
	}
	s.Paste("a\nb")
	if got := s.Composer().Input().Value(); got != "a\nb" {
		t.Errorf("pasted: %q", got)
	}
	s.Key(press(keys.KeyEscape, 0))
	if !s.CardShown() || s.Composing() || s.Composer() != nil {
		t.Errorf("Esc: the card is shown %v, writing %v", s.CardShown(), s.Composing())
	}
}
