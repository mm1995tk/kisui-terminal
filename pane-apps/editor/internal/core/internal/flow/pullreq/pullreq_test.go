package pullreq_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost/glabfake"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// waits is the pull requests of num on the desk of an editor, with n comments on it that
// are not sent.
func waits(t *testing.T, num, n int) (*pullreq.State, *desk.State) {
	t.Helper()
	root := t.TempDir()
	s := pullreq.New(root, worktree.Repo{Top: root, Branch: "feature"})
	d := desk.New(desk.Place{Root: root, Top: root, Single: false}, nil)
	pr := pull(num)
	s.ReviewDid(&d, nil)
	s.DiffDid(&d, d.Diff().Show(gitdiff.BasePR, gitdiff.RightWork, pr))
	for range n {
		s.Review().CommentOnFile("a.txt", pr, dict.Current().ReviewYou)
		write(&s, "mine")
	}
	return &s, &d
}

// write writes text in the comment editor and ends it.
func write(s *pullreq.State, text string) {
	s.Review().Composer().Input().SetValue(text)
	s.Review().Key(keys.Key{Code: keys.KeyEnter, Mod: keys.ModCtrl, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
}

func pull(num int) *prdata.Info {
	info := prdata.Info{
		Number:      num,
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "feature",
		BaseRefName: "main",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string `json:"login"`
		}{Login: ""},
		Host: "",
	}
	return &info
}

// comes has pull request num found by the host.
func comes(s *pullreq.State, d *desk.State, num int) []pullreq.Outcome {
	g := d.Diff()
	g.Compare(num, gitdiff.RightWork)
	return s.Take(d, pullreq.Found{Seq: g.PrSeq(), Num: num, Refresh: false, Right: gitdiff.RightWork, Pr: pull(num)})
}

// asked is the question among outs, nil when there is none.
func asked(outs []pullreq.Outcome) *pullreq.Ask {
	for _, o := range outs {
		if q, ok := o.(pullreq.Ask); ok {
			return &q
		}
	}
	return nil
}

func TestCommentsNotSentAreAskedAbout(t *testing.T) {
	for _, c := range []struct {
		name    string
		n       int  // the comments on #7 that are not sent
		writing bool // another is being written
		num     int  // the pull request that is opened
		want    string
	}{
		{name: "nothing written", n: 0, writing: false, num: 8, want: ""},
		{name: "the same pull request", n: 2, writing: true, num: 7, want: ""},
		{name: "comments", n: 2, writing: false, num: 8, want: dict.Current().DiffDiscardComments(7, 2, 8)},
		{name: "being written", n: 0, writing: true, num: 8, want: dict.Current().DiffDiscardWriting(7, 8)},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, d := waits(t, 7, c.n)
			if c.writing {
				s.Review().CommentOnFile("a.txt", pull(7), dict.Current().ReviewYou)
			}
			q := asked(comes(s, d, c.num))
			got := ""
			if q != nil {
				got = q.Prompt.String()
			}
			if got != c.want {
				t.Errorf("asked %q, want %q", got, c.want)
			}
		})
	}
}

func TestAnswerAboutTheCommentsNotSent(t *testing.T) {
	s, d := waits(t, 7, 1)
	q := asked(comes(s, d, 8))
	if q == nil {
		t.Fatal("not asked")
	}
	q.OnNo()
	if s.OpenWaiting(d); s.Review().Num() != 7 || d.Diff().Pr().Number != 7 {
		t.Errorf("after no: the review of #%d, #%d compared with", s.Review().Num(), d.Diff().Pr().Number)
	}
	if outs := q.OnYes(); len(outs) != 1 || outs[0] != (pullreq.Trust{}) {
		t.Fatalf("after yes: %#v", outs)
	}
	s.OpenWaiting(d)
	if n, _ := s.Review().Discards(0); s.Review().Num() != 8 || d.Diff().Pr().Number != 8 || n != 0 {
		t.Errorf("after yes: the review of #%d with %d comments, #%d compared with", s.Review().Num(), n, d.Diff().Pr().Number)
	}
}

// Closing diff mode while the trust of the folder is asked about leaves the pull request.
func TestPullRequestThatWaitedIsLeftBehind(t *testing.T) {
	s, d := waits(t, 7, 0)
	comes(s, d, 8)
	s.DiffDid(d, d.Diff().Close())
	if outs := s.OpenWaiting(d); outs != nil || d.Diff().On() {
		t.Errorf("opened: %#v", outs)
	}
}

func fakeGlab(t *testing.T, answer func(method, endpoint string) (string, error)) *[]glabfake.Call {
	t.Helper()
	var calls []glabfake.Call
	t.Cleanup(prhost.StubGlab(glabfake.Runner(t, answer, &calls)))
	return &calls
}

