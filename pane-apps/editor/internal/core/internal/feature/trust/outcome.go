package trust

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"

// Outcome is something that follows from an answer about the trust of the
// folder, and that the rest of the editor acts on. The state here has already
// changed, and so has how the folder's git runs (extcmd.Restrict); what is left
// to do is given back in order. Nil means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Restricted says that the folder went into restricted mode: its settings are
// to be read again, without the project's.
type Restricted struct{}

// Trusted says that the folder Dir (the one that is open, or its parent) is
// trusted: what was left out is to be read and started now. Err is why the
// answer could not be kept: the folder is trusted only while this editor runs.
type Trusted struct {
	Dir string
	Err error
}

// OpenPR says that the pull request that waited for the answer (State.AskForPR)
// is to be opened now. It is fetched only if the folder is trusted.
type OpenPR struct{}

// FetchPR says that a pull request that was opened without fetching it can be
// fetched now.
type FetchPR struct{}

// Notice is a line for the person, which is not an error.
type Notice struct{ Msg msg.Msg }

func (Restricted) isOutcome() {}
func (Trusted) isOutcome()    {}
func (OpenPR) isOutcome()     {}
func (FetchPR) isOutcome()    {}
func (Notice) isOutcome()     {}
