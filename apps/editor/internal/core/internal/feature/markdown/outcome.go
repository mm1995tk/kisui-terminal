package markdown

import (
	"time"
)

// Outcome is something that follows from what happened in a preview and that
// the rest of the editor acts on. The state here starts no timer, runs nothing
// off the main loop, copies nothing and writes no status line: its methods
// change it and give back what is left to do, in order. Nil means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Wait is a diagram new in a document: when After has passed, give Diagram to
// State.Due, which has it drawn unless it left the document meanwhile.
type Wait struct {
	After   time.Duration
	Diagram Diagram
}

// Draw is a diagram to draw: call Run off the main loop and give what it
// returns to State.Drawn.
type Draw struct {
	diagram Diagram
	command string
}

// Load is an image to read: call Run off the main loop and give what it
// returns to State.Loaded.
type Load struct {
	path  string
	stamp fileStamp
}

// Closed is an image, by the number of its picture.View, that is not shown any
// more.
type Closed struct{ ID uint32 }

// Copied is the text the person picked in a preview, to put on the clipboard.
type Copied struct{ Text string }

func (Wait) isOutcome()   {}
func (Draw) isOutcome()   {}
func (Load) isOutcome()   {}
func (Closed) isOutcome() {}
func (Copied) isOutcome() {}

// State is what the previews share: the diagrams and images they show, and the
// text picked in one of them. What each preview has of its own is a Preview.
type State struct {
	mermaid map[string]*Job // by the key of the diagram (DiagramKey)
	images  map[string]*Job // by file path
	// Gen counts finished jobs, so the preview is drawn again when one finishes.
	gen int
	sel Sel
}

// NewState is the previews with nothing in them.
func NewState() State {
	return State{
		mermaid: nil,
		images:  nil,
		gen:     0,
		sel:     Sel{on: false, dragging: false, a: TextPos{Row: 0, Col: 0}, b: TextPos{Row: 0, Col: 0}, of: nil, w: 0, ver: 0, gen: 0, details: 0},
	}
}

// Kit is what the editor brings to the making of a preview.
type Kit struct {
	Command string // draws a mermaid diagram (mermaid-command of the config)
}
