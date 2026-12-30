package agentlink

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// proposal.go is the changes Claude Code asks to make (openDiff): whose call waits for
// each, and the answer it gets once the change is decided on.

// Propose puts the change of the file at path from oldText to newText to the
// person. to gets the answer, once, when they decide.
func (s *State) Propose(name, path, oldText, newText string, to chan<- ide.Reply) {
	s.asked[s.proposals.Add(name, path, oldText, newText)] = to
}

// Accept and Reject are the person's decision on the first proposal.
func (s *State) Accept() []Outcome { return s.decided(s.proposals.Accept()) }

func (s *State) Reject() []Outcome { return s.decided(s.proposals.Reject()) }

// Withdraw drops the proposal whose client, which waited at to, went away.
func (s *State) Withdraw(to chan<- ide.Reply) {
	for id, waits := range s.asked {
		if waits == to {
			delete(s.asked, id)
			s.proposals.Withdraw(id)
		}
	}
}

// decided answers the calls that wait for the proposals of outs, and tells the person.
func (s *State) decided(outs []proposal.Outcome) []Outcome {
	var left []Outcome
	for _, o := range outs {
		switch o := o.(type) {
		case proposal.Accepted:
			left = append(left, said(msg.T1(dict.Dict.ProposalAccepted, s.rel(o.Path))), Accepted{})
			s.answer(o.ID, ide.Saved(o.Text))
		case proposal.Rejected:
			left = append(left, said(msg.T1(dict.Dict.ProposalRejected, s.rel(o.Path))))
			s.answer(o.ID, ide.Rejected(o.Name))
		case proposal.Closed:
			// the call is still answered, but the user rejected nothing, so the
			// status bar must not say so
			left = append(left, said(msg.T1(dict.Dict.ProposalDecided, s.rel(o.Path))))
			s.answer(o.ID, ide.Rejected(o.Name))
		}
	}
	return left
}

// answer answers the call that waits for the proposal id. The channel is buffered, so this
// never blocks.
func (s *State) answer(id proposal.ID, r ide.Reply) {
	s.asked[id] <- r
	delete(s.asked, id)
}

// ProposalRows is how many rows of its diff a proposal shows at most, on a screen of h
// rows.
func ProposalRows(h int) int { return proposal.BodyRows(proposal.Height(h)) }

// Fit keeps the scrolls of the first proposal and of the preview of the context inside
// their text, on a screen of h rows.
func (s *State) Fit(h int) {
	s.agent.FitContext(ContextRows(h))
	s.proposals.Fit(proposal.Height(h))
}
