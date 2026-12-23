package lspui

import (
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// Outcome is something that follows from what a language server answered or
// the person did with it, and that the rest of the editor acts on. The state
// here asks no server, opens no file, edits no text, moves no cursor, starts
// no timer and writes no status line: its methods change it and give back what
// is left to do, in order. Nil means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Dwell says that the pointer came to rest on a word: when After has passed,
// give Seq to HoverPopup.Dwelt, which says whether it is still there.
type Dwell struct {
	After time.Duration
	Seq   int
}

// Copied is a text to put in the clipboard. The icon of its section shows it;
// give the value to HoverPopup.CopiedFaded a moment later to put the icon back.
type Copied struct {
	Text string
	seq  int
}

// Insert is the text that replaces the file from Start to the cursor. Snippet
// says that it is in the syntax of a snippet.
type Insert struct {
	Start   buffer.Pos
	Text    string
	Snippet bool
}

// Notice is a line for the person. Bad marks it as an error.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

func (Dwell) isOutcome()  {}
func (Copied) isOutcome() {}
func (Insert) isOutcome() {}
func (Notice) isOutcome() {}

// said is the Notice of m, which is not an error.
func said(m msg.Msg) []Outcome { return []Outcome{Notice{Msg: m, Bad: false}} }

// State is what the editor shows of the language servers.
type State struct {
	Hover HoverPopup
	Comp  *CompletionPopup // the open completion list; nil = none
	Sig   SigHelp
}

// NewState is the state with nothing open.
func NewState() State {
	return State{Hover: newHoverPopup(), Comp: nil, Sig: SigHelp{popup: nil, seq: 0}}
}

// Anchor is the place in b, the file shown, that an open popup hangs from: the
// character the pointer opened the hover at, or the cursor.
func (s *State) Anchor(b *buffer.Buffer) buffer.Pos {
	if s.Comp == nil && s.Hover.At != nil {
		// The file may have shrunk (a reload) since the pointer opened it.
		row := clamp(s.Hover.At.Row, 0, len(b.Lines)-1)
		return buffer.Pos{Row: row, Col: clamp(s.Hover.At.Col, 0, len(b.Lines[row]))}
	}
	return b.Cur
}
