package core

import (
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/ide"
)

// ProposalView is what the TUI draws of a Proposal: the one the user is asked
// about, and how far its diff is scrolled.
type ProposalView struct {
	*ide.Proposal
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
	if il.shown == nil || il.shown.Proposal != first {
		proposalView := ProposalView{Proposal: first, Scroll: 0}
		il.shown = &proposalView
	}
	return il.shown
}

// resolveProposal answers the agent and drops the proposal. The editor never
// writes the file: that is left to Claude Code after FILE_SAVED.
func (a *Core) resolveProposal(p *ide.Proposal, accept bool) {
	if accept {
		a.Status.Info("idep.accepted", a.Rel(p.NewPath))
		a.treeTicks = treeRefreshTicks - 2 // the client writes the file after this reply
	} else {
		a.Status.Info("idep.rejected", a.Rel(p.NewPath))
	}
	a.IDE.props.Resolve(p, accept)
}

// closeProposal drops a proposal the agent closed itself (close_tab,
// closeAllDiffTabs), typically after the decision was made on the Claude Code
// side. The pending request is still answered, but the editor rejected
// nothing, so the status bar must not say so.
func (a *Core) closeProposal(p *ide.Proposal) {
	a.Status.Info("idep.decided", a.Rel(p.NewPath))
	a.IDE.props.Close(p)
}

// cancelProposal drops the proposal whose client disconnected.
func (il *IDELink) cancelProposal(reply chan<- ide.Reply) { il.props.Cancel(reply) }

// handleProposalKey drives the first pending proposal with the table of
// AreaProposal: Enter accepts, Esc rejects.
func (a *Core) handleProposalKey(msg input.Key) []Effect {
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
