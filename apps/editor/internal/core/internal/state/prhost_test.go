package state

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost/glabfake"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// With a pull request of Forgejo shown, what Forgejo does not have is said
// when the comment is started, and the words do not name GitHub or GitLab.
// On GitHub the same keys work as before.
func TestForgejoLimitsInTheEditor(t *testing.T) {
	for _, host := range []string{"", prdata.Forgejo} {
		a, _ := prApp(t)
		a.desk.Diff().Pr().Host = host
		forgejo := host == prdata.Forgejo
		// a line
		a.CurText().Buf.Cur = buffer.Pos{Row: 9, Col: 0}
		a.ReviewKey("c")
		if a.review.Composer() == nil {
			t.Fatalf("host %q: no comment on a line (%s)", host, a.status.Msg().String())
		}
		pressKeys(a, "esc")
		// a range of lines
		pos := buffer.Pos{Row: 8, Col: 0}
		a.CurText().Buf.Anchor = &pos
		a.CurText().Buf.Cur = buffer.Pos{Row: 9, Col: 1}
		a.ReviewKey("c")
		if refused := a.review.Composer() == nil && dicttest.Is(a.status.Msg(), dict.Dict.ForgejoNoRange); refused != forgejo {
			t.Errorf("host %q: a comment on a range: composer=%v msg=%s", host, a.review.Composer() != nil, a.status.Msg().String())
		}
		pressKeys(a, "esc")
		a.CurText().Buf.Anchor = nil
		// a whole file
		a.ReviewKey("C")
		if refused := a.review.Composer() == nil && dicttest.Is(a.status.Msg(), dict.Dict.ForgejoNoFile); refused != forgejo {
			t.Errorf("host %q: a comment on a file: composer=%v msg=%s", host, a.review.Composer() != nil, a.status.Msg().String())
		}
		pressKeys(a, "esc")
		// the mark is said to be kept here
		a.HandleEvent(viewedMsg{
			Num:    7,
			Path:   "a.txt",
			Viewed: true,
			Err:    nil,
		})
		if want := map[bool]any{true: dict.Dict.ReviewViewedOnLocalForgejo, false: dict.Dict.ReviewViewedOn}[forgejo]; !dicttest.Is(a.status.Msg(), want) {
			t.Errorf("host %q: viewed says %s", host, a.status.Msg())
		}
	}
}

// fakeGH puts a gh in PATH that writes its arguments to a file (one per line,
// "--" after each run) and prints out. It returns the folder to run in and a
// function that reads what was written.
func fakeGH(t *testing.T, out string) (root string, calls func() string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in gh is a shell script")
	}
	bin, root := t.TempDir(), t.TempDir()
	log := filepath.Join(bin, "calls")
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\" >> \"$GH_CALLS\"; done\necho -- >> \"$GH_CALLS\"\ncat \"$GH_OUT\"\nexit \"$GH_EXIT\"\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "out"), []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GH_CALLS", log)
	t.Setenv("GH_OUT", filepath.Join(bin, "out"))
	t.Setenv("GH_EXIT", "0")
	return root, func() string {
		b, _ := os.ReadFile(log)
		os.Remove(log)
		return string(b)
	}
}

// fakeGlab replaces glab for the test with glabfake.Runner. It returns the
// runs so far.
func fakeGlab(t *testing.T, answer func(method, endpoint string) (string, error)) *[]glabfake.Call {
	t.Helper()
	var calls []glabfake.Call
	t.Cleanup(prhost.StubGlab(glabfake.Runner(t, answer, &calls)))
	return &calls
}

