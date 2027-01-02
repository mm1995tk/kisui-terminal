// Package editkeys is the modal editing, after Helix: the modes, the keys typed of
// a command not finished yet, which command a key runs, and the commands that
// edit and move in a buffer. What a key asks of the rest of the editor it gives
// back as Outcomes.
package editkeys

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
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

// spaceGroup begins what is pending in a group of the Space tree.
const spaceGroup = "space "

// State is the modal editing of the editor: the mode, the keys typed of
// a command not finished yet, the count, the last search and what "." repeats.
type State struct {
	keymap         keymap
	mode           Mode
	pending        string // the keys typed of a command not finished yet; " " and "space x" are the Space tree
	count          int
	register       string        // what d, c and y took and p puts; a text copied anywhere in the editor goes here too
	search         *match.Search // what n and N look for; nil before the first search
	searchBackward bool
	lit            lit       // where its matches are shown
	dot            dotRepeat // what "." repeats
	picked         picked    // what the person picked (Picked)
	hold           hold      // Ctrl+D / Ctrl+U scrolling while it is held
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

// Mode is the mode the keys are read in.
func (s *State) Mode() Mode { return s.mode }

// Pending is the keys typed of a command not finished yet, as the status line
// shows them: "g", or in the Space tree "space" and "space x".
func (s *State) Pending() string {
	if s.pending == " " {
		return "space"
	}
	return s.pending
}

// Register is the text p puts.
func (s *State) Register() string { return s.register }

// Search is what n and N look for, nil before the first search.
func (s *State) Search() *match.Search { return s.search }

// StartInsert has the next keys type text, with no command that began it: "."
// does not repeat what is typed.
func (s *State) StartInsert() { s.mode = Insert }

// BackToNormal ends insert and select mode, as when the keys go to another text.
// The keys typed of a command not finished yet stay, and so does the insert
// being recorded.
func (s *State) BackToNormal() { s.mode = Normal }

// Keep puts text, copied somewhere in the editor or picked from the history, in
// the register.
func (s *State) Keep(text string) { s.register = text }

// EnterSpace has the next key pick from the Space tree: from its first level, or
// from the group of the key group when it is not empty.
func (s *State) EnterSpace(group string) {
	s.pending = " "
	if group != "" {
		s.pending = spaceGroup + group
	}
}

// LeaveSpace drops the keys typed of a command not finished yet. A count stays
// (Forget drops both).
func (s *State) LeaveSpace() { s.pending = "" }

// SpaceGroup is the key of the group of the Space tree the next key picks from,
// empty on the first level.
func (s *State) SpaceGroup() string {
	if group, ok := strings.CutPrefix(s.pending, spaceGroup); ok {
		return group
	}
	return ""
}

// InSpaceTree reports whether the next key goes to the Space tree: after Space,
// or after Space and a group key.
func (s *State) InSpaceTree() bool {
	return s.pending == " " || strings.HasPrefix(s.pending, spaceGroup)
}

// Begun reports whether keys or a count were typed of a command not finished yet.
func (s *State) Begun() bool { return s.pending != "" || s.count > 0 }

// Forget drops the keys and the count typed of a command not finished yet.
func (s *State) Forget() { s.pending, s.count = "", 0 }

// take puts text, which was at at, in the register.
func (s *State) take(text string, at buffer.Pos) []Outcome {
	s.register = text
	return []Outcome{Yanked{Text: text, At: at}}
}

// CursorCell is where a cursor is drawn: Helix draws it on the last
// selected character when the selection extends forwards.
func (s *State) CursorCell(b *buffer.Buffer, anchor *buffer.Pos, cur buffer.Pos) buffer.Pos {
	if s.mode == Insert || anchor == nil || !anchor.Less(cur) {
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
