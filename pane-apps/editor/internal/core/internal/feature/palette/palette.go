// Package palette is the window that a line is typed into and a row chosen
// from: files by name (Quick Open; "name:line" is a line of one), the commands (">"), a line to go to (":"), a
// list to pick from, and a question to answer.
package palette

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// State is the palette: what it is open for, what is typed and the row chosen.
type State struct {
	shown bool
	input widget.InputField
	sel   int
	items []Item   // the rows that match what is typed
	files []string // the files to open, relative to the root

	prompt msg.Msg // the question asked (Ask); empty when none is

	picking bool // a row of Rows is asked for (Pick)
	title   msg.Msg
	rows    []Item // the rows to pick from, all of them
	live    bool   // something else filters Rows (PickLive)

	pickKeys []string // the keys besides Enter that pick a row (PickAlsoWith); Pick clears them
}

// New is the closed palette.
func New() State {
	return State{
		shown:    false,
		input:    widget.NewInputField(4096),
		sel:      0,
		items:    nil,
		files:    nil,
		prompt:   msg.S(""),
		picking:  false,
		title:    msg.S(""),
		rows:     nil,
		live:     false,
		pickKeys: nil,
	}
}

// Open reports whether the palette is open.
func (s *State) Open() bool { return s.shown }

// Input is the field the query or the answer is typed in.
func (s *State) Input() *widget.InputField { return &s.input }

// Sel is the row chosen.
func (s *State) Sel() int { return s.sel }

// Prompt is the question asked (Ask), empty when none is.
func (s *State) Prompt() msg.Msg { return s.prompt }

// Rows is the rows to pick from, all of them.
func (s *State) Rows() []Item { return s.rows }

// Show opens the palette on the files under root and the commands, with initial
// typed in.
func (s *State) Show(root, initial string) {
	s.picking = false
	s.live = false
	s.prompt = msg.S("")
	s.files = filesUnder(root)
	s.open(msg.T(dict.Dict.PalettePlaceholder), initial)
}

// Ask opens the palette as the question prompt, with initial typed in as the
// answer.
func (s *State) Ask(prompt msg.Msg, initial string) {
	s.picking = false
	s.live = false
	s.prompt = prompt
	s.items = nil
	s.open(msg.S(""), initial)
}

// Pick opens the palette as a list of rows that what is typed filters.
func (s *State) Pick(title msg.Msg, rows []Item) {
	s.picking = true
	s.live = false
	s.prompt = msg.S("")
	s.title = title
	s.pickKeys = nil
	s.setRows(rows)
	s.open(msg.T(dict.Dict.PaletteFilter), "")
}

// PickAlsoWith has keys pick a row of the list that is open, as Enter does.
func (s *State) PickAlsoWith(keys ...string) { s.pickKeys = keys }

// PickLive is Pick for a list that something else filters: it starts empty, and
// each change of the query is a Typed, which Relist answers.
func (s *State) PickLive(title msg.Msg) {
	s.Pick(title, nil)
	s.live = true
	s.input.Placeholder = msg.T(dict.Dict.PaletteTypeName)
}

// Live reports whether the palette is open on a list of PickLive.
func (s *State) Live() bool { return s.shown && s.live }

// Relist replaces the rows to pick from and selects the first.
func (s *State) Relist(rows []Item) {
	s.setRows(rows)
	s.sel = 0
}

func (s *State) setRows(rows []Item) {
	for i := range rows {
		rows[i].index = i
	}
	s.rows = rows
}

func (s *State) open(placeholder msg.Msg, initial string) {
	s.shown = true
	s.input.Placeholder = placeholder
	s.input.SetValue(initial)
	s.input.CursorEnd()
	s.sel = 0
	s.input.Focus()
}

// Close closes the palette.
func (s *State) Close() {
	s.shown = false
	s.input.Blur()
}

// Take handles a key press or a paste. commands are the ones ">" lists.
func (s *State) Take(in keys.Event, commands []Command) []Outcome {
	k, ok := in.(keys.Key)
	if !ok {
		return s.typed(in, commands)
	}
	key := k.String()
	// A question has no list: Ctrl+J / Ctrl+K are the input's.
	if !s.prompt.IsZero() && (key == "ctrl+j" || key == "ctrl+k") {
		return s.typed(in, commands)
	}
	if s.picking && slices.Contains(s.pickKeys, key) {
		return s.submit(key)
	}
	switch key {
	case "esc", "ctrl+c":
		s.Close()
		return nil
	case "up", "ctrl+k", "shift+tab":
		if s.sel > 0 {
			s.sel--
		}
		return nil
	case "down", "ctrl+j", "tab":
		if s.sel < len(s.items)-1 {
			s.sel++
		}
		return nil
	case "enter":
		return s.submit(key)
	}
	return s.typed(in, commands)
}

// typed passes a key or a paste to the input, and lists what matches then.
func (s *State) typed(in keys.Event, commands []Command) []Outcome {
	old := s.input.Value()
	s.input.Update(in)
	s.sel = 0
	s.filter(commands)
	if s.picking && s.live && s.input.Value() != old {
		return []Outcome{Typed{}}
	}
	return nil
}

// Choose submits the palette with the row i of the list, if there is one.
func (s *State) Choose(i int) []Outcome {
	if i < 0 || i >= len(s.items) {
		return nil
	}
	s.sel = i
	return s.submit("enter")
}

// submit closes the palette on what is typed and the row chosen.
func (s *State) submit(key string) []Outcome {
	v := s.input.Value()
	s.Close()
	chosen := -1 // the index of the row in what it was listed from
	at := place{line: 0, col: 0}
	if s.sel < len(s.items) {
		chosen, at = s.items[s.sel].index, s.items[s.sel].at
	}
	switch {
	case s.picking:
		if chosen >= 0 {
			return []Outcome{Picked{Index: chosen, Key: key}}
		}
	case !s.prompt.IsZero():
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
	s.input.SetWidth(max(1, w-ansi.StringWidth(s.Label())-2))
}

// CaretCols is how far into the window (its label, then the query) the caret is,
// in cells.
func (s *State) CaretCols() int { return ansi.StringWidth(s.Label()) + s.input.Caret() }

// Selected is the index in Rows of the row that is selected, or -1 for none.
func (s *State) Selected() int {
	if !s.picking || s.sel >= len(s.items) {
		return -1
	}
	return s.items[s.sel].index
}
