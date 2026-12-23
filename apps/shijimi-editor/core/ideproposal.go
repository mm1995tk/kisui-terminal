package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/proposal"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/ide"
)

// ideProposal is a change Claude Code asked to make (openDiff); its call waits
// for the answer on From.
type ideProposal = proposal.Proposal[chan<- ide.Reply]

// ProposalView is what the TUI draws of a Proposal: the one the user is asked
// about, and how far its diff is scrolled.
type ProposalView struct {
	*ideProposal
	Scroll int
}

// PropView is the first waiting proposal as the TUI shows it; nil when none.
// A new first proposal starts at the top.
func (il *IDELink) PropView() *ProposalView {
	first := il.props.First()
	if first == nil {
		il.shown = nil
		return nil
	}
	if il.shown == nil || il.shown.ideProposal != first {
		proposalView := ProposalView{ideProposal: first, Scroll: 0}
		il.shown = &proposalView
	}
	return il.shown
}

// resolveProposal answers the agent and drops the proposal. The editor never
// writes the file: that is left to Claude Code after FILE_SAVED.
func (a *Core) resolveProposal(p *ideProposal, accept bool) {
	if accept {
		a.Status.Info("idep.accepted", a.Rel(p.NewPath))
		a.treeTicks = treeRefreshTicks - 2 // the client writes the file after this reply
		p.From <- ide.Saved(p.NewText)
	} else {
		a.Status.Info("idep.rejected", a.Rel(p.NewPath))
		p.From <- ide.Rejected(p.Name)
	}
	a.IDE.props.Drop(p)
}

// closeProposal drops a proposal the agent closed itself (close_tab,
// closeAllDiffTabs), typically after the decision was made on the Claude Code
// side. The pending request is still answered, but the editor rejected
// nothing, so the status bar must not say so.
func (a *Core) closeProposal(p *ideProposal) {
	a.Status.Info("idep.decided", a.Rel(p.NewPath))
	p.From <- ide.Rejected(p.Name)
	a.IDE.props.Drop(p)
}

// cancelProposal drops the proposal whose client disconnected.
func (il *IDELink) cancelProposal(reply chan<- ide.Reply) { il.props.DropFrom(reply) }

// handleProposalKey drives the first pending proposal with the table of
// AreaProposal: Enter accepts, Esc rejects.
func (a *Core) handleProposalKey(msg keys.Key) []Effect {
	effs, _ := a.areaKey(AreaProposal, msg.String())
	return effs
}

// ProposalH is the height the proposal box is given.
func (a *Core) ProposalH() int { return max(4, a.ScreenH()-4) }

// fit keeps the scroll of the proposal inside its lines. It is the part of
// drawing the proposal that changes state, so it runs before drawing (App.fit).
func (p *ProposalView) fit(a *Core) {
	p.Scroll = Clamp(p.Scroll, 0, max(0, len(p.Lines)-max(1, a.ProposalH()-3)))
}
