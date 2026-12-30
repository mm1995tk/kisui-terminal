package lspui

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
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

// SelCopied is a text to put in the clipboard that the pointer selected.
type SelCopied struct{ Text string }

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

// Goto is the place to open and move to.
type Goto struct{ To lspdata.Location }

// MoveCursor moves the cursor of In to a place in it.
type MoveCursor struct {
	In *buffer.Buffer
	To buffer.Pos
}

// Pick is rows for the person to pick one from: Row.Picked says what follows.
type Pick struct {
	Title msg.Msg
	Rows  []Row
}

// SymbolsTyped says that the input of the project's symbols was edited: when
// After has passed, give it to ProjectSymbols.Settled.
type SymbolsTyped struct {
	After time.Duration
	seq   int
}

// SymbolsWanted is a request for the project's symbols that match the input as
// it is now: give what the server answers to ProjectSymbols.Take.
type SymbolsWanted struct{ seq int }

// Relist is the rows to show in the open list of the project's symbols.
type Relist struct{ Rows []Row }

// Resolve is the code action that was picked: have the server that offered it
// fill in its edit, and give the answer to Resolved.
type Resolve struct{ Action lspdata.CodeAction }

// Edit is the edits to make to files.
type Edit struct{ Files lspdata.WorkspaceEdit }

// Execute is the command of a code action, for the server that offered it.
type Execute struct{ Command lspdata.Command }

func (Dwell) isOutcome()         {}
func (Copied) isOutcome()        {}
func (SelCopied) isOutcome()     {}
func (Insert) isOutcome()        {}
func (Notice) isOutcome()        {}
func (Goto) isOutcome()          {}
func (MoveCursor) isOutcome()    {}
func (Pick) isOutcome()          {}
func (SymbolsTyped) isOutcome()  {}
func (SymbolsWanted) isOutcome() {}
func (Relist) isOutcome()        {}
func (Resolve) isOutcome()       {}
func (Edit) isOutcome()          {}
func (Execute) isOutcome()       {}

// said is the Notice of m, which is not an error.
func said(m msg.Msg) []Outcome { return []Outcome{Notice{Msg: m, Bad: false}} }

// State is what the editor shows of the language servers.
type State struct {
	hover HoverPopup
	comp  *CompletionPopup // the open completion list; nil = none
	sig   SigHelp
	// Symbols is the list of the project's symbols while it is open.
	symbols ProjectSymbols
}

// NewState is the state with nothing open.
func NewState() State {
	return State{
		hover:   newHoverPopup(),
		comp:    nil,
		sig:     SigHelp{popup: nil, seq: 0},
		symbols: ProjectSymbols{seq: 0, rows: nil},
	}
}

// Hover is the hover popup.
func (s *State) Hover() *HoverPopup { return &s.hover }

// Sig is the signature help.
func (s *State) Sig() *SigHelp { return &s.sig }

// Symbols is the list of the project's symbols.
func (s *State) Symbols() *ProjectSymbols { return &s.symbols }

// Anchor is the place in b, the file shown, that an open popup hangs from: the
// character the pointer opened the hover at, or the cursor.
func (s *State) Anchor(b *buffer.Buffer) buffer.Pos {
	if s.comp == nil && s.hover.at != nil {
		// The file may have shrunk (a reload) since the pointer opened it.
		row := clamp(s.hover.at.Row, 0, len(b.Lines)-1)
		return buffer.Pos{Row: row, Col: clamp(s.hover.at.Col, 0, len(b.Lines[row]))}
	}
	return b.Cur
}