// sent is what comes of sending o from the folder root.
func sent(t *testing.T, root string, o review.Send) pullreq.Sent {
	t.Helper()
	s, d := pullreq.New(root, worktree.Repo{Top: root, Branch: ""}), desk.New(desk.Place{Root: root, Top: root, Single: false}, nil)
	outs := s.ReviewDid(&d, []review.Outcome{o})
	if len(outs) != 1 {
		t.Fatalf("outcomes %#v", outs)
	}
	m, ok := outs[0].(pullreq.Run).Do().(pullreq.Sent)
	if !ok {
		t.Fatal("something else than a sending was run")
	}
	return m
}

// A review GitLab took without the request for changes is a sent review here,
// with words that say so; one it took as asked has the usual
// words, and a failure stays a failure.
func TestGitLabRequestNotTaken(t *testing.T) {
	root := glabfake.Repo(t, "https://gitlab.com/g/r.git")
	info := prdata.Info{
		ID:          "42",
		Number:      7,
		HeadRefOid:  glabfake.Head,
		URL:         "https://gitlab.com/g/r/-/merge_requests/7",
		Host:        prdata.GitLab,
		Title:       "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
	}
	pr := &info
	threads := []*prdata.Thread{{
		Path:     "a.go",
		Lines:    prline.Line(prline.Head, 2),
		Comments: []prdata.Comment{{Body: "one", Author: "", Created: time.Time{}}},
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}}
	for _, c := range []struct{ what, reviewers, failOn string }{
		{what: "lowered to reviewed", reviewers: `[{"user":{"id":5},"state":"reviewed"}]`, failOn: ""},
		{what: "not a reviewer", reviewers: `[{"user":{"id":4},"state":"requested_changes"}]`, failOn: ""},
		{what: "no reviewers", reviewers: `[]`, failOn: ""},
		{what: "the reviewers cannot be read", reviewers: "", failOn: "GET projects/42/merge_requests/7/reviewers"},
		{what: "the user cannot be read", reviewers: "", failOn: "GET user"},
	} {
		fakeGlab(t, glabfake.NewWith(c.reviewers, c.failOn).Answer)
		m := sent(t, root, review.Send{PR: pr, Verdict: review.RequestChanges, Body: "body", Threads: threads})
		if m.Err != nil || !dicttest.Is(m.Done, dict.Dict.GitLabNotRequested) || len(m.Threads) != 1 {
			t.Errorf("%s: the end of sending is %+v", c.what, m)
		}
	}
	// taken: the usual words
	fakeGlab(t, glabfake.New().Answer)
	if m := sent(t, root, review.Send{PR: pr, Verdict: review.RequestChanges, Body: "body", Threads: threads}); m.Err != nil || !dicttest.Is(m.Done, dict.Dict.ReviewSubmitted) {
		t.Errorf("a request GitLab took: the end of sending is %+v", m)
	}
	// a comment and an approval do not ask who requested changes
	for _, event := range []review.Verdict{review.CommentOnly, review.Approve} {
		calls := fakeGlab(t, glabfake.NewWith(`[]`, "").Answer)
		if m := sent(t, root, review.Send{PR: pr, Verdict: event, Body: "body", Threads: nil}); m.Err != nil || !dicttest.Is(m.Done, dict.Dict.ReviewSubmitted) {
			t.Errorf("%s: the end of sending is %+v", event, m)
		}
		for _, call := range *calls {
			if strings.Contains(call.Args, "reviewers") || strings.HasSuffix(call.Args, " user") {
				t.Errorf("%s: ran %s", event, call.Args)
			}
		}
	}
	// a failure stays a failure
	fakeGlab(t, glabfake.NewWith(`[]`, "POST projects/42/merge_requests/7/draft_notes/bulk_publish").Answer)
	if m := sent(t, root, review.Send{PR: pr, Verdict: review.RequestChanges, Body: "body", Threads: threads}); m.Err == nil {
		t.Errorf("a failed send: the end of sending is %+v", m)
	}
}

