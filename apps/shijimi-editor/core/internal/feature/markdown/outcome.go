package markdown

import (
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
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
	Mermaid map[string]*Job // by the key of the diagram (DiagramKey)
	Images  map[string]*Job // by file path
	// Gen counts finished jobs, so the preview is drawn again when one finishes.
	Gen int
	Sel Sel
}

// Kit is what the editor brings to the making of a preview.
type Kit struct {
	Command string               // draws a mermaid diagram (mermaid-command of the config)
	Text    func(msg.Msg) string // a message in the language the UI shows
	Lex     LexFunc              // colors a line of code
}
