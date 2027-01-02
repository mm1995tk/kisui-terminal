package explorer

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"

// Outcome is something that happened in the file tree and that the rest of the
// editor acts on. The tree itself opens no file, moves no tab or focus, asks
// nothing on the screen and writes no status line: its methods change its own
// state and the files on disk, and give back what is left to do, in order. Nil
// means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Open is a file to show in the editor, which takes the keys then. When it
// cannot be shown, give it to Tree.NotOpened, which says what follows.
type Open struct {
	Path    string
	clicked bool
}

// Peek is a file to show in the transient tab, without moving the keys.
type Peek struct{ Path string }

// Focus says that the tree takes the keys.
type Focus struct{}

// Ask is a question to put to the person, with Initial typed in as the answer.
// Give what they enter to Tree.Answered.
type Ask struct {
	Question msg.Msg
	Initial  string
	about    question
	path     string // the entry the question is about, when it is about one
}

// Confirm is a question to put to the person that yes or no answers; Yes and No
// say what the answers do. Give it to Tree.Confirmed when they say yes.
type Confirm struct {
	Question msg.Msg
	Yes, No  msg.Msg
	path     string // the entry to delete
}

// Renamed says that From was renamed to To on disk. Once the open files are
// moved along, give it to Tree.ShowRenamed.
type Renamed struct{ From, To string }

// CopyPath is the path to copy: the whole path with Abs, and otherwise the one from the
// folder of the editor.
type CopyPath struct {
	Path string
	Abs  bool
}

// Next says that the keys go on to the place after the tree.
type Next struct{}

// Leave says that the keys go to the editor, when it has something open.
type Leave struct{}

// Notice is a line for the person. Bad marks it as an error.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

func (Open) isOutcome()     {}
func (Peek) isOutcome()     {}
func (Focus) isOutcome()    {}
func (Ask) isOutcome()      {}
func (Confirm) isOutcome()  {}
func (Renamed) isOutcome()  {}
func (CopyPath) isOutcome() {}
func (Next) isOutcome()     {}
func (Leave) isOutcome()    {}
func (Notice) isOutcome()   {}

// said is the Notice of m, which is not an error.
func said(m msg.Msg) []Outcome { return []Outcome{Notice{Msg: m, Bad: false}} }

// failed is the Notice of err.
func failed(err error) []Outcome { return []Outcome{Notice{Msg: msg.Of(err), Bad: true}} }
