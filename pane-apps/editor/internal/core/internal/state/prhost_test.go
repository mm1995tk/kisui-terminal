package state_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost/glabfake"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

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

// What is written in the editor goes to the pull request that is shown, once:
// the review with the comments that wait, a reply and a resolved thread to the
// thread of the card. The review is read again after each.
func TestReviewGoesToTheHostOnce(t *testing.T) {
	a, _ := prApp(t)
	*inside(a).Root = glabfake.Repo(t, "https://gitlab.com/g/r.git")
	*pullreq.PartsForTest(inside(a).Pulls).Root = a.Facts().Root
	pr := *inside(a).Desk.Diff().Pr()
	pr.ID, pr.Host, pr.HeadRefOid = "42", prdata.GitLab, glabfake.Head
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Pr = &pr
	inside(a).Review.Show(&pr)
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
	submit := func(text string) []event.Effect {
		inside(a).Review.Composer().Input().SetValue(text)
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
	done := func(what string, effs []event.Effect, says any) {
		t.Helper()
		if len(effs) != 1 {
			t.Fatalf("%s: effects = %#v", what, effs)
		}
		loads := *review.PartsForTest(inside(a).Review).Seq
		effs = a.HandleEvent(runOf(t, effs))
		if !dicttest.Is(inside(a).Status.Msg(), says) || inside(a).Status.Bad() || len(effs) != 1 || *review.PartsForTest(inside(a).Review).Seq != loads+1 {
			t.Errorf("%s: says %s, %d effects, load %d after %d", what, inside(a).Status.Msg().String(), len(effs), *review.PartsForTest(inside(a).Review).Seq, loads)
		}
	}
	card := func(p *prdata.Thread) {
		inside(a).Review.OpenCard(p, p.Path)
	}
	*review.PartsForTest(inside(a).Review).Pending = []*prdata.Thread{{
		Path:     "a.go",
		Lines:    prline.Line(prline.Head, 2),
		Comments: []prdata.Comment{{Body: "one", Author: "", Created: time.Time{}}},
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  true,
	}}
	state.SpaceMode(a.State, "v", "R")
	effs := submit("all in all")
	if !dicttest.Is(inside(a).Status.Msg(), dict.Dict.ReviewSubmitting) || len(posts()) != 0 {
		t.Errorf("sent on the main loop: %s", inside(a).Status.Msg().String())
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
	if drafts != 2 || published != 1 || len(*review.PartsForTest(inside(a).Review).Pending) != 0 {
		t.Errorf("the review: %d drafts, published %d times, %d comments wait", drafts, published, len(*review.PartsForTest(inside(a).Review).Pending))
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
	a.HandleKey(textKey("r"))
	done("reply", submit("yes"), dict.Dict.ReviewReplied)
	if got := posts(); len(got) != 1 || !strings.Contains(got[0], "projects/42/merge_requests/7/discussions/ab9/notes") || !strings.Contains(got[0], "yes") {
		t.Errorf("the reply ran %q", got)
	}
	card(&thread)
	effs = a.HandleKey(textKey("x"))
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
	*inside(a).Root, *pullreq.PartsForTest(inside(a).Pulls).Root, pullreq.PartsForTest(inside(a).Pulls).Repo.Branch = root, root, "feature"
	effs := state.SpaceMode(a.State, "g", "p")
	if inside(a).Status.Msg().String() != dict.Current().DiffFindingPR() || calls() != "" {
		t.Errorf("asked on the main loop: %s", inside(a).Status.Msg().String())
	}
	if effs := a.HandleEvent(runOf(t, effs)); effs != nil || !inside(a).Pal.Open() || !inside(a).Status.Msg().IsZero() {
		t.Fatalf("the list: open=%v msg=%s effects=%#v", inside(a).Pal.Open(), inside(a).Status.Msg().String(), effs)
	}
	if got := calls(); !strings.HasPrefix(got, "pr\nlist\n--head\nfeature\n") {
		t.Errorf("the pull requests of the branch ran gh with %q", got)
	}
	inside(a).Pal.FitIn(inside(a).Regions.Sizes(), *inside(a).Commands) // as drawing the list does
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
	if got := calls(); !strings.HasPrefix(got, "pr\nview\n8\n") || inside(a).Status.Msg().String() != dict.Current().DiffFindingPR() {
		t.Errorf("the one picked ran gh with %q (%s)", got, inside(a).Status.Msg().String())
	}
}

// With no pull request of the branch, every open one is listed, and the side
// asked for goes with the list to the one picked.
func TestOpenPRsAreListedFromTheHost(t *testing.T) {
	a, _ := gitDiffApp(t)
	root, calls := fakeGH(t, `[{"number":7,"title":"one"},{"number":8,"title":"two"}]`)
	*inside(a).Root = root
	*pullreq.PartsForTest(inside(a).Pulls).Root = a.Facts().Root
	none := event.PullReply{Reply: pullreq.OfBranch{Seq: inside(a).Desk.Diff().PrSeq(), PRs: nil, Right: gitdiff.RightHead, Quiet: false, Err: nil}}
	list, ok := pullReply(t, a.HandleEvent(none)).(pullreq.List)
	if !ok || list.Err != nil || len(list.PRs) != 2 || list.Right != gitdiff.RightHead {
		t.Fatalf("list = %+v", list)
	}
	if got := calls(); !strings.HasPrefix(got, "pr\nlist\n--limit\n100\n") {
		t.Errorf("the list ran gh with %q", got)
	}
	if a.HandleEvent(event.PullReply{Reply: list}); !inside(a).Pal.Open() || len(inside(a).Pal.Rows()) != 2 {
		t.Errorf("open=%v items=%d", inside(a).Pal.Open(), len(inside(a).Pal.Rows()))
	}
	t.Setenv("GH_EXIT", "1")
	if a.HandleEvent(runOf(t, a.HandleEvent(none))); !inside(a).Status.Bad() {
		t.Errorf("a list that failed says %s", inside(a).Status.Msg().String())
	}
}