// A review GitLab took without the request for changes is a sent review to
// the editor, with words that say so; one it took as asked has the usual
// words, and a failure stays a failure.
func TestGitLabRequestNotTakenInTheEditor(t *testing.T) {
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
		m := sendReview(root, review.Send{PR: pr, Verdict: review.RequestChanges, Body: "body", Threads: threads})
		if m.Err != nil || !dicttest.Is(m.Done, dict.Dict.GitLabNotRequested) || len(m.Threads) != 1 {
			t.Errorf("%s: the end of sending is %+v", c.what, m)
		}
	}
	// taken: the usual words
	fakeGlab(t, glabfake.New().Answer)
	if m := sendReview(root, review.Send{PR: pr, Verdict: review.RequestChanges, Body: "body", Threads: threads}); m.Err != nil || !dicttest.Is(m.Done, dict.Dict.ReviewSubmitted) {
		t.Errorf("a request GitLab took: the end of sending is %+v", m)
	}
	// a comment and an approval do not ask who requested changes
	for _, event := range []review.Verdict{review.CommentOnly, review.Approve} {
		calls := fakeGlab(t, glabfake.NewWith(`[]`, "").Answer)
		if m := sendReview(root, review.Send{PR: pr, Verdict: event, Body: "body", Threads: nil}); m.Err != nil || !dicttest.Is(m.Done, dict.Dict.ReviewSubmitted) {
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
	if m := sendReview(root, review.Send{PR: pr, Verdict: review.RequestChanges, Body: "body", Threads: threads}); m.Err == nil {
		t.Errorf("a failed send: the end of sending is %+v", m)
	}
}

// What is written in the editor goes to the pull request that is shown, once:
// the review with the comments that wait, a reply and a resolved thread to the
// thread of the card. The review is read again after each.
func TestReviewGoesToTheHostOnce(t *testing.T) {
	a, _ := prApp(t)
	a.root = glabfake.Repo(t, "https://gitlab.com/g/r.git")
	pr := *a.desk.Diff().Pr()
	pr.ID, pr.Host, pr.HeadRefOid = "42", prdata.GitLab, glabfake.Head
	*gitdiff.PartsForTest(a.desk.Diff()).Pr = &pr
	a.review.Show(&pr)
	calls := fakeGlab(t, glabfake.New().Answer)
	// posts are the runs that change something on the host since the last look
	posts := func() []string {
		var out []string
		for _, c := range *calls {
			if !strings.Contains(c.Args, "--method GET") {
				out = append(out, c.String())
			}
		}
		*calls = nil
		return out
	}
	submit := func(text string) []Effect {
		a.review.Composer().Input().SetValue(text)
		return a.HandleKey(keys.Key{
			Code:        keys.KeyEnter,
			Mod:         keys.ModCtrl,
			Text:        "",
			ShiftedCode: 0,
			BaseCode:    0,
			Repeat:      false,
		})
	}
	// done takes the end of sending and checks what it said and asked for
	done := func(what string, effs []Effect, says any) {
		t.Helper()
		if len(effs) != 1 {
			t.Fatalf("%s: effects = %#v", what, effs)
		}
		loads := *review.PartsForTest(&a.review).Seq
		effs = a.HandleEvent(runOf(t, effs))
		if !dicttest.Is(a.status.Msg(), says) || a.status.Bad() || len(effs) != 1 || *review.PartsForTest(&a.review).Seq != loads+1 {
			t.Errorf("%s: says %s, %d effects, load %d after %d", what, a.status.Msg().String(), len(effs), *review.PartsForTest(&a.review).Seq, loads)
		}
	}
	card := func(p *prdata.Thread) {
		a.review.OpenCard(p, p.Path)
	}
	*review.PartsForTest(&a.review).Pending = []*prdata.Thread{{
		Path:     "a.go",
		Lines:    prline.Line(prline.Head, 2),
		Comments: []prdata.Comment{{Body: "one", Author: "", Created: time.Time{}}},
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  true,
	}}
	a.ReviewKey("R")
	effs := submit("all in all")
	if !dicttest.Is(a.status.Msg(), dict.Dict.ReviewSubmitting) || len(posts()) != 0 {
		t.Errorf("sent on the main loop: %s", a.status.Msg().String())
	}
	done("review", effs, dict.Dict.ReviewSubmitted)
	drafts, published := 0, 0 // the body is a draft too
	for _, p := range posts() {
		if strings.Contains(p, "bulk_publish") {
			published++
		} else if strings.Contains(p, "merge_requests/7/draft_notes") {
			drafts++
		}
	}
	if drafts != 2 || published != 1 || len(*review.PartsForTest(&a.review).Pending) != 0 {
		t.Errorf("the review: %d drafts, published %d times, %d comments wait", drafts, published, len(*review.PartsForTest(&a.review).Pending))
	}
	thread := prdata.Thread{
		Path:     "a.go",
		Lines:    prline.Line(prline.Head, 2),
		Comments: []prdata.Comment{{Body: "two", Author: "", Created: time.Time{}}},
		ID:       "ab9",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	card(&thread)
	a.areaKey(regions.AreaCard, "r")
	done("reply", submit("yes"), dict.Dict.ReviewReplied)
	if got := posts(); len(got) != 1 || !strings.Contains(got[0], "projects/42/merge_requests/7/discussions/ab9/notes") || !strings.Contains(got[0], "yes") {
		t.Errorf("the reply ran %q", got)
	}
	card(&thread)
	effs, _ = a.areaKey(regions.AreaCard, "x")
	done("resolve", effs, dict.Dict.ReviewResolved)
	if got := posts(); len(got) != 1 || !strings.Contains(got[0], "projects/42/merge_requests/7/discussions/ab9") || !strings.Contains(got[0], "resolved") {
		t.Errorf("resolving ran %q", got)
	}
}

// Space g p asks the host for the pull requests of the branch; of several, the
// one picked from the list is looked up.
func TestBranchPRIsPickedFromTheHost(t *testing.T) {
	a, _ := gitDiffApp(t)
	root, calls := fakeGH(t, `[{"number":7,"title":"one","headRefName":"feature"},{"number":8,"title":"two","headRefName":"feature"}]`)
	a.root, a.repo.Branch = root, "feature"
	effs := a.SpaceMode("g", "p")
	if a.status.Msg().String() != dict.Current().DiffFindingPR() || calls() != "" {
		t.Errorf("asked on the main loop: %s", a.status.Msg().String())
	}
	if effs := a.HandleEvent(runOf(t, effs)); effs != nil || !a.pal.Open() || !a.status.Msg().IsZero() {
		t.Fatalf("the list: open=%v msg=%s effects=%#v", a.pal.Open(), a.status.Msg().String(), effs)
	}
	if got := calls(); !strings.HasPrefix(got, "pr\nlist\n--head\nfeature\n") {
		t.Errorf("the pull requests of the branch ran gh with %q", got)
	}
	a.fitPalette() // as drawing the list does
	a.HandleKey(keys.Key{
		Code:        keys.KeyDown,
		Mod:         0,
		Text:        "",
		ShiftedCode: 0,
		BaseCode:    0,
		Repeat:      false,
	})
	effs = a.HandleKey(keys.Key{
		Code:        keys.KeyEnter,
		Mod:         0,
		Text:        "",
		ShiftedCode: 0,
		BaseCode:    0,
		Repeat:      false,
	})
	runOf(t, effs)
	if got := calls(); !strings.HasPrefix(got, "pr\nview\n8\n") || a.status.Msg().String() != dict.Current().DiffFindingPR() {
		t.Errorf("the one picked ran gh with %q (%s)", got, a.status.Msg().String())
	}
}

// With no pull request of the branch, every open one is listed, and the side
// asked for goes with the list to the one picked.
func TestOpenPRsAreListedFromTheHost(t *testing.T) {
	a, _ := gitDiffApp(t)
	root, calls := fakeGH(t, `[{"number":7,"title":"one"},{"number":8,"title":"two"}]`)
	a.root = root
	none := branchPRsMsg{Seq: a.desk.Diff().PrSeq(), PRs: nil, Right: gitdiff.RightHead, Quiet: false, Err: nil}
	list, ok := runOf(t, a.HandleEvent(none)).(prListMsg)
	if !ok || list.Err != nil || len(list.PRs) != 2 || list.Right != gitdiff.RightHead {
		t.Fatalf("list = %+v", list)
	}
	if got := calls(); !strings.HasPrefix(got, "pr\nlist\n--limit\n100\n") {
		t.Errorf("the list ran gh with %q", got)
	}
	if a.HandleEvent(list); !a.pal.Open() || len(a.pal.Rows()) != 2 {
		t.Errorf("open=%v items=%d", a.pal.Open(), len(a.pal.Rows()))
	}
	t.Setenv("GH_EXIT", "1")
	if a.HandleEvent(runOf(t, a.HandleEvent(none))); !a.status.Bad() {
		t.Errorf("a list that failed says %s", a.status.Msg().String())
	}
}
