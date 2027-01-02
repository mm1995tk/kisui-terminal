package gitdiff

import (
	"fmt"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Finding the pull request to compare with, and bringing the folder to it.
// Every step counts State.PrSeq up, and its answer is dropped when another step
// was taken, or the mode closed or went elsewhere, meanwhile. A checkout and a
// pull have changed the folder by then, so their end is still told (late).

// findBranchPR opens the current branch's pull request with right as the right
// side: the only one at once, a list of them when there are several, or, when
// there is none, the list of every open pull request (quiet: only a word that
// there is none).
func (g *State) findBranchPR(right string, quiet bool) []Outcome {
	g.prSeq++
	return append(said(msg.T(dict.Dict.DiffFindingPR)), FindBranchPR{Seq: g.prSeq, Right: right, Quiet: quiet})
}

// BranchPRs is what a FindBranchPR found.
type BranchPRs struct {
	Seq   int
	PRs   []prdata.Summary
	Right string
	Quiet bool
	Err   error
}

// TakeBranchPRs takes the open pull requests of the branch.
func (g *State) TakeBranchPRs(m BranchPRs) []Outcome {
	switch {
	case m.Seq != g.prSeq:
		return nil
	case m.Err != nil:
		return refused(msg.Of(m.Err))
	case len(m.PRs) == 1:
		return g.find(m.PRs[0].Number, false, m.Right)
	case len(m.PRs) > 1:
		return pickPR(m.PRs, m.Right)
	case m.Quiet:
		return said(msg.T(dict.Dict.DiffNoBranchPRHead))
	}
	return append(said(msg.T(dict.Dict.DiffNoBranchPR)), ListPRs{Right: m.Right})
}

// AskPR lists the repository's pull requests to pick the one to compare with.
func (g *State) AskPR() []Outcome {
	return append(said(msg.T(dict.Dict.DiffFetchingPRs)), ListPRs{Right: RightWork})
}

// PRList is what a ListPRs found.
type PRList struct {
	PRs   []prdata.Summary
	Right string
	Err   error
}

// TakePRs takes the open pull requests of the repository.
func (g *State) TakePRs(m PRList) []Outcome {
	switch {
	case m.Err != nil:
		return refused(msg.Of(m.Err))
	case len(m.PRs) == 0:
		return said(msg.T(dict.Dict.DiffNoOpenPRs))
	}
	return pickPR(m.PRs, m.Right)
}

// pickPR lets the person pick one of prs to open with right as the right side.
func pickPR(prs []prdata.Summary, right string) []Outcome {
	rows := make([]PRRow, len(prs))
	for i, p := range prs {
		draft := ""
		if p.IsDraft {
			draft = " [draft]"
		}
		rows[i] = PRRow{
			Label:  msg.S(fmt.Sprintf("#%d %s%s", p.Number, p.Title, draft)),
			Detail: msg.S("@" + p.Author.Login + "  " + p.HeadRefName),
			num:    p.Number,
			right:  right,
		}
	}
	return []Outcome{PickPR{Rows: rows}}
}

// Picked looks up the pull request that was picked from a list (PickPR).
func (g *State) Picked(r PRRow) []Outcome { return g.find(r.num, false, r.right) }

// Compare looks up pull request num to compare right (RightWork or RightHead)
// with its base.
func (g *State) Compare(num int, right string) []Outcome { return g.find(num, false, right) }

// find looks up pull request num to compare right (RightWork or RightHead) with
// its base. refresh says that it is the one shown, looked up again.
func (g *State) find(num int, refresh bool, right string) []Outcome {
	g.prSeq++
	return append(said(msg.T(dict.Dict.DiffFindingPR)), FindPR{Seq: g.prSeq, Num: num, Refresh: refresh, Right: right})
}

// PRFound is what a FindPR found. Num is the number asked for. Refresh is set
// when the pull request shown was looked up again, without switching branches.
// Right is the right side to open it with (RightWork, also when empty, or
// RightHead).
type PRFound struct {
	Seq     int
	Num     int
	Refresh bool
	Right   string
	Pr      *prdata.Info
	err     error
}

// Found is what the host answered to the lookup: the pull request, or err.
func (o FindPR) Found(pr *prdata.Info, err error) PRFound {
	return PRFound{Seq: o.Seq, Num: o.Num, Refresh: o.Refresh, Right: o.Right, Pr: pr, err: err}
}

// TakePR takes the pull request that was looked up. When the one shown could
// not be looked up again, its list of changes is still read again.
func (g *State) TakePR(m PRFound) []Outcome {
	if m.Seq != g.prSeq {
		return nil // the mode was closed or switched meanwhile
	}
	if m.err != nil {
		outs := refused(msg.Of(m.err))
		if m.Refresh && g.shows(m.Num) {
			return append(outs, g.Reload()...)
		}
		return outs
	}
	return []Outcome{Found{PR: m.Pr, Refresh: m.Refresh, Right: m.Right}}
}

// shows reports whether pull request num is the one compared with.
func (g *State) shows(num int) bool { return g.PrShown() && g.pr.Number == num }

// OpenFound opens the pull request that was looked up. branch is the one
// checked out: a pull request of another branch needs a switch first. The one
// already shown keeps its list on screen while it is read again.
func (g *State) OpenFound(o Found, branch string) []Outcome {
	switch {
	case !o.Refresh && o.PR.HeadRefName != branch:
		return []Outcome{Switch{PR: o.PR, Right: o.Right}}
	case o.Refresh && g.shows(o.PR.Number):
		g.pr = o.PR
		return append(g.Reload(), ReadReview{})
	}
	return g.openPR(o.PR, o.Right)
}

// openPR compares right (RightWork or RightHead) with the base of pr, whose
// branch is checked out, and has its review read.
func (g *State) openPR(pr *prdata.Info, right string) []Outcome {
	return append(g.Show(BasePR, NormRight(right), pr), ReadReview{})
}

// Checkout checks out the branch of pr, stashing the changes first when stash
// is set, to open it with right as the right side.
func (g *State) Checkout(pr *prdata.Info, stash bool, right string) []Outcome {
	g.prSeq++
	return append(said(msg.T1(dict.Dict.DiffCheckout, pr.Number)), Checkout{Seq: g.prSeq, PR: pr, Stash: stash, Right: right})
}

// CheckedOut is how a Checkout went.
type CheckedOut struct {
	Seq   int
	PR    *prdata.Info
	Right string
	Err   error
}

// TakeCheckout opens the pull request whose branch, branch, was checked out.
func (g *State) TakeCheckout(m CheckedOut, branch string) []Outcome {
	switch {
	case m.Seq != g.prSeq:
		return g.StayAfterCheckout(m, branch)
	case m.Err != nil:
		return refused(msg.Of(m.Err))
	}
	return append(g.openPR(m.PR, m.Right), said(msg.T2(dict.Dict.DiffSwitched, m.PR.Number, branch))...)
}

// StayAfterCheckout keeps what diff mode shows after the branch, branch, of
// another pull request was checked out.
func (g *State) StayAfterCheckout(m CheckedOut, branch string) []Outcome {
	return g.late(msg.T2(dict.Dict.DiffSwitched, m.PR.Number, branch), m.Err)
}

// late takes the end of a checkout or a pull that diff mode did not wait for:
// what it was going to show is not opened, but the person is told how it went
// (done, or err), and the list of changes is read again, as HEAD has moved.
func (g *State) late(done msg.Msg, err error) []Outcome {
	outs := said(done)
	if err != nil {
		outs = refused(msg.Of(err))
	}
	if g.on {
		outs = append(outs, g.Reload()...)
	}
	if g.PrShown() {
		outs = append(outs, ReadReview{}) // it compares HEAD with the pull request's
	}
	return outs
}

// RefreshPR looks up the pull request shown again, with its title, state and
// comments. pull says that only the pull request has moved on and the folder
// may be pulled: it is, first.
func (g *State) RefreshPR(pull bool) []Outcome {
	if !pull {
		return g.find(g.pr.Number, true, g.RightSide())
	}
	g.prSeq++
	return append(said(msg.T(dict.Dict.DiffPulling)), Pull{Seq: g.prSeq})
}

// Pulled is how a Pull went.
type Pulled struct {
	Seq int
	Err error
}

// TakePull looks up the pull request shown again once it was pulled. With none
// shown any more (its list could not be read meanwhile, see Apply) the list is
// read again: HEAD has moved.
func (g *State) TakePull(m Pulled) []Outcome {
	switch {
	case m.Seq != g.prSeq:
		return g.late(msg.T(dict.Dict.DiffPulled), m.Err)
	case m.Err != nil:
		return refused(msg.Of(m.Err))
	case !g.PrShown():
		return g.Reload()
	}
	return g.RefreshPR(false)
}
