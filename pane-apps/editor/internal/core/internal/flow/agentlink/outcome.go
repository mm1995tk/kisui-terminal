package agentlink

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
)

// Outcome is something that follows from what an agent asked for, or from what the person
// did with it, and that the rest of the editor acts on. Nil means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Run is work to do off the main loop: what Do gives goes to State.Take.
type Run struct{ Do func() Reply }

// After is a Reply to give to State.Take once Wait has passed.
type After struct {
	Wait time.Duration
	Then Reply
}

// InDesk is what follows from a file that was opened.
type InDesk struct{ Outs []desk.Outcome }

// Placed says that the cursor was put in another place: what hangs from the one it left
// goes away.
type Placed struct{}

// Focus gives the keys to the editor.
type Focus struct{}

// Pick is the marks for the person to pick one from, which goes to State.OpenMark.
type Pick struct{ Marks []agent.PlacedMark }

// Paste is text for the agent in the terminal: show the terminal and paste it there.
type Paste struct{ Text string }

// Accepted says that the person accepted a change, whose file the agent writes once it has
// the answer.
type Accepted struct{}

// Save is a file to save. Then is given how it went, and gives back what follows.
type Save struct {
	Tab  *desk.Tab
	Then func(err error) []Outcome
}

// Tell is the answer to a Call.
type Tell struct {
	To    chan<- ide.Reply
	Reply ide.Reply
}

// Notice is a line for the person, in place of the one shown. Bad marks it as an error.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

func (Run) isOutcome()      {}
func (After) isOutcome()    {}
func (InDesk) isOutcome()   {}
func (Placed) isOutcome()   {}
func (Focus) isOutcome()    {}
func (Pick) isOutcome()     {}
func (Paste) isOutcome()    {}
func (Accepted) isOutcome() {}
func (Save) isOutcome()     {}
func (Tell) isOutcome()     {}
func (Notice) isOutcome()   {}

func said(m msg.Msg) Outcome { return Notice{Msg: m, Bad: false} }

func failed(m msg.Msg) Outcome { return Notice{Msg: m, Bad: true} }

// Reply is what came of a Run or an After, for Take.
//
//sumtype:decl
type Reply interface{ isReply() }

// Written is the end of a write of the marks file.
type Written struct{ agent.MarksWrite }

// Faded ends the light of the pointing seq when it is still the one shown.
type Faded struct{ seq int }

func (Written) isReply() {}
func (Faded) isReply()   {}

// Take takes what came of a Run or an After.
func (s *State) Take(r Reply) []Outcome {
	switch r := r.(type) {
	case Written:
		return s.did(s.marks().Saved(r.MarksWrite))
	case Faded:
		s.agent.Point().Faded(r.seq)
	}
	return nil
}
