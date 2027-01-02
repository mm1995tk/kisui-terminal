package pullreq

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
)

// Reply is what came of a Run, for Take. It carries the pull request or the sequence
// number it was asked for with, so that a late one changes nothing.
//
//sumtype:decl
type Reply interface{ isReply() }

type (
	// Changes is the changed files that git lists.
	Changes gitdiff.Loaded
	// OfBranch is the open pull requests of the branch checked out.
	OfBranch gitdiff.BranchPRs
	// List is the open pull requests of the repository.
	List gitdiff.PRList
	// Found is the pull request that was looked up.
	Found gitdiff.PRFound
	// CheckedOut is the end of a switch to the branch of a pull request.
	CheckedOut gitdiff.CheckedOut
	// Pulled is the end of a `git pull`.
	Pulled gitdiff.Pulled
	// Reviewed is the review of a pull request, and how HEAD stands against its head
	// commit.
	Reviewed review.Loaded
	// Viewed is the end of marking a file as viewed or not.
	Viewed review.ViewedSet
	// Sent is the end of sending something of the review.
	Sent review.Sent
)

func (Changes) isReply()    {}
func (OfBranch) isReply()   {}
func (List) isReply()       {}
func (Found) isReply()      {}
func (CheckedOut) isReply() {}
func (Pulled) isReply()     {}
func (Reviewed) isReply()   {}
func (Viewed) isReply()     {}
func (Sent) isReply()       {}

// Take takes what came of a Run.
func (s *State) Take(d *desk.State, r Reply) []Outcome {
	g := d.Diff()
	switch r := r.(type) {
	case Changes:
		return s.DiffDid(d, g.Apply(gitdiff.Loaded(r), d.Top()))
	case OfBranch:
		return s.DiffDid(d, g.TakeBranchPRs(gitdiff.BranchPRs(r)))
	case List:
		return s.DiffDid(d, g.TakePRs(gitdiff.PRList(r)))
	case Found:
		return s.DiffDid(d, g.TakePR(gitdiff.PRFound(r)))
	case CheckedOut:
		return s.checkedOut(d, gitdiff.CheckedOut(r))
	case Pulled:
		return s.pulled(d, gitdiff.Pulled(r))
	case Reviewed:
		return s.ReviewDid(d, s.review.Take(review.Loaded(r), g.ShownPR()))
	case Viewed:
		return s.ReviewDid(d, s.review.TakeViewed(review.ViewedSet(r), g.ShownPR()))
	case Sent:
		return s.ReviewDid(d, s.review.TakeSent(review.Sent(r), g.ShownPR()))
	}
	return nil
}
