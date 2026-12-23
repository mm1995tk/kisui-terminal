package core

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prline"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/review"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/prhost"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/prhost/glabfake"
)

// With a pull request of Forgejo shown, what Forgejo does not have is said
// when the comment is started, and the words do not name GitHub or GitLab.
// On GitHub the same keys work as before.
func TestForgejoLimitsInTheEditor(t *testing.T) {
	for _, host := range []string{"", prdata.Forgejo} {
		a, _ := prApp(t)
		a.Gd.Pr.Host = host
		forgejo := host == prdata.Forgejo
		// a line
		a.CurText().Buf.Cur = buffer.Pos{Row: 9, Col: 0}
		a.ReviewKey("c")
		if a.Review.Composer == nil {
			t.Fatalf("host %q: no comment on a line (%s)", host, tt(a.Status.Msg))
		}
		a.Review.Composer = nil
		// a range of lines
		pos := buffer.Pos{Row: 8, Col: 0}
		a.CurText().Buf.Anchor = &pos
		a.CurText().Buf.Cur = buffer.Pos{Row: 9, Col: 1}
		a.ReviewKey("c")
		if refused := a.Review.Composer == nil && a.Status.Msg.Key == "fj.norange"; refused != forgejo {
			t.Errorf("host %q: a comment on a range: composer=%v msg=%s", host, a.Review.Composer != nil, tt(a.Status.Msg))
		}
		a.Review.Composer, a.CurText().Buf.Anchor = nil, nil
		// a whole file
		a.ReviewKey("C")
		if refused := a.Review.Composer == nil && a.Status.Msg.Key == "fj.nofile"; refused != forgejo {
			t.Errorf("host %q: a comment on a file: composer=%v msg=%s", host, a.Review.Composer != nil, tt(a.Status.Msg))
		}
		a.Review.Composer = nil
		// the mark is said to be kept here
		a.HandleEvent(viewedMsg{
			Num:    7,
			Path:   "a.txt",
			Viewed: true,
			Err:    nil,
		})
		if want := map[bool]string{true: "rv.viewedon.local.fj", false: "rv.viewedon"}[forgejo]; a.Status.Msg.Key != want {
			t.Errorf("host %q: viewed says %s, want %s", host, a.Status.Msg.Key, want)
		}
	}
}

