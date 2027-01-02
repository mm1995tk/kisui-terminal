package pasting

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
)

// The UI reads the clipboard (the Port's ReadClipboard), which can take a while: in
// kisui-terminal the window has it. What is typed until the answer comes is kept and
// done after the paste, so that it does not land before it or somewhere else. So is what
// the pointer does: it can show another file, where the keys before it do not belong. What
// an agent, another process or a server does is not kept: when it has moved the keyboard by
// the time the answer comes, the paste and the keys are dropped (route.Aim).

// Target is where the text of the clipboard goes.
type Target int

// The values of Target.
const (
	After  Target = iota // after the selection (Space p)
	Before               // before the selection (Space P)
	cursor               // at the cursor (Ctrl+V in insert mode)
	Field                // in the field that takes every key (Ctrl+V there)
)

// Waited is a paste whose text has come, and what waited for it.
type Waited struct {
	To      Target
	Tab     *desk.Tab   // the text it goes in; nil for Field
	At      route.Taker // the field it goes in
	Dropped bool        // the keyboard has moved: nothing is pasted, and no key goes on
	Rest    []editkeys.Outcome
	Held    []any // what Hold kept, in order
}

// Wait is the clipboard being read: where its text goes, and what waits for it. The zero
// Wait waits for nothing.
type Wait struct {
	n     int  // counts the reads; the last one
	on    bool // its answer is to come
	what  Waited
	aimed bool
	aim   route.Aim // what had the keyboard once it was asked for
}

// begin waits for the next read, whose number it gives.
func (w *Wait) begin(to Target, t *desk.Tab, at route.Taker) int {
	w.n++
	w.on, w.what.To, w.what.Tab, w.what.At = true, to, t, at
	w.aimed = false // when the round is over: what asks can still close, as the command line does
	return w.n
}

// Reads is how many times the clipboard was asked for, which is the number of the last read.
func (w *Wait) Reads() int { return w.n }

// On reports whether an answer is waited for.
func (w *Wait) On() bool { return w.on }

// Aim says, once the round of the message that asked is over, where what is typed goes.
func (w *Wait) Aim(now route.Aim) {
	if w.on && !w.aimed {
		w.aimed, w.aim = true, now
	}
}

// Hold keeps in for after the paste: a key, its release, a paste, or a func() []event.Effect
// that does what the pointer did. It reports false when none is waited for.
func (w *Wait) Hold(in any) bool {
	if w.on {
		w.what.Held = append(w.what.Held, in)
	}
	return w.on
}

// Then keeps what the key that asked has left to do for after the paste.
func (w *Wait) Then(rest []editkeys.Outcome) { w.what.Rest = append(w.what.Rest, rest...) }

// End is the answer to the read n, with where what is typed goes now. ok is false when that
// read is not waited for (it was given up).
func (w *Wait) End(n int, now route.Aim) (was Waited, ok bool) {
	if !w.on || n != w.n {
		return Waited{To: After, Tab: nil, At: route.TakerNone, Dropped: false, Rest: nil, Held: nil}, false
	}
	was = w.what
	if w.aimed && w.aim != now {
		was.Dropped, was.Rest = true, nil
		was.Held = slices.DeleteFunc(was.Held, func(in any) bool {
			_, released := in.(event.KeyReleased) // of a key that was pressed before
			return !released
		})
	}
	w.on, w.what = false, Waited{To: After, Tab: nil, At: route.TakerNone, Dropped: false, Rest: nil, Held: nil}
	return was, true
}
