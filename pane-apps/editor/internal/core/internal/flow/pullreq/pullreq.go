package pullreq

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// State is the repository that is open, and the review of the pull request compared with.
type State struct {
	root    string
	repo    worktree.Repo
	review  review.State
	waiting waiting
}

// waiting is a pull request to open once it is known whether the folder is trusted. seq is
// the lookup of pull requests it came from (gitdiff.State.PrSeq): a later one, or closing
// diff mode, leaves it behind.
type waiting struct {
	open func() []Outcome
	seq  int
}

// New is no pull request yet, in the folder root of repo.
func New(root string, repo worktree.Repo) State {
	return State{root: root, repo: repo, review: review.NewState(), waiting: waiting{open: nil, seq: 0}}
}

// Review is the review of the pull request.
func (s *State) Review() *review.State { return &s.review }

// Branch is the branch that is checked out, "" outside a repository.
func (s *State) Branch() string { return s.repo.Branch }

// restricted reports whether only the git that reads runs in the folder, which is not
// trusted.
func (s *State) restricted() bool { return trust.GitRestricted(s.root) }

// ---- what diff mode asks for ----

// DiffDid does what outs, the outcomes of the diff mode of d, ask of the host, of git and
// of the review, and gives back the rest.
func (s *State) DiffDid(d *desk.State, outs []gitdiff.Outcome) []Outcome {
	var left []Outcome
	for _, o := range outs {
		switch o := o.(type) {
		case gitdiff.Opened:
			s.review.Show(d.Diff().Pr())
			left = append(left, InDiff{Out: o})
		case gitdiff.Closed:
			s.review.CloseCard()
			left = append(left, InDiff{Out: o})
		case gitdiff.Follow, gitdiff.Chosen, gitdiff.ToTree, gitdiff.Leave, gitdiff.Notice:
			left = append(left, InDiff{Out: o})
		case gitdiff.Again:
			left = append(left, s.Reload(d)...)
		case gitdiff.PickPR:
			left = append(left, Pick{Rows: o.Rows, OnPick: func(i int) []Outcome { return s.DiffDid(d, d.Diff().Picked(o.Rows[i])) }})
		case gitdiff.Read:
			root := s.root
			left = append(left, run(func() Reply { return Changes(gitdiff.Load(o.Gen, root, o.Base, o.Right, o.PR)) })...)
		case gitdiff.ReadReview:
			left = append(left, s.ReadReview(d)...)
		case gitdiff.FindBranchPR:
			root, branch := s.root, s.repo.Branch
			left = append(left, run(func() Reply {
				prs, err := prhost.OfBranch(root, branch)
				return OfBranch{Seq: o.Seq, PRs: prs, Right: o.Right, Quiet: o.Quiet, Err: err}
			})...)
		case gitdiff.FindPR:
			root := s.root
			left = append(left, run(func() Reply { return Found(o.Found(prhost.View(root, o.Num))) })...)
		case gitdiff.ListPRs:
			root := s.root
			left = append(left, run(func() Reply {
				prs, err := prhost.List(root)
				return List{PRs: prs, Right: o.Right, Err: err}
			})...)
		case gitdiff.Found:
			left = append(append(left, said(msg.S(""))...), s.found(d, o)...)
		case gitdiff.Switch:
			left = append(left, s.switchTo(d, o)...)
		case gitdiff.Checkout:
			left = append(left, s.checkOut(o)...)
		case gitdiff.Pull:
			root := s.root
			left = append(left, run(func() Reply {
				_, err := extcmd.Run(root, nil, "git", "pull", "--ff-only")
				return Pulled{Seq: o.Seq, Err: err}
			})...)
		}
	}
	return left
}

// ---- opening a pull request ----

// found opens the pull request that was looked up, once the person agrees to lose the
// comments written for another one and it is known whether the folder is trusted.
func (s *State) found(d *desk.State, o gitdiff.Found) []Outcome {
	num := o.PR.Number
	return s.unlessUnsent(num, func() []Outcome {
		s.waiting = waiting{
			open: func() []Outcome { return s.DiffDid(d, d.Diff().OpenFound(o, s.repo.Branch)) },
			seq:  d.Diff().PrSeq(),
		}
		return []Outcome{Trust{}}
	}, func() []Outcome { return said(msg.T1(dict.Dict.DiffCancelOpen, num)) })
}

// OpenWaiting opens the pull request that waited for it to be known whether the folder is
// trusted. In a folder that is not, it opens without being fetched.
func (s *State) OpenWaiting(d *desk.State) []Outcome {
	w := s.waiting
	s.waiting = waiting{open: nil, seq: 0}
	if w.open == nil || w.seq != d.Diff().PrSeq() {
		return nil
	}
	return w.open()
}

// unlessUnsent goes on to open pull request num, once the person agrees to lose what they
// wrote for another one and did not send; stay follows when they do not. While something
// is being written the question waits: the comment editor has the keys until it closes.
func (s *State) unlessUnsent(num int, open, stay func() []Outcome) []Outcome {
	n, writing := s.review.Discards(num)
	prompt := msg.T3(dict.Dict.DiffDiscardComments, s.review.Num(), n, num)
	switch {
	case writing:
		prompt = msg.T2(dict.Dict.DiffDiscardWriting, s.review.Num(), num)
	case n == 0:
		return open()
	}
	return []Outcome{Ask{Prompt: prompt, Yes: msg.T(dict.Dict.ConfirmOpen), No: msg.T(dict.Dict.ConfirmKeep), OnYes: open, OnNo: stay}}
}