// With a merge request shown, the words that name GitHub are not used.
func TestGitLabWords(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.Gd.On, a.Gd.Base = true, BasePR
	for host, want := range map[string]string{prdata.GitLab: "rv.viewedon.local", "": "rv.viewedon"} {
		info := prdata.Info{
			ID:          "42",
			Number:      7,
			Host:        host,
			Title:       "",
			URL:         "",
			HeadRefOid:  "",
			HeadRefName: "",
			BaseRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
		}
		a.Gd.Pr = &info
		a.HandleEvent(viewedMsg{
			Num:    7,
			Path:   "a.txt",
			Viewed: true,
			Err:    nil,
		})
		if got := a.Status.Msg.Key; got != want {
			t.Errorf("viewed on host %q says %s, want %s", host, got, want)
		}
		a.HandleEvent(viewedMsg{
			Num:    7,
			Path:   "a.txt",
			Viewed: false,
			Err:    nil,
		})
		if got := a.Status.Msg.Key; got != "rv.viewedoff" {
			t.Errorf("not viewed on host %q says %s", host, got)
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

// The list, the lookup and the checkout of a pull request on GitHub run these
// gh commands, argument for argument.
func TestGitHubPRCommands(t *testing.T) {
	oid := strings.Repeat("a", 40)
	one := `{"id":"PR_1","number":7,"title":"t","url":"https://example/pr/7","headRefOid":"` + oid + `","headRefName":"feature","baseRefName":"main","state":"OPEN","isDraft":true,"author":{"login":"u"}}`
	root, calls := fakeGH(t, one)

	pr, err := prhost.View(root, 7)
	if err != nil {
		t.Fatal(err)
	}
	want := prdata.Info{
		ID:          "PR_1",
		Number:      7,
		Title:       "t",
		URL:         "https://example/pr/7",
		HeadRefOid:  oid,
		HeadRefName: "feature",
		BaseRefName: "main",
		State:       "OPEN",
		IsDraft:     true,
		Author: struct {
			Login string "json:\"login\""
		}{Login: "u"},
		Host: "",
	}
	if *pr != want {
		t.Errorf("pr = %+v", *pr)
	}
	if got, want := calls(), "pr\nview\n7\n--json\nid,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author\n--\n"; got != want {
		t.Errorf("view 7 ran gh with %q", got)
	}
	if _, err := prhost.View(root, 0); err != nil {
		t.Fatal(err)
	}
	if got, want := calls(), "pr\nview\n--json\nid,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author\n--\n"; got != want {
		t.Errorf("view of the branch ran gh with %q", got)
	}

	if err := prhost.Checkout(root, pr); err != nil {
		t.Fatal(err)
	}
	if got, want := calls(), "pr\ncheckout\n7\n--\n"; got != want {
		t.Errorf("checkout ran gh with %q", got)
	}

	root, calls = fakeGH(t, `[{"number":7,"title":"t","headRefName":"feature","isDraft":true,"author":{"login":"u"}},{"number":8}]`)
	prs, err := prhost.OfBranch(root, "feature")
	if err != nil || len(prs) != 2 || prs[0].Number != 7 || prs[0].Title != "t" || prs[0].HeadRefName != "feature" || !prs[0].IsDraft || prs[0].Author.Login != "u" || prs[1].Number != 8 {
		t.Errorf("prs = %+v, %v", prs, err)
	}
	if got, want := calls(), "pr\nlist\n--head\nfeature\n--json\nnumber,title,headRefName,isDraft,author\n--\n"; got != want {
		t.Errorf("the pull requests of a branch ran gh with %q", got)
	}
	m, ok := listPRs(root, RightHead)[0].(Run).Run().(prListMsg)
	if !ok || m.Err != nil || len(m.PRs) != 2 || m.PRs[1].Number != 8 || m.Right != RightHead {
		t.Errorf("list = %+v", m)
	}
	if got, want := calls(), "pr\nlist\n--limit\n100\n--json\nnumber,title,headRefName,isDraft,author\n--\n"; got != want {
		t.Errorf("the list ran gh with %q", got)
	}
}

// What gh says when it fails is the error, after the name of the command; a
// pull request git would misread is refused.
func TestGitHubPRErrors(t *testing.T) {
	root, _ := fakeGH(t, "")
	os.WriteFile(filepath.Join(filepath.Dir(os.Getenv("GH_OUT")), "gh"), []byte("#!/bin/sh\necho 'no pull requests found' >&2\necho more >&2\nexit 1\n"), 0o755)
	info := prdata.Info{
		Number:      7,
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	_, viewErr := prhost.View(root, 7)
	_, branchErr := prhost.OfBranch(root, "feature")
	list := listPRs(root, RightWork)[0].(Run).Run().(prListMsg)
	for what, err := range map[string]error{"view": viewErr, "branch": branchErr, "list": list.Err, "checkout": prhost.Checkout(root, pr)} {
		if err == nil || err.Error() != "gh: no pull requests found" {
			t.Errorf("%s: err = %v", what, err)
		}
	}

	root, _ = fakeGH(t, `{"id":"PR_1","number":7,"baseRefName":"--upload-pack=x","headRefOid":"`+strings.Repeat("a", 40)+`"}`)
	if _, err := prhost.View(root, 7); err == nil || !strings.Contains(tt(msg.Of(err)), "gd.badpr") {
		t.Errorf("err = %v", err)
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
		m := sendReview(root, pr, review.Send{Verdict: review.RequestChanges, Body: "body", Threads: threads})
		if m.Err != nil || m.Done.Key != "gl.notrequested" || len(m.Threads) != 1 {
			t.Errorf("%s: the end of sending is %+v", c.what, m)
		}
	}
	// taken: the usual words
	fakeGlab(t, glabfake.New().Answer)
	if m := sendReview(root, pr, review.Send{Verdict: review.RequestChanges, Body: "body", Threads: threads}); m.Err != nil || m.Done.Key != "rv.submitted" {
		t.Errorf("a request GitLab took: the end of sending is %+v", m)
	}
	// a comment and an approval do not ask who requested changes
	for _, event := range []review.Verdict{review.CommentOnly, review.Approve} {
		calls := fakeGlab(t, glabfake.NewWith(`[]`, "").Answer)
		if m := sendReview(root, pr, review.Send{Verdict: event, Body: "body", Threads: nil}); m.Err != nil || m.Done.Key != "rv.submitted" {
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
	if m := sendReview(root, pr, review.Send{Verdict: review.RequestChanges, Body: "body", Threads: threads}); m.Err == nil {
		t.Errorf("a failed send: the end of sending is %+v", m)
	}
}

// What is written in the editor goes to the pull request that is shown, once:
// the review with the comments that wait, a reply and a resolved thread to the
// thread of the card. The review is read again after each.
func TestReviewGoesToTheHostOnce(t *testing.T) {
	a, _ := prApp(t)
	a.Root = glabfake.Repo(t, "https://gitlab.com/g/r.git")
	pr := *a.Gd.Pr
	pr.ID, pr.Host, pr.HeadRefOid = "42", prdata.GitLab, glabfake.Head
	a.Gd.Pr = &pr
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
		a.Review.Composer.Ta.SetValue(text)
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
	done := func(what string, effs []Effect, says string) {
		t.Helper()
		if len(effs) != 1 {
			t.Fatalf("%s: effects = %#v", what, effs)
		}
		loads := a.Review.Seq
		effs = a.HandleEvent(runOf(t, effs))
		if a.Status.Msg.Key != says || a.Status.Err || len(effs) != 1 || a.Review.Seq != loads+1 {
			t.Errorf("%s: says %s, %d effects, load %d after %d", what, tt(a.Status.Msg), len(effs), a.Review.Seq, loads)
		}
	}
	card := func(p *prdata.Thread) {
		c := PrCard{
			Thread:    p,
			Path:      p.Path,
			ByPointer: false,
			At:        nil,
		}
		a.Review.Card = &c
	}
	a.Review.Pending = []*prdata.Thread{{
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
	if a.Status.Msg.Key != "rv.submitting" || len(posts()) != 0 {
		t.Errorf("sent on the main loop: %s", tt(a.Status.Msg))
	}
	done("review", effs, "rv.submitted")
	drafts, published := 0, 0 // the body is a draft too
	for _, p := range posts() {
		if strings.Contains(p, "bulk_publish") {
			published++
		} else if strings.Contains(p, "merge_requests/7/draft_notes") {
			drafts++
		}
	}
	if drafts != 2 || published != 1 || len(a.Review.Pending) != 0 {
		t.Errorf("the review: %d drafts, published %d times, %d comments wait", drafts, published, len(a.Review.Pending))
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
	a.areaKey(AreaCard, "r")
	done("reply", submit("yes"), "rv.replied")
	if got := posts(); len(got) != 1 || !strings.Contains(got[0], "projects/42/merge_requests/7/discussions/ab9/notes") || !strings.Contains(got[0], "yes") {
		t.Errorf("the reply ran %q", got)
	}
	card(&thread)
	effs, _ = a.areaKey(AreaCard, "x")
	done("resolve", effs, "rv.resolved")
	if got := posts(); len(got) != 1 || !strings.Contains(got[0], "projects/42/merge_requests/7/discussions/ab9") || !strings.Contains(got[0], "resolved") {
		t.Errorf("resolving ran %q", got)
	}
}

// Space g p asks the host for the pull requests of the branch; of several, the
// one picked from the list is looked up.
func TestBranchPRIsPickedFromTheHost(t *testing.T) {
	a, _ := gitDiffApp(t)
	root, calls := fakeGH(t, `[{"number":7,"title":"one","headRefName":"feature"},{"number":8,"title":"two","headRefName":"feature"}]`)
	a.Root, a.Branch = root, "feature"
	effs := a.SpaceMode("g", "p")
	if tt(a.Status.Msg) != "gd.findingpr()" || calls() != "" {
		t.Errorf("asked on the main loop: %s", tt(a.Status.Msg))
	}
	if effs := a.HandleEvent(runOf(t, effs)); effs != nil || !a.Pal.Open || !a.Status.Msg.IsZero() {
		t.Fatalf("the list: open=%v msg=%s effects=%#v", a.Pal.Open, tt(a.Status.Msg), effs)
	}
	if got := calls(); !strings.HasPrefix(got, "pr\nlist\n--head\nfeature\n") {
		t.Errorf("the pull requests of the branch ran gh with %q", got)
	}
	a.Pal.filter(a.Commands) // as drawing the list does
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
	if got := calls(); !strings.HasPrefix(got, "pr\nview\n8\n") || tt(a.Status.Msg) != "gd.findingpr()" {
		t.Errorf("the one picked ran gh with %q (%s)", got, tt(a.Status.Msg))
	}
}
