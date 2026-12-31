package state

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// HandlePaste sends a bracketed paste to whatever has the keyboard, the same
// way HandleKey routes keys. Overlays that take no text ignore it.
func (a *State) HandlePaste(in keys.Paste) []event.Effect {
	to := a.taker()
	if to == takerLeaving || to == takerTrust {
		return nil // nothing happens until the question is answered, and the status line stays
	}
	a.status.Clear()
	if effs, handled := a.pasteTo(to, in); handled {
		return effs
	}
	switch a.keysAt() {
	case placeTerminal:
		s := strings.ReplaceAll(strings.ReplaceAll(in.Content, "\r\n", "\r"), "\n", "\r")
		a.out.ui.TermPaste(s)
		return nil
	case placeCard, placeTree, placeChanges:
		return nil // no text to put it in
	case placeText:
		// after the switch
	}
	return a.onSide(func(t *desk.Tab) []event.Effect { return a.edited(t, a.Pasting().typed(t, in)) })
}

// Pasting puts a text that is pasted, or the one on the clipboard, in a text or a field.
type Pasting struct {
	desk   *desk.State
	keys   *editkeys.State // the mode, and the register
	status *statusline.State
	system event.SystemPort // has the clipboard
	wait   *clipWait
}

// Pasting is what pastes.
func (a *State) Pasting() Pasting {
	return Pasting{desk: &a.desk, keys: &a.editKeys, status: &a.status, system: a.out.ui, wait: &a.clip}
}

// typed takes a paste while the editor has the keys: it goes to the
// text of t in insert mode. It gives back what is left to do in t.
func (x Pasting) typed(t *desk.Tab, in keys.Paste) []editkeys.Outcome {
	if !t.IsText() {
		return nil
	}
	if t.Buf.Refuse() || x.keys.Mode() != editkeys.Insert {
		return nil
	}
	if x.desk.FullPreview(t) {
		x.status.Info(msg.T(dict.Dict.FullPreview))
		return nil
	}
	return editkeys.Paste(t.Buf, in.Content)
}

// ---- the clipboard ----

// The UI reads the clipboard (the Port's ReadClipboard), which can take a while: in
// kisui-terminal the window has it. What is typed until the answer comes is kept and
// done after the paste, so that it does not land before it or somewhere else. So is what
// the pointer does (ByHand): it can show another file, where the keys before it do not
// belong. What an agent, another process or a server does is not kept: when it has moved
// the keyboard by the time the answer comes, the paste and the keys are dropped (aim).

// clipTimeout is how long the answer to a ReadClipboard is waited for.
const clipTimeout = 5 * time.Second

// clipTarget is where the text of the clipboard goes.
type clipTarget int

const (
	clipAfter  clipTarget = iota // after the selection (Space p)
	clipBefore                   // before the selection (Space P)
	clipCursor                   // at the cursor (Ctrl+V in insert mode)
	clipField                    // in the field that takes every key (Ctrl+V there)
)

// clipWait is the clipboard being read: where its text goes, and what waits for it.
type clipWait struct {
	n    int  // counts the reads; the last one
	on   bool // its answer is to come
	to   clipTarget
	tab  *desk.Tab // the text it goes in; nil for clipField
	at   taker     // the field it goes in
	aim  aim       // what had the keyboard once it was asked for
	rest []editkeys.Outcome
	held []any // the keys, their releases, the pastes and what was done ByHand since
}

// notWaiting is the clipWait after the n-th read.
func notWaiting(n int) clipWait {
	return clipWait{
		n: n, on: false, to: clipAfter, tab: nil, at: takerNone,
		aim: aim{set: false, taker: takerNone, at: placeText, tab: nil, doc: nil}, rest: nil, held: nil,
	}
}

// aim is where what is typed goes.
type aim struct {
	set   bool
	taker taker
	at    keyHolder
	tab   *desk.Tab
	doc   *buffer.Doc // a tab can show another file
}

// aim is where what is typed goes now.
func (a *State) aim() aim {
	return aim{set: true, taker: a.taker(), at: a.keysAt(), tab: a.desk.Side(), doc: sideDoc(&a.desk)}
}

// ByHand is Apply for what the person does with the pointer, or has the App of a field do:
// while the clipboard is read it waits its turn among the keys.
func (a *State) ByHand(fn func() []event.Effect) []event.Effect {
	if a.clip.hold(fn) {
		return nil
	}
	return a.Apply(fn)
}

