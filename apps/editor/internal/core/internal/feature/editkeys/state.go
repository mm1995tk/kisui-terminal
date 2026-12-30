// Package editkeys is the modal editing, after Helix: the modes, the keys typed of
// a command not finished yet, which command a key runs, and the commands that
// edit and move in a buffer. What a key asks of the rest of the editor it gives
// back as Outcomes.
package editkeys

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/match"
)

// Mode is the Helix mode: normal, insert or select.
type Mode int

const (
	Normal Mode = iota
	Insert
	Select
)

// Label is the name of the mode on the status line.
func (m Mode) Label() string {
	switch m {
	case Insert:
		return "INS"
	case Select:
		return "SEL"
	case Normal:
		// handled after the switch
	}
	return "NOR"
}

// State is the modal editing of the editor: the mode, the keys typed of
// a command not finished yet, the count, the last search and what "." repeats.
type State struct {
	keymap         keymap
	Mode           Mode
	Pending        string // the keys typed of a command not finished yet; " " and "space x" are the Space tree
	count          int
	Register       string        // what d, c and y took and p puts; a text copied anywhere in the editor goes here too
	Search         *match.Search // what n and N look for; nil before the first search
	searchBackward bool
	lit            lit       // where its matches are shown
	dot            dotRepeat // what "." repeats
	picked         picked    // what the person picked (Picked)
	Hold           Hold      // Ctrl+D / Ctrl+U scrolling while it is held
}

// Shown is the text the keys act on, and what the commands need to know of how
// it is shown.
type Shown struct {
	Buf      *buffer.Buffer
	Rows     int               // the rows of text on the screen
	Page     int               // how many rows a page scroll moves
	LineAt   func(row int) int // the line shown on a row of the screen
	Releases bool              // the terminal reports when a key is let go
}

// InSpaceTree reports whether the next key goes to the Space tree: after Space,
// or after Space and a group key.
func (s *State) InSpaceTree() bool {
	return s.Pending == " " || strings.HasPrefix(s.Pending, "space ")
}

// Begun reports whether keys or a count were typed of a command not finished yet.
func (s *State) Begun() bool { return s.Pending != "" || s.count > 0 }

// Forget drops the keys and the count typed of a command not finished yet.
func (s *State) Forget() { s.Pending, s.count = "", 0 }

// take puts text, which was at at, in the register.
func (s *State) take(text string, at buffer.Pos) []Outcome {
	s.Register = text
	return []Outcome{Yanked{Text: text, At: at}}
}

// CursorCell is where a cursor is drawn: Helix draws it on the last
// selected character when the selection extends forwards.
func (s *State) CursorCell(b *buffer.Buffer, anchor *buffer.Pos, cur buffer.Pos) buffer.Pos {
	if s.Mode == Insert || anchor == nil || !anchor.Less(cur) {
		return cur
	}
	if cur.Col > 0 {
		cur.Col = buffer.PrevCol(b.Lines[cur.Row], cur.Col)
	} else if cur.Row > 0 {
		cur.Row--
		cur.Col = len(b.Lines[cur.Row])
	}
	return cur
}
