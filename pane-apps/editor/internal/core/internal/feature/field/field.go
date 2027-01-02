// Package field is the editor as an input field of another App: which completion it asked
// the App for, which answer is still for what is typed, and the offsets the App counts in,
// UTF-16 units from the start of the text.
package field

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// State is what a field has besides an editor of one file.
type State struct {
	name string // a file name, whose ending decides the syntax
	// asked is the last completion asked for, at the text version ver with the
	// cursor at cur.
	asked int
	ver   int
	cur   buffer.Pos
	// answered is the last completion that was answered: the open list is that of the
	// text only when it is asked.
	answered int
	// accept is set when Tab was pressed on a list still to be brought up to date: the
	// answer is accepted.
	accept bool
}

// New is a field with the syntax of a file called name.
func New(name string) State {
	return State{name: name, asked: 0, ver: -1, cur: buffer.Pos{Row: 0, Col: 0}, answered: 0, accept: false}
}

// Name is the file name that decides the syntax.
func (f *State) Name() string { return f.name }

// SyntaxName is the file name that decides the syntax of a text whose file is path: that of
// the field, or path when f is nil, which is an editor that is not a field.
func (f *State) SyntaxName(path string) string {
	if f == nil {
		return path
	}
	return f.name
}

// Restart forgets the completion asked for: an answer still to come is for the text before.
func (f *State) Restart() {
	f.asked++
	f.accept = false
}

// Question asks what can be typed at the offset At of Text. The answer names it by N.
type Question struct {
	N    int
	Text string
	At   int
}

// Ask is the question about the cursor of b.
func (f *State) Ask(b *buffer.Buffer) Question {
	f.asked++
	f.ver, f.cur = b.Version, b.Cur
	return Question{N: f.asked, Text: b.Text(), At: OffsetOf(b, b.Cur)}
}

// Current reports whether the answer to the question n is for b as it is now: neither the
// text nor the cursor has moved on.
func (f *State) Current(n int, b *buffer.Buffer) bool {
	return n == f.asked && b.Version == f.ver && b.Cur == f.cur
}

// Answered says that the list of the question n is open. accept reports whether its
// candidate is to be accepted at once.
func (f *State) Answered(n int) (accept bool) {
	accept = f.accept
	f.answered, f.accept = n, false
	return accept
}

// Outcome is what a key of the field asks of the editor.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// CloseList closes the completion list.
type CloseList struct{}

// Escaped says that Esc was pressed with no list open.
type Escaped struct{}

func (CloseList) isOutcome() {}
func (Escaped) isOutcome()   {}

// Key is what the field does with a key before the editor has it. listed says that the
// completion list is open. handled means that the key is done with.
func (f *State) Key(key string, listed bool) (outs []Outcome, handled bool) {
	f.accept = false
	switch key {
	case "tab":
		f.accept = listed && f.answered != f.asked
		return nil, f.accept
	case "ctrl+q", "ctrl+s", "super+s": // there is nothing to quit or to save
		return nil, true
	case "esc":
		if listed {
			f.asked++ // an answer still to come does not open it again
			return []Outcome{CloseList{}}, true
		}
		return []Outcome{Escaped{}}, false
	case "enter": // a new line, also while the list is open
		return []Outcome{CloseList{}}, false
	}
	return nil, false
}

// AsksAfter reports whether the completion is asked for after k changed the text: typing
// asks, and taking a character away asks again while the list is open.
func AsksAfter(k keys.Key, open bool) bool {
	switch key := k.String(); key {
	case "enter", "tab":
		return false
	case "backspace", "ctrl+h":
		return open || keys.Typed(k) != ""
	}
	return keys.Typed(k) != ""
}

// OffsetOf is the offset of p in the text of b.
func OffsetOf(b *buffer.Buffer, p buffer.Pos) int {
	n := lspdata.PosOf(b, p).Character
	for _, l := range b.Lines[:p.Row] {
		n += lspdata.ToUTF16(l, len(l)) + 1
	}
	return n
}

// PosAt is the place of the offset n in the text of b.
func PosAt(b *buffer.Buffer, n int) buffer.Pos {
	for row, l := range b.Lines {
		w := lspdata.ToUTF16(l, len(l))
		if n <= w || row == len(b.Lines)-1 {
			return buffer.Pos{Row: row, Col: lspdata.FromUTF16(l, max(0, n))}
		}
		n -= w + 1
	}
	return buffer.Pos{Row: 0, Col: 0}
}

// LFOnly is text with the line ends the editor has.
func LFOnly(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}
