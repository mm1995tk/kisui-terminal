package state

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/pasting"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// HandlePaste sends a bracketed paste to whatever has the keyboard, the same
// way HandleKey routes keys. Overlays that take no text ignore it.
func (a *State) HandlePaste(in keys.Paste) []event.Effect {
	to := a.route().Taker()
	if to == route.TakerLeaving || to == route.TakerTrust {
		return nil // nothing happens until the question is answered, and the status line stays
	}
	a.status.Clear()
	if effs, handled := a.pasteTo(to, in); handled {
		return effs
	}
	switch a.route().At() {
	case route.PlaceTerminal:
		s := strings.ReplaceAll(strings.ReplaceAll(in.Content, "\r\n", "\r"), "\n", "\r")
		a.out.ui.TermPaste(s)
		return nil
	case route.PlaceCard, route.PlaceTree, route.PlaceChanges:
		return nil // no text to put it in
	case route.PlaceText:
		// after the switch
	}
	return a.onSide(func(t *desk.Tab) []event.Effect { return a.edited(t, a.Pasting().Typed(t, in)) })
}

// ByHand is Apply for what the person does with the pointer, or has the App of a field do:
// while the clipboard is read it waits its turn among the keys.
func (a *State) ByHand(fn func() []event.Effect) []event.Effect {
	if a.clip.Hold(fn) {
		return nil
	}
	return a.Apply(fn)
}

// StopWaiting gives the paste up, and does what waited for it: the editor may end. Nothing
// is pasted, not even what stands in for a clipboard that cannot be read, and no file is
// written: the person who pressed the keys to save has not seen the text without the paste.
func (a *State) StopWaiting() []event.Effect {
	var effs []event.Effect
	a.desk.WithoutSaving(func() {
		for a.clip.On() { // what waited can read it again
			effs = append(effs, a.Apply(func() []event.Effect {
				was, _ := a.clip.End(a.clip.Reads(), a.route().Aim())
				return a.pasted(was, "")
			})...)
		}
	})
	return effs
}

// clipboardRead pastes the text of ev where it was asked for, unless that is gone by now,
// and then does what waited for it.
func (a *State) clipboardRead(ev event.ClipboardRead) []event.Effect {
	was, ok := a.clip.End(ev.N, a.route().Aim())
	if !ok {
		return nil
	}
	if was.Dropped {
		a.status.Info(msg.T(dict.Dict.PasteDropped))
		return a.replay(was.Held)
	}
	text := a.Pasting().Text(ev, was.To)
	said, bad := a.status.Msg(), a.status.Bad()
	effs := a.pasted(was, text)
	if (ev.Err != nil || ev.Text == "") && a.status.Msg().String() == "" {
		a.status.Say(said, bad) // the keys were pressed before it was told, and cleared it
	}
	return effs
}

// pasted puts text where was asked for it, if there is any, and then does what waited for
// it, each as a message of its own.
func (a *State) pasted(was pasting.Waited, text string) []event.Effect {
	var effs []event.Effect
	if text != "" {
		effs = a.pasteClipboard(was, text)
	}
	if len(was.Rest) > 0 {
		effs = append(effs, a.edited(was.Tab, was.Rest)...)
	}
	if len(was.Held) == 0 {
		return effs
	}
	return append(a.round(effs), a.replay(was.Held)...)
}

// pasteClipboard puts text where w asked for it.
func (a *State) pasteClipboard(w pasting.Waited, text string) []event.Effect {
	if w.To != pasting.Field {
		return a.edited(w.Tab, a.Pasting().Put(w, text))
	}
	if a.route().Taker() != w.At {
		return nil
	}
	effs, _ := a.pasteTo(w.At, keys.Paste{Content: text})
	return effs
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
