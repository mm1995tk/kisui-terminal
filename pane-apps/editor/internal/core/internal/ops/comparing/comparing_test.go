package comparing_test

import (
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/comparing"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// compared is diff mode and the review in a folder. No git and no host is asked: the tests hand
// it what those answer.
type compared struct {
	opstest.Folder
	comparing.Diffs
	follow  comparing.Followup
	reviews comparing.Reviews
	review  *review.State
	asked   *ask.State[func() []event.Effect]
	pal     *ops.Palette
	trust   *trust.State
	tours   *agent.State
}

func open(t *testing.T, files map[string]string) compared {
	t.Helper()
	f, asked, pal := opstest.Open(t, files), new(ask.State[func() []event.Effect]), ops.NewPalette()
	link := agentlink.New(f.Root, true, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	pulls := pullreq.New(f.Root, worktree.Repo{Top: f.Root, Branch: "feature"})
	trusted := new(trust.State)
	follow := comparing.NewFollowup(
		f.Files, f.Desk, f.Tree, &pulls, trusted, asked, pal, f.Status, f.Root,
		comparing.NewDiffFollowup(f.Files, f.Stage, f.Desk, &link, f.Status),
		comparing.NewReviewFollowup(
			f.Files, f.Disk, f.Desk, f.Stage, f.Lang.Popups(), pulls.Review(), stage.NewEdits(f.Files, link.Agent(), f.Root),
			pal, f.Status,
		),
	)
	return compared{
		Folder: f, Diffs: comparing.NewDiffs(f.Stage, f.Desk, follow), follow: follow,
		reviews: comparing.NewReviews(f.Desk, f.Regions, &pulls, follow), review: pulls.Review(),
		asked: asked, pal: pal, trust: trusted, tours: link.Agent(),
	}
}

// changed is the file name with its second line changed, as the list of changes has it.
func changed(name string) *diff.File {
	line := func(kind diff.Kind, text string, before, after int) diff.Line {
		return diff.Line{Kind: kind, Text: text, OldNo: before, NewNo: after}
	}
	return &diff.File{OldPath: name, NewPath: name, Status: "modified", Added: 1, Deleted: 1, Hunks: []diff.Hunk{{
		Header: "",
		Lines:  []diff.Line{line(diff.Context, "1", 1, 1), line(diff.Del, "old", 2, 0), line(diff.Add, "2", 0, 2)},
	}}}
}

// thread is a thread on line of the head's a.txt, which says body.
func thread(line int, body string) *prdata.Thread {
	return &prdata.Thread{
		ID: "T", Path: "a.txt", Lines: prline.Line(prline.Head, line), File: false, Resolved: false, Outdated: false,
		Pending: false, Comments: []prdata.Comment{{Author: "", Body: body, Created: time.Time{}}},
	}
}

// reviewed does what an outcome of the review asks.
func (x compared) reviewed(o review.Outcome) []event.Effect {
	return x.follow.PullDid([]pullreq.Outcome{pullreq.InReview{Out: o}})
}

// ---- diff mode ----

func TestDiffModeShowsItsList(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "1\n2\n"})
	opstest.Only[event.Run](t, x.FocusList())
	if !x.Desk.Diff().On() || !x.Regions.Layout().SideShown {
		t.Errorf("on %v, layout %+v", x.Desk.Diff().On(), x.Regions.Layout())
	}
	if x.FocusList(); x.Regions.Focus() != regions.FocusChanges {
		t.Errorf("the keys are in %v", x.Regions.Focus())
	}
	x.Toggle()
	if x.Desk.Diff().On() || x.Regions.Focus() != regions.FocusExplorer {
		t.Errorf("closed: on %v, the keys are in %v", x.Desk.Diff().On(), x.Regions.Focus())
	}
}

func TestSingleFileModeHasNoDiffMode(t *testing.T) {
	x := open(t, nil)
	x.Stage.Single = true
	single := comparing.NewDiffs(x.Stage, x.Desk, x.follow)
	if effs := append(single.Open(gitdiff.BaseHead), single.CycleSides()...); effs != nil || x.Desk.Diff().On() {
		t.Errorf("%#v, on %v", effs, x.Desk.Diff().On())
	}
}

func TestLeavingTheList(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "1\n"})
	leaves := func(o gitdiff.Outcome, want regions.Focus) {
		t.Helper()
		x.Regions.SetFocus(regions.FocusChanges)
		if x.follow.DiffDid([]gitdiff.Outcome{o}); x.Regions.Focus() != want {
			t.Errorf("%T: the keys are in %v, want %v", o, x.Regions.Focus(), want)
		}
	}
	leaves(gitdiff.Leave{}, regions.FocusExplorer)
	x.Folder.Show(t, "a.txt")
	leaves(gitdiff.Leave{}, regions.FocusEditor)
	leaves(gitdiff.ToTree{}, regions.FocusExplorer)
}

func TestOpeningAChange(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "1\n2\n", "b.txt": "b\n"})
	x.Folder.Show(t, "b.txt")
	x.Diffs.Show(gitdiff.BaseHead, nil)
	x.OpenChange(changed("a.txt"))
	x.Shows(t, "a.txt", 0)
	if x.Regions.Focus() != regions.FocusEditor {
		t.Errorf("the keys are in %v", x.Regions.Focus())
	}
	gone := changed("gone.txt")
	gone.Status = "deleted"
	x.OpenChange(gone)
	x.Says(t, dict.Current().DiffDeleted("gone.txt"), false)
}

