package palette

// Outcome is something that happened in the palette and that the rest of the
// editor acts on. The palette itself opens no file, runs no command and asks no
// language server: its methods change its own state, and give back what is left
// to do, in order. Nil means nothing is. By the time an answer is given back the
// palette is closed, so what follows may open it again.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Picked is the row the person picked from a list (State.Pick): its index in
// the rows the list was made of.
type Picked struct {
	Index int
	Key   string // the key that picked it: "enter", or one of State.PickAlsoWith
}

// Answered is what the person entered for a question (State.Ask).
type Answered struct{ Text string }

// Open is a file to show, relative to the root the palette was shown for. Line
// and Col, counted from 1, are where to go in it; 0 when none was typed.
type Open struct {
	File      string
	Line, Col int
}

// Run is the command the person chose, an index in the commands they were
// listed from.
type Run struct{ Index int }

// Line is a line to run as a ":" command.
type Line struct{ Text string }

// Typed says that the query of a list which something else filters
// (State.PickLive) changed: hand its rows to State.Relist.
type Typed struct{}

func (Picked) isOutcome()   {}
func (Answered) isOutcome() {}
func (Open) isOutcome()     {}
func (Run) isOutcome()      {}
func (Line) isOutcome()     {}
func (Typed) isOutcome()    {}