// StopWaiting does what waits for the clipboard without it: the editor may end.
func (a *State) StopWaiting() []event.Effect {
	var effs []event.Effect
	for a.clip.on { // what waited can read it again
		effs = append(effs, a.Update(event.ClipboardRead{N: a.clip.n, Text: "", Err: event.NoClipboardError{}})...)
	}
	return effs
}

// hold keeps in for after the paste. It reports false when none is waited for.
func (w *clipWait) hold(in any) bool {
	if w.on {
		w.held = append(w.held, in)
	}
	return w.on
}

// read asks for the text of the clipboard, which goes to the place to: in t, or in the field at.
func (x Pasting) read(to clipTarget, t *desk.Tab, at taker) []event.Effect {
	x.wait.n++
	x.wait.on, x.wait.to, x.wait.tab, x.wait.at = true, to, t, at
	x.wait.aim.set = false // when the round is over: what asks can still close, as the command line does
	x.system.ReadClipboard(x.wait.n)
	late := event.ClipboardRead{N: x.wait.n, Text: "", Err: event.NoClipboardError{}}
	return []event.Effect{event.StartTimer{After: clipTimeout, Fire: late}}
}

// beside is Space p / Space P: paste the system clipboard after or
// before the selection.
func (x Pasting) beside(to clipTarget) []event.Effect {
	t := x.desk.Editable()
	if t == nil {
		return nil
	}
	return x.read(to, t, takerNone)
}

// text is the text that ev pastes. When the clipboard cannot be read it says so, and
// Ctrl+V pastes the register of the modal editing.
func (x Pasting) text(ev event.ClipboardRead, to clipTarget) string {
	switch {
	case errors.Is(ev.Err, event.NoClipboardError{}):
		x.status.Fail(msg.Err(dict.Dict.ClipboardUnreadable))
	case ev.Err != nil:
		x.status.Fail(ev.Err)
	case ev.Text == "":
		x.status.Info(msg.T(dict.Dict.ClipboardEmpty))
		return ""
	default:
		return ev.Text
	}
	if to == clipCursor || to == clipField {
		return x.keys.Register()
	}
	return ""
}

// isClipKey reports whether in pastes the clipboard in a field.
func isClipKey(in keys.Key) bool { return in.String() == "ctrl+v" }

// clipboardRead pastes the text of ev where it was asked for, unless that is gone by now,
// and then does what waited for it, each as a message of its own.
func (a *State) clipboardRead(ev event.ClipboardRead) []event.Effect {
	if !a.clip.on || ev.N != a.clip.n {
		return nil // it was given up
	}
	was := a.clip
	a.clip = notWaiting(was.n)
	if was.aim.set && was.aim != a.aim() {
		a.status.Info(msg.T(dict.Dict.PasteDropped))
		return a.replay(slices.DeleteFunc(was.held, func(in any) bool {
			_, released := in.(event.KeyReleased) // of a key that was pressed before
			return !released
		}))
	}
	var effs []event.Effect
	if text := a.Pasting().text(ev, was.to); text != "" {
		effs = a.pasteClipboard(was, text)
	}
	if len(was.rest) > 0 {
		effs = append(effs, a.edited(was.tab, was.rest)...)
	}
	if len(was.held) == 0 {
		return effs
	}
	return append(a.round(effs), a.replay(was.held)...)
}

// replay does what waited for the clipboard. One that reads it again holds the others.
func (a *State) replay(held []any) []event.Effect {
	var effs []event.Effect
	for _, in := range held {
		if fn, ok := in.(func() []event.Effect); ok {
			effs = append(effs, a.ByHand(fn)...)
		} else {
			effs = append(effs, a.Update(in)...)
		}
	}
	return effs
}

// pasteClipboard puts text where w says.
func (a *State) pasteClipboard(w clipWait, text string) []event.Effect {
	switch w.to {
	case clipField:
		if a.taker() != w.at {
			return nil
		}
		effs, _ := a.pasteTo(w.at, keys.Paste{Content: text})
		return effs
	case clipAfter, clipBefore:
		if a.desk.Editable() == w.tab {
			return a.edited(w.tab, editkeys.Put(w.tab.Buf, text, w.to == clipAfter))
		}
	case clipCursor:
		if a.desk.Editable() == w.tab {
			w.tab.Buf.InsertBlock(text)
		}
	}
	return nil
}
