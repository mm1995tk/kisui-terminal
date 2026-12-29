// Package find is the search in the file that is shown: the box it is typed in,
// what it matches, and the text going to the match as it is typed. What it asks of
// the rest of the editor it gives back as Outcomes.
package find

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/match"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/widget"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Outcome is something that follows from what was done in the box and that the rest
// of the editor acts on. The box moves in no text itself but to bring it back.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Reached says that the text goes to a match.
type Reached struct{ Hit match.Hit }

// Decided says that the search is over, at a match: Search, going Backward, is what
// is looked for from now on. From is where the cursor was before it.
type Decided struct {
	Search   *match.Search
	Backward bool
	From     buffer.Pos
}

func (Reached) isOutcome() {}
func (Decided) isOutcome() {}

// Box is the box of the search. Its conditions stay for the next time.
type Box struct {
	Open  bool
	Input widget.InputField

	Case, Word, Regex bool

	Search   *match.Search // what is typed, looked for
	At       int           // the place among its Hits of the match the text is at, -1 for none
	backward bool          // it goes to the matches before the cursor

	b    *buffer.Buffer // the text it is on
	ver  int            // the version of it that At is of
	from buffer.Spot    // where that was

	last *match.Search // what was looked for before, for a box that nothing is typed in
}

// New is the closed box.
func New() Box {
	in := widget.NewInputField(0)
	in.Placeholder = msg.T(dict.Dict.FindTitle)
	return Box{
		Open: false, Input: in, Case: false, Word: false, Regex: false,
		Search: match.New(match.Cond{Text: "", Case: false, Word: false, Regex: false}), At: -1, backward: false,
		b: nil, ver: 0, from: buffer.Spot{}, last: nil,
	}
}

// Show opens the box on b, with text in it. last is what was looked for before (nil:
// nothing): it is looked for again when nothing is typed.
func (x *Box) Show(b *buffer.Buffer, text string, backward bool, last *match.Search) {
	if last != nil && last.Cond.Text == "" {
		last = nil
	}
	x.Open, x.backward, x.last = true, backward, last
	x.b, x.ver, x.from = b, b.Version, b.Spot()
	x.Input.Placeholder = msg.T(dict.Dict.FindTitle)
	if last != nil {
		x.Input.Placeholder = msg.S(last.Cond.Text)
	}
	x.Input.SetValue(text)
	x.Input.CursorEnd()
	x.Input.Focus()
	x.Search = match.New(x.cond())
	x.At = x.Search.Selected(b)
}

func (x *Box) cond() match.Cond {
	return match.Cond{Text: x.Input.Value(), Case: x.Case, Word: x.Word, Regex: x.Regex}
}

// Close closes the box where the text is, with nothing decided.
func (x *Box) Close() {
	x.Open = false
	x.Input.Blur()
	x.b, x.last = nil, nil
}

// On makes b the text that is searched, when another one is shown since the box was
// opened. What the box says is of b as it is now: of another text, or after a change,
// the match it was at is one only if b has it selected.
func (x *Box) On(b *buffer.Buffer) {
	if x.b == b && x.ver == b.Version {
		return
	}
	if x.b != b {
		x.b, x.from = b, b.Spot()
	}
	x.ver, x.At = b.Version, x.Search.Selected(b)
}

// Type passes a key or a paste to the input. Backspace in an empty one closes the
// box.
func (x *Box) Type(in keys.Event) []Outcome {
	before := x.Input.Value()
	if k, ok := in.(keys.Key); ok && before == "" && k.String() == "backspace" {
		x.Cancel()
		return nil
	}
	x.Input.Update(in)
	if x.Input.Value() == before {
		return nil
	}
	return x.look()
}

// ToggleCase, ToggleWord and ToggleRegex switch a condition and search again.
func (x *Box) ToggleCase() []Outcome  { x.Case = !x.Case; return x.look() }
func (x *Box) ToggleWord() []Outcome  { x.Word = !x.Word; return x.look() }
func (x *Box) ToggleRegex() []Outcome { x.Regex = !x.Regex; return x.look() }

// look looks for what is typed from where the text was when the box was opened, and
// goes there again when nothing matches.
func (x *Box) look() []Outcome {
	x.Search = match.New(x.cond())
	x.b.GoBack(x.from)
	from := x.from.Cur()
	if x.backward {
		from = x.from.Start()
	}
	return x.reach(x.Search.Next(x.b, from, x.backward))
}

func (x *Box) reach(at int) []Outcome {
	x.At = at
	if at < 0 {
		return nil
	}
	return []Outcome{Reached{Hit: x.Search.Hits(x.b)[at]}}
}

// next goes to the match after the cursor, or with backward to the one before it.
func (x *Box) next(backward bool) []Outcome {
	return x.reach(x.Search.Next(x.b, x.b.Cur, backward))
}

// Move goes to the next match (d 1) or to the one before it (d -1).
func (x *Box) Move(d int) []Outcome {
	if x.again() {
		return x.look()
	}
	n := len(x.Search.Hits(x.b))
	switch {
	case n == 0:
		return nil
	case x.At < 0:
		return x.next(d < 0)
	}
	return x.reach((min(x.At, n-1) + d + n) % n)
}

// again puts what was looked for before into a box that nothing is typed in, and
// reports whether it did.
func (x *Box) again() bool {
	if x.Input.Value() != "" || x.last == nil {
		return false
	}
	c := x.last.Cond
	x.Case, x.Word, x.Regex = c.Case, c.Word, c.Regex
	x.Input.SetValue(c.Text)
	x.Input.CursorEnd()
	return true
}

// Decide closes the box and leaves the text at the match. With no match the box
// stays, and when there is nothing to look for either, it is closed.
func (x *Box) Decide() []Outcome {
	var outs []Outcome
	if x.again() {
		outs = x.look()
	}
	switch {
	case x.Input.Value() == "":
		x.Close()
		return nil
	case x.At < 0: // at none yet, on a text that came under the box
		if outs = x.next(x.backward); outs == nil {
			return nil
		}
	}
	outs = append(outs, Decided{Search: x.Search, Backward: x.backward, From: x.from.Cur()})
	x.Close()
	return outs
}

// Cancel closes the box and brings the text back to where it was when it was opened.
func (x *Box) Cancel() {
	x.b.GoBack(x.from)
	x.Close()
}

// Leave closes the box because the person goes on elsewhere: the text stays where it
// is, and what was found is looked for from now on.
func (x *Box) Leave() []Outcome {
	if x.At >= 0 {
		return x.Decide()
	}
	x.Close()
	return nil
}