func TestDiffAskedByTheControlSocket(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "1\n"})
	if a, _ := x.follow.Asked(x.Root); a.Wire().OK || !x.Desk.Diff().On() {
		t.Errorf("a folder: answered %+v, on %v", a.Wire(), x.Desk.Diff().On())
	}
	if a, _ := x.follow.Asked(x.At("a.txt")); !a.Wire().OK {
		t.Errorf("answered %+v", a.Wire())
	}
	x.Shows(t, "a.txt", 0)
}

// ---- the pull request ----

func TestQuestionOfAPullRequest(t *testing.T) {
	x := open(t, nil)
	says := func(what string) func() []pullreq.Outcome {
		return func() []pullreq.Outcome { return []pullreq.Outcome{pullreq.Notice{Msg: msg.S(what), Bad: false}} }
	}
	for key, want := range map[string]string{"y": "yes", "n": "no"} {
		x.follow.PullDid([]pullreq.Outcome{pullreq.Ask{
			Prompt: msg.S("?"), Yes: msg.S(""), No: msg.S(""), OnYes: says("yes"), OnNo: says("no"),
		}})
		ops.AnswerKey(x.asked, key)
		x.Says(t, want, false)
	}
	x.follow.PullDid([]pullreq.Outcome{pullreq.Pick{Rows: make([]gitdiff.PRRow, 2), OnPick: func(i int) []pullreq.Outcome {
		return []pullreq.Outcome{pullreq.Notice{Msg: msg.S([]string{"first", "second"}[i]), Bad: false}}
	}}})
	if !x.pal.Open() || !x.Status.Msg().IsZero() {
		t.Errorf("listed %v, the status line says %q", x.pal.Open(), x.Status.Msg())
	}
	x.pal.Picked(1)
	x.Says(t, "second", false)
}

// A pull request is fetched only in a folder that is trusted.
func TestPullRequestWaitsForTheTrust(t *testing.T) {
	x := open(t, nil)
	extcmd.Restrict(x.Root, extcmd.Guard)
	x.follow.PullDid([]pullreq.Outcome{pullreq.Trust{}})
	if x.trust.Ask() == nil {
		t.Error("not trusted: not asked")
	}
	x = open(t, nil)
	extcmd.Restrict(x.Root, extcmd.Off)
	x.follow.PullDid([]pullreq.Outcome{pullreq.Trust{}})
	if x.trust.Ask() != nil {
		t.Error("trusted: asked")
	}
}

// ---- the review ----

// Going to a thread is gone back on, unless it has no line in the file that is shown.
func TestGoingToAThread(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "1\n2\n3\n", "b.txt": "b\n"})
	x.Folder.Show(t, "b.txt")
	x.reviewed(review.Goto{Path: "a.txt", Line: 3})
	x.Shows(t, "a.txt", 2)
	x.reviewed(review.Goto{Path: "a.txt", Line: 0})
	x.Shows(t, "a.txt", 2)
	x.Files.Jump(x.Desk.Cur(), -1, func(*desk.Tab) (none desk.Hang) { return none })
	x.Shows(t, "b.txt", 0)
}

// The comment editor closes what pops up over the text.
func TestComposingClosesThePopups(t *testing.T) {
	x := open(t, nil)
	hover := x.Lang.Popups().Hover()
	hover.Show("about", nil)
	if x.reviewed(review.Composing{}); hover.Open() {
		t.Error("the hover stays open")
	}
}

// suggested is x with the card of a thread open that suggests "new" for line.
func (x compared) suggested(line int) review.Outcome {
	r := x.review
	r.OpenCard(thread(line, "```suggestion\nnew\n```"), "a.txt")
	return r.ApplySuggestion(false)[0]
}

func TestSuggestionIsSaved(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "1\n2\n3\n"})
	x.Regions.SetFocus(regions.FocusChanges)
	x.reviewed(x.suggested(2))
	x.Holds(t, "a.txt", "1\nnew\n3\n")
	x.Shows(t, "a.txt", 1)
	x.Says(t, dict.Current().ReviewSuggestionApplied("a.txt"), false)
	if x.review.Card() != nil || x.Regions.Focus() != regions.FocusEditor {
		t.Errorf("the card is open %v, the keys are in %v", x.review.Card() != nil, x.Regions.Focus())
	}
}

// A suggestion is not put in a file that has changes of the person, in one that is too short,
// nor during a tour, and the card stays.
func TestSuggestionIsRefused(t *testing.T) {
	for name, c := range map[string]struct {
		line   int
		before func(compared)
		want   string
	}{
		"not saved": {line: 1, before: func(x compared) { x.Folder.Show(t, "a.txt").Buf.Insert("x") }, want: dict.Current().ReviewSuggestionUnsaved()},
		"no line":   {line: 9, before: func(compared) {}, want: dict.Current().ReviewNoLineFile()},
		"a tour": {line: 1, before: func(x compared) {
			x.tours.Begin(agent.NewTour([]agent.Pointer{agent.PointerTo(x.At("a.txt"), 0, 0)}))
		}, want: dict.Current().ReadOnlyInTour()},
	} {
		t.Run(name, func(t *testing.T) {
			x := open(t, map[string]string{"a.txt": "1\n2\n"})
			c.before(x)
			x.reviewed(x.suggested(c.line))
			x.Says(t, c.want, true)
			x.Holds(t, "a.txt", "1\n2\n")
			if x.review.Card() == nil {
				t.Error("the card is closed")
			}
		})
	}
}

// A comment is about the lines of a text: there is none to choose in the list of changes.
func TestCommentNeedsALine(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "1\n"})
	x.reviews.CommentLines(nil)
	x.Says(t, dict.Current().ReviewSelectLine(), true)
	x.Folder.Show(t, "a.txt")
	x.Status.Clear()
	x.Regions.SetFocus(regions.FocusChanges)
	x.reviews.CommentLines(nil)
	x.Says(t, dict.Current().ReviewSelectLine(), true)
}
