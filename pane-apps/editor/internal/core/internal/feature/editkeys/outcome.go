package editkeys

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// Outcome is something that follows from a key and that the rest of the editor
// acts on. The modal editing itself only edits and moves in the buffer it is
// given: it opens no tab or list, asks no language server, starts no timer and
// writes no status line. Its methods give back what is left to do, in order.
// Nil means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Follow says whether the view goes to the cursor, or stays where it is.
type Follow struct{ Cursor bool }

// Notice is a line for the person. Bad marks it as an error.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

// Counted is a line for the person about the matches in the text that was searched,
// which says nothing of another text.
type Counted struct{ Msg msg.Msg }

// Leap says that the cursor went far away from From, a place to come back to.
type Leap struct{ From buffer.Pos }

// Copied is a text for the system clipboard, from At on in the text the key
// acted on; it goes to the register too.
type Copied struct {
	Text string
	At   buffer.Pos
}

// Yanked says that Text went to the register, from At on in the text the key
// acted on (where it was, when the key deleted it).
type Yanked struct {
	Text string
	At   buffer.Pos
}

// Do is a command of the editor that reaches out of the buffer.
type Do struct{ What Command }

// Leaf is the command called Name of those the editor has besides (State.Bind).
type Leaf struct{ Name string }

// Ex is a ":" command line, without the colon.
type Ex struct{ Line string }

// SpaceKey is a key pressed while the Space tree waits for one.
type SpaceKey struct{ Key string }

// Prompt is the bottom command line to open: "s" selects the matches in the
// selection.
type Prompt struct{ Kind string }

// Typed says that one character was typed at the cursor, which the completion
// and the signature help follow. Many says that there are several cursors.
type Typed struct {
	Rune rune
	Many bool
}

// Erased says that the character before the cursor was taken away, which the
// completion follows.
type Erased struct{}

// EndCompletion says that the word at the cursor is not being typed any more.
type EndCompletion struct{}

// Record says that Key was typed in insert mode: give it to State.Record once
// what came before is done, for "." to repeat it.
type Record struct{ Key keys.Key }

// PlayOn says that "." has more to repeat: call State.PlayOn once what came
// before is done, with the text that is shown then.
type PlayOn struct{}

// HalfPage is a scroll by half a page, down (Dir 1) or up (-1). Keep leaves the
// cursor on its line as long as the screen shows it.
type HalfPage struct {
	Dir    int
	Extend bool
	Keep   bool
}

// ScrollLine is one line of a held scroll of Buf, as HalfPage says. Give
// whether it moved to State.Scrolled, which says what follows.
type ScrollLine struct {
	Buf    *buffer.Buffer
	Dir    int
	Extend bool
	Keep   bool
}

// NextLine says that a held scroll goes on: when After has passed, give Seq to
// State.Tick.
type NextLine struct {
	After time.Duration
	Seq   int
}

func (Follow) isOutcome()        {}
func (Notice) isOutcome()        {}
func (Counted) isOutcome()       {}
func (Leap) isOutcome()          {}
func (Copied) isOutcome()        {}
func (Yanked) isOutcome()        {}
func (Do) isOutcome()            {}
func (Leaf) isOutcome()          {}
func (Ex) isOutcome()            {}
func (SpaceKey) isOutcome()      {}
func (Prompt) isOutcome()        {}
func (Typed) isOutcome()         {}
func (Erased) isOutcome()        {}
func (EndCompletion) isOutcome() {}
func (Record) isOutcome()        {}
func (PlayOn) isOutcome()        {}
func (HalfPage) isOutcome()      {}
func (ScrollLine) isOutcome()    {}
func (NextLine) isOutcome()      {}

// said is the Notice of m, which is not an error.
func said(m msg.Msg) []Outcome { return []Outcome{Notice{Msg: m, Bad: false}} }

// failed is the Notice of err.
func failed(err error) []Outcome { return []Outcome{Notice{Msg: msg.Of(err), Bad: true}} }

// Command is an operation of the editor that a key of the modal editing asks
// for and that is not done in the buffer alone.
type Command int

const (
	Hover           Command = iota // the documentation at the cursor
	Definition                     // go to the definition
	References                     // list the usages
	Complete                       // open the completion list
	Rename                         // rename the symbol at the cursor
	NextDiagnostic                 // go to the next problem
	PrevDiagnostic                 // go to the previous one
	NextMark                       // go to the next mark of an agent
	PrevMark                       // go to the previous one
	JumpBackward                   // go back in the jump list
	JumpForward                    // go forward in it
	LastFile                       // the file shown before this one
	ToggleComment                  // comment the lines out, or back in
	ScrollLeft                     // scroll sideways by half a screen; the cursor stays
	ScrollRight                    // the same to the right
	FlipLineNumbers                // the line numbers the other way
	Find                           // open the find box
	FindBackward                   // open it to search towards the start of the file
	PasteClipboard                 // put the text of the system clipboard at the cursor
)

func do(c Command) []Outcome { return []Outcome{Do{What: c}} }
