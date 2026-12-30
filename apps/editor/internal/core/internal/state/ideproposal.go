package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The changes Claude Code asks to make (openDiff;
// internal/core/internal/feature/proposal) in the editor: whose call waits for each, and
// the answer it gets once the change is decided on.

// propose puts the change of the file at path from oldText to newText to the
// user. reply gets the answer once they decide.
func (a *State) propose(name, path, oldText, newText string, reply chan<- ide.Reply) {
	if a.out.ide.asked == nil {
		a.out.ide.asked = map[proposal.ID]chan<- ide.Reply{}
	}
	a.out.ide.asked[a.proposals.Add(name, path, oldText, newText)] = reply
}

// answer answers the call that waits for the proposal id.
func (il *ideLink) answer(id proposal.ID, r ide.Reply) {
	il.asked[id] <- r
	delete(il.asked, id)
}

// decided does what the outcomes of the proposals ask of the editor: each one
// is told to the user and answered to the agent.
func (a *State) decided(outcomes []proposal.Outcome) {
	for _, o := range outcomes {
		switch o := o.(type) {
		case proposal.Accepted:
			a.status.Info(msg.T1(dict.Dict.ProposalAccepted, a.Rel(o.Path)))
			a.explorer.RefreshIn(2) // the client writes the file after this reply
			a.out.ide.answer(o.ID, ide.Saved(o.Text))
		case proposal.Rejected:
			a.status.Info(msg.T1(dict.Dict.ProposalRejected, a.Rel(o.Path)))
			a.out.ide.answer(o.ID, ide.Rejected(o.Name))
		case proposal.Closed:
			// the call is still answered, but the user rejected nothing, so the
			// status bar must not say so
			a.status.Info(msg.T1(dict.Dict.ProposalDecided, a.Rel(o.Path)))
			a.out.ide.answer(o.ID, ide.Rejected(o.Name))
		}
	}
}

// cancelProposal drops the proposal whose client disconnected.
func (a *State) cancelProposal(reply chan<- ide.Reply) {
	for id, to := range a.out.ide.asked {
		if to == reply {
			delete(a.out.ide.asked, id)
			a.proposals.Withdraw(id)
		}
	}
}

// handleProposalKey drives the first pending proposal with the table of
// AreaProposal: y accepts, n and Esc reject.
func (a *State) handleProposalKey(msg keys.Key) []Effect {
	effs, _ := a.areaKey(regions.AreaProposal, msg.String())
	return effs
}

// proposalRows is how many rows of its diff the proposal shows at most.
func (a *State) proposalRows() int {
	return proposal.BodyRows(proposal.Height(a.regions.Sizes().PopupH()))
}

// fitProposals fits the agent's proposal while there is one.
func (a *State) fitProposals() { a.proposals.Fit(proposal.Height(a.regions.Sizes().PopupH())) }
