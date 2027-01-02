package agent

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"

// Outcome is something that follows from what an agent showed or the person
// did with it, and that the rest of the editor acts on. The state here opens no
// file, moves no cursor, runs nothing off the main loop and writes no status
// line: its methods change it and give back what is left to do, in order. Nil
// means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Save is a write of the marks file: run Write off the main loop and give what
// it returns to Marks.Saved.
type Save struct{ Write func() MarksWrite }

// Goto is the mark to move to.
type Goto struct{ Mark PlacedMark }

// Pick is the marks for the person to pick one from, to move to.
type Pick struct{ Marks []PlacedMark }

// Visit is a stop of the tour to show. Once it is shown, give it to
// State.Visited; when it cannot be shown the tour stays where it is.
type Visit struct {
	At      int // the stop, 0-based
	Pointer Pointer
}

// Notice is a line for the person. Bad marks it as an error.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

// Paste is text for the agent in the terminal: show the terminal and paste it
// there.
type Paste struct{ Text string }

func (Save) isOutcome()   {}
func (Goto) isOutcome()   {}
func (Pick) isOutcome()   {}
func (Visit) isOutcome()  {}
func (Notice) isOutcome() {}
func (Paste) isOutcome()  {}

// said is the Notice of m, which is not an error.
func said(m msg.Msg) []Outcome { return []Outcome{Notice{Msg: m, Bad: false}} }

// State is what agents show in the editor now, and what is about to be sent to
// one.
type State struct {
	point   Pointing // the lines pointed at
	tour    *Tour    // the tour being shown; nil = none
	marks   Marks    // the marks of the folder
	context *Context // the box of the context to paste; nil = none
}

// Point is the lines pointed at.
func (s *State) Point() *Pointing { return &s.point }

// Tour is the tour being shown, nil for none.
func (s *State) Tour() *Tour { return s.tour }

// Marks is the marks of the folder.
func (s *State) Marks() *Marks { return &s.marks }

// Context is the box of the context to paste, nil for none.
func (s *State) Context() *Context { return s.context }