// switchTo checks out the branch of a pull request, first asking to stash the changes that
// are not committed, and then opens it.
func (s *State) switchTo(d *desk.State, o gitdiff.Switch) []Outcome {
	pr := o.PR
	if s.restricted() {
		return failed(msg.Err1(dict.Dict.DiffUntrustedSwitch, pr.Number))
	}
	if n := d.Unsaved(nil); n > 0 {
		return failed(msg.Err2(dict.Dict.DiffSaveSwitch, n, pr.Number))
	}
	out, err := extcmd.Run(s.root, nil, "git", "status", "--porcelain")
	if err != nil {
		return failed(err)
	}
	if strings.TrimSpace(string(out)) == "" {
		return s.Checkout(d, pr, false, o.Right)
	}
	return []Outcome{Ask{
		Prompt: msg.T(dict.Dict.DiffAskStash),
		Yes:    msg.T(dict.Dict.ConfirmStash),
		No:     msg.T(dict.Dict.ConfirmStay),
		OnYes:  func() []Outcome { return s.Checkout(d, pr, true, o.Right) },
		OnNo:   func() []Outcome { return said(msg.T1(dict.Dict.DiffCancelSwitch, pr.Number)) },
	}}
}

// Checkout checks out the branch of pr, stashing the changes first when stash is set, to
// open it with right as the right side.
func (s *State) Checkout(d *desk.State, pr *prdata.Info, stash bool, right string) []Outcome {
	if s.restricted() {
		// neither the stash nor the checkout would run
		return failed(msg.Err1(dict.Dict.DiffUntrustedSwitch, pr.Number))
	}
	return s.DiffDid(d, d.Diff().Checkout(pr, stash, right))
}

// checkOut runs the checkout o: the changes stashed first when it asks for that, and put
// back when the checkout fails.
func (s *State) checkOut(o gitdiff.Checkout) []Outcome {
	s.review.Leave()
	root, pr := s.root, o.PR
	ended := func(err error) Reply {
		return CheckedOut{Seq: o.Seq, PR: pr, Right: o.Right, Err: err}
	}
	return run(func() Reply {
		head := func() string {
			out, _ := extcmd.Run(root, nil, "git", "rev-parse", "HEAD")
			return string(out)
		}
		before := head()
		if o.Stash {
			in := dict.Current().DiffStashMsg(pr.Number)
			if _, err := extcmd.Run(root, nil, "git", "stash", "push", "-u", "-m", in); err != nil {
				return ended(err)
			}
		}
		err := prhost.Checkout(root, pr)
		if err != nil && o.Stash {
			// put the changes back where they were, if still there
			popped := false
			if head() == before {
				_, perr := extcmd.Run(root, nil, "git", "stash", "pop")
				popped = perr == nil
			}
			if !popped {
				err = msg.Err2(dict.Dict.DiffStashed, err, pr.Number)
			}
		}
		return ended(err)
	})
}

// checkedOut takes the end of a checkout. The folder is what the checkout has made of it,
// also when diff mode did not wait for it.
func (s *State) checkedOut(d *desk.State, m gitdiff.CheckedOut) []Outcome {
	s.repo.ReadBranch(s.root)
	open := func() []Outcome { return s.DiffDid(d, d.Diff().TakeCheckout(m, s.repo.Branch)) }
	outs := []Outcome{Rewritten{}}
	if m.Seq == d.Diff().PrSeq() && m.Err == nil && s.review.WroteSinceLeaving() {
		// what was not sent by then was asked about before the switch
		return append(outs, s.unlessUnsent(m.PR.Number, open, func() []Outcome {
			return s.DiffDid(d, d.Diff().StayAfterCheckout(m, s.repo.Branch))
		})...)
	}
	return append(outs, open()...)
}

// Reload is the person asking for the list of changes again: with a pull request compared
// with, the pull request is read again too. What reads the list because the files changed
// (a save, the watch over the files) leaves the pull request as it is.
func (s *State) Reload(d *desk.State) []Outcome {
	if d.Diff().PrShown() {
		return s.refresh(d)
	}
	return s.DiffDid(d, d.Diff().Reload())
}

// refresh reads the pull request shown again, and pulls first when only the pull request
// has moved on. In a folder that is not trusted it does not pull (git pull runs as the
// repository's config says).
func (s *State) refresh(d *desk.State) []Outcome {
	now := s.review.Sync()
	return s.DiffDid(d, d.Diff().RefreshPR(now.Known && now.Behind > 0 && now.Ahead == 0 && !s.restricted()))
}

func (s *State) pulled(d *desk.State, m gitdiff.Pulled) []Outcome {
	var outs []Outcome
	if m.Err == nil {
		s.repo.ReadBranch(s.root)
		outs = append(outs, Rewritten{})
	}
	return append(outs, s.DiffDid(d, d.Diff().TakePull(m))...)
}
