// Package cmdline is the command line at the bottom of the editor: go to a line,
// and select what matches.
package cmdline

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Kind is what the line is for.
type Kind string

const (
	None   Kind = ""
	GoTo   Kind = "#" // go to a line
	Select Kind = "s" // select what matches
)

// State is the command line.
type State struct {
	open  bool
	kind  Kind
	input widget.InputField
}

// New is a line that is not open.
func New() State { return State{open: false, kind: None, input: widget.NewInputField(0)} }

// IsOpen reports whether the line is open.
func (s *State) IsOpen() bool { return s.open }

// Input is what is typed in the line.
func (s *State) Input() *widget.InputField { return &s.input }

// Open opens the line for kind, with text in it.
func (s *State) Open(kind Kind, text string) {
	s.open, s.kind = true, kind
	s.input.SetValue(text)
	s.input.CursorEnd()
	s.input.Focus()
}

// Close closes the line.
func (s *State) Close() {
	s.open = false
	s.input.Blur()
}

// Entered is the text entered in a line, and what for. Its Kind is None while
// nothing was entered.
type Entered struct {
	Kind Kind
	Text string
}

// Line is the text as the number of a line, for GoTo. ok is false for anything else.
func (e Entered) Line() (n int, ok bool) {
	n, err := strconv.Atoi(strings.TrimSpace(e.Text))
	return n, err == nil && n >= 1
}

// Key is a key pressed in the line, in which Enter enters the text. handled is
// false for a key to type (Type).
func (s *State) Key(key string) (e Entered, handled bool) {
	e = Entered{Kind: None, Text: ""}
	switch key {
	case "esc", "ctrl+c":
	case "enter":
		e = Entered{Kind: s.kind, Text: s.input.Value()}
	case "backspace":
		if s.input.Value() != "" {
			return e, false
		}
	default:
		return e, false
	}
	s.Close()
	return e, true
}

// Type passes a key or a paste to the line.
func (s *State) Type(in keys.Event) { s.input.Update(in) }

// Prefix is what the line shows before the text: the key that opened it ("s"), or
// the name of Go to line.
func (s *State) Prefix() msg.Msg {
	if s.kind == GoTo {
		return msg.T(dict.Dict.PromptGoTo)
	}
	return msg.S(string(s.kind))
}

// Fit sizes the input of the line, which has w cells, while it is open.
func (s *State) Fit(w int) {
	if s.open {
		s.input.SetWidth(max(1, w-3))
	}
}

// CaretCols is how far into the line (its prefix and the text before the cursor)
// the cursor is, in cells.
func (s *State) CaretCols() int {
	v := []rune(s.input.Value())
	pos := max(0, min(s.input.Position(), len(v)))
	return ansi.StringWidth(s.Prefix().String()) + ansi.StringWidth(string(v[:pos]))
}