// A switch to a branch that fails puts back the changes it stashed.
func TestFailedCheckoutPutsTheChangesBack(t *testing.T) {
	bin := t.TempDir() // a gh that fails
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	s, d := waits(t, 7, 0)
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = d.Top()
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	git("init", "-q", "-b", "feature")
	git("config", "user.name", "t") // the stash is a commit
	git("config", "user.email", "t@t")
	git("commit", "-q", "--allow-empty", "-m", "base")
	if err := os.WriteFile(filepath.Join(d.Top(), "new.txt"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	outs := s.Checkout(d, pull(8), true, gitdiff.RightWork)
	i := slices.IndexFunc(outs, func(o pullreq.Outcome) bool { _, ok := o.(pullreq.Run); return ok })
	if i < 0 {
		t.Fatalf("outcomes = %#v", outs)
	}
	ended, ok := outs[i].(pullreq.Run).Do().(pullreq.CheckedOut)
	if !ok || ended.Err == nil {
		t.Fatalf("the checkout ended with %+v", ended)
	}
	if got := git("stash", "list"); got != "" {
		t.Errorf("the changes are still stashed: %s", got)
	}
	if got := git("status", "--porcelain"); !strings.Contains(got, "new.txt") {
		t.Errorf("the changes are gone: %q", got)
	}
	if s.Take(d, ended); d.Diff().Pr().Number != 7 {
		t.Errorf("#%d opened after a checkout that failed", d.Diff().Pr().Number)
	}
}

// A suggestion starts from the lines of the file that a thread of the head is on. The lines of
// the base are not in the file, also when it has lines with the same numbers.
func TestSuggestionStartsFromTheHead(t *testing.T) {
	s, d := waits(t, 7, 0)
	path := filepath.Join(d.Top(), "a.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// suggested is what Ctrl+S puts in the comment on the lines at, which is not sent yet.
	suggested := func(at prline.Range) string {
		t.Helper()
		s.Review().OpenCard(&prdata.Thread{
			ID: "", Path: "a.txt", Lines: at, File: false, Resolved: false, Outdated: false, Pending: true,
			Comments: []prdata.Comment{{Author: "", Body: "", Created: time.Time{}}},
		}, "a.txt")
		s.ReviewDid(d, []review.Outcome{review.EditAsked{}})
		s.Review().Key(keys.Key{Code: 's', Mod: keys.ModCtrl, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false})
		return s.Review().Composer().Input().Value()
	}
	if got := suggested(prline.Line(prline.Head, 2)); got != "" {
		t.Errorf("the file is not open: %q", got)
	}
	if _, ok := d.Open(path); !ok {
		t.Fatal("not opened")
	}
	if got, want := suggested(prline.Lines(prline.Head, 2, 3)), "```suggestion\ntwo\nthree\n```\n"; got != want {
		t.Errorf("lines 2-3 of the head: %q, want %q", got, want)
	}
	if got := suggested(prline.Lines(prline.Base, 2, 3)); got != "" {
		t.Errorf("lines 2-3 of the base gave %q", got)
	}
}

// r in the list of changes reads the list again, and with a pull request compared with,
// the pull request in its place: each once.
func TestReload(t *testing.T) {
	behind := prdata.Sync{Known: true, Ahead: 0, Behind: 1, NotFetched: false}
	for _, c := range []struct {
		name        string
		base, right string
		pr          *prdata.Info
		sync        prdata.Sync
		want        string
	}{
		{name: "against HEAD", base: gitdiff.BaseHead, right: gitdiff.RightWork, pr: nil, sync: behind, want: "list"},
		{name: "a base with no pull request", base: gitdiff.BasePR, right: gitdiff.RightWork, pr: nil, sync: behind, want: "list"},
		{name: "a pull request", base: gitdiff.BasePR, right: gitdiff.RightWork, pr: pull(7), sync: prdata.Sync{Known: true, Ahead: 0, Behind: 0, NotFetched: false}, want: "pull request"},
		{name: "a pull request against HEAD", base: gitdiff.BasePR, right: gitdiff.RightHead, pr: pull(7), sync: prdata.Sync{Known: true, Ahead: 0, Behind: 0, NotFetched: false}, want: "pull request"},
		{name: "a pull request with commits of its own", base: gitdiff.BasePR, right: gitdiff.RightWork, pr: pull(7), sync: behind, want: "pull"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, d := waits(t, 7, 0)
			d.Diff().Show(c.base, c.right, c.pr)
			*review.PartsForTest(s.Review()).Sync = c.sync
			if got := reads(s.Reload(d)); !slices.Equal(got, []string{c.want}) {
				t.Errorf("read %q, want %q", got, c.want)
			}
			if got := reads(s.DiffDid(d, d.Diff().Reload())); !slices.Equal(got, []string{"list"}) {
				t.Errorf("after a save: read %q, want the list", got)
			}
		})
	}
}

// reads names what the work among outs reads or runs.
func reads(outs []pullreq.Outcome) []string {
	var got []string
	for _, o := range outs {
		if r, ok := o.(pullreq.Run); ok {
			switch r.Do().(type) {
			case pullreq.Changes:
				got = append(got, "list")
			case pullreq.Found:
				got = append(got, "pull request")
			case pullreq.Pulled:
				got = append(got, "pull")
			case pullreq.OfBranch, pullreq.List, pullreq.CheckedOut, pullreq.Reviewed, pullreq.Viewed, pullreq.Sent:
				got = append(got, "something else")
			}
		}
	}
	return got
}
