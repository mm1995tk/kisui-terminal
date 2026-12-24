package core

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/proposal"

// Proposal is a change Claude Code asks to make, which waits for the user's
// decision.
type Proposal = proposal.Proposal

// ProposalWidth is the width of the proposal box on a screen w columns wide.
func ProposalWidth(w int) int { return proposal.Width(w) }
