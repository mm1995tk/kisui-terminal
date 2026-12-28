// Package palette is the window that a line is typed into and a row chosen
// from: files by name (Quick Open; "name:line" is a line of one), the commands (">"), a line to go to (":"), a
// list to pick from, and a question to answer.
package palette

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/widget"
)

// State is the palette: what it is open for, what is typed and the row chosen.
type State struct {
	Open  bool
	Input widget.InputField
	Sel   int
	items []Item   // the rows that match what is typed
	files []string // the files to open, relative to the root

	Prompt msg.Msg // the question asked (Ask); empty when none is

	picking bool // a row of Rows is asked for (Pick)
	title   msg.Msg
	Rows    []Item // the rows to pick from, all of them
	live    bool   // something else filters Rows (PickLive)

	PickKeys []string // the keys besides Enter that pick a row of Rows; Pick clears them

	// text turns a message into words, to match and measure them.
	text func(msg.Msg) string
}

// New is the closed palette. text gives a message in the language of the UI.
func New(text func(msg.Msg) string) State {
	return State{
		Open:     false,
		Input:    widget.NewInputField(4096),
		Sel:      0,
		items:    nil,
		files:    nil,
		Prompt:   msg.Msg{Key: "", Args: nil},
		picking:  false,
		title:    msg.Msg{Key: "", Args: nil},
		Rows:     nil,
		live:     false,
		PickKeys: nil,
		text:     text,
	}
}

// Show opens the palette on the files under root and the commands, with initial
// typed in.
func (s *State) Show(root, initial string) {
	s.picking = false
	s.live = false
	s.Prompt = msg.Msg{Key: "", Args: nil}
	s.files = filesUnder(root)
	s.open(msg.T("palette.placeholder"), initial)
}

// Ask opens the palette as the question prompt, with initial typed in as the
// answer.
func (s *State) Ask(prompt msg.Msg, initial string) {
	s.picking = false
	s.live = false
	s.Prompt = prompt
	s.items = nil
	s.open(msg.Msg{Key: "", Args: nil}, initial)
}

// Pick opens the palette as a list of rows that what is typed filters.
func (s *State) Pick(title msg.Msg, rows []Item) {
	s.picking = true
	s.live = false
	s.Prompt = msg.Msg{Key: "", Args: nil}
	s.title = title
	s.PickKeys = nil
	s.setRows(rows)
	s.open(msg.T("palette.filter"), "")
}

// PickLive is Pick for a list that something else filters: it starts empty, and
// each change of the query is a Typed, which Relist answers.
func (s *State) PickLive(title msg.Msg) {
	s.Pick(title, nil)
	s.live = true
	s.Input.Placeholder = msg.T("palette.typename")
}

// Live reports whether the palette is open on a list of PickLive.
func (s *State) Live() bool { return s.Open && s.live }

// Relist replaces the rows to pick from and selects the first.
func (s *State) Relist(rows []Item) {
	s.setRows(rows)
	s.Sel = 0
}

func (s *State) setRows(rows []Item) {
	for i := range rows {
		rows[i].index = i
	}
	s.Rows = rows
}

func (s *State) open(placeholder msg.Msg, initial string) {
	s.Open = true
	s.Input.Placeholder = placeholder
	s.Input.SetValue(initial)
	s.Input.CursorEnd()
	s.Sel = 0
	s.Input.Focus()
}

// Close closes the palette.
func (s *State) Close() {
	s.Open = false
	s.Input.Blur()
}

// Take handles a key press or a paste. commands are the ones ">" lists.
func (s *State) Take(in keys.Event, commands []Command) []Outcome {
	k, ok := in.(keys.Key)
	if !ok {
		return s.typed(in, commands)
	}
	key := k.String()
	// A question has no list: Ctrl+J / Ctrl+K are the input's.
	if !s.Prompt.IsZero() && (key == "ctrl+j" || key == "ctrl+k") {
		return s.typed(in, commands)
	}
	if s.picking && slices.Contains(s.PickKeys, key) {
		return s.submit(key)
	}
	switch key {
	case "esc", "ctrl+c":
		s.Close()
		return nil
	case "up", "ctrl+k", "shift+tab":
		if s.Sel > 0 {
			s.Sel--
		}
		return nil
	case "down", "ctrl+j", "tab":
		if s.Sel < len(s.items)-1 {
			s.Sel++
		}
		return nil
	case "enter":
		return s.submit(key)
	}
	return s.typed(in, commands)
}

// typed passes a key or a paste to the input, and lists what matches then.
func (s *State) typed(in keys.Event, commands []Command) []Outcome {
	old := s.Input.Value()
	s.Input.Update(in)
	s.Sel = 0
	s.filter(commands)
	if s.picking && s.live && s.Input.Value() != old {
		return []Outcome{Typed{}}
	}
	return nil
}

// Choose submits the palette with the row i of the list, if there is one.
func (s *State) Choose(i int) []Outcome {
	if i < 0 || i >= len(s.items) {
		return nil
	}
	s.Sel = i
	return s.submit("enter")
}

// submit closes the palette on what is typed and the row chosen.
func (s *State) submit(key string) []Outcome {
	v := s.Input.Value()
	s.Close()
	chosen := -1 // the index of the row in what it was listed from
	at := place{line: 0, col: 0}
	if s.Sel < len(s.items) {
		chosen, at = s.items[s.Sel].index, s.items[s.Sel].at
	}
	switch {
	case s.picking:
		if chosen >= 0 {
			return []Outcome{Picked{Index: chosen, Key: key}}
		}
	case !s.Prompt.IsZero():
		return []Outcome{Answered{Text: v}}
	case strings.HasPrefix(v, ":"):
		return []Outcome{Line{Text: strings.TrimSpace(v[1:])}}
	case strings.HasPrefix(v, ">"):
		if chosen >= 0 {
			return []Outcome{Run{Index: chosen}}
		}
	default:
		if chosen >= 0 {
			return []Outcome{Open{File: s.files[chosen], Line: at.line, Col: at.col}}
		}
	}
	return nil
}

// Fit lists what matches and sizes the input, for a window w cells wide.
func (s *State) Fit(commands []Command, w int) {
	s.filter(commands)
	s.Input.SetWidth(max(1, w-ansi.StringWidth(s.Label())-2))
}

// CaretCols is how far into the window (its label, then the query) the caret is,
// in cells.
func (s *State) CaretCols() int { return ansi.StringWidth(s.Label()) + s.Input.Caret() }

// Selected is the index in Rows of the row that is selected, or -1 for none.
func (s *State) Selected() int {
	if !s.picking || s.Sel >= len(s.items) {
		return -1
	}
	return s.items[s.Sel].index
}
