package state

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/clipboard"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// HandlePaste sends a bracketed paste to whatever has the keyboard, the same
// way HandleKey routes keys. Overlays that take no text ignore it.
func (a *State) HandlePaste(in keys.Paste) []Effect {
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
	return a.onSide(func(t *desk.Tab) []Effect { return a.edited(t, a.Pasting().typed(t, in)) })
}

// Pasting puts a text that is pasted, or the one on the clipboard, in a text or a field.
type Pasting struct {
	Desk   *desk.State
	Keys   *editkeys.State // the mode, and the register
	Status *statusline.State
}

// Pasting is what pastes.
func (a *State) Pasting() Pasting {
	return Pasting{Desk: &a.desk, Keys: &a.editKeys, Status: &a.status}
}

// typed takes a paste while the editor has the keys: it goes to the
// text of t in insert mode. It gives back what is left to do in t.
func (x Pasting) typed(t *desk.Tab, in keys.Paste) []editkeys.Outcome {
	if !t.IsText() {
		return nil
	}
	if t.Buf.Refuse() || x.Keys.Mode() != editkeys.Insert {
		return nil
	}
	if x.Desk.FullPreview(t) {
		x.Status.Info(msg.T(dict.Dict.FullPreview))
		return nil
	}
	return editkeys.Paste(t.Buf, in.Content)
}

// system is Space p / Space P: paste the system clipboard after or
// before the selection. outcomes is what is left to do in on, the text it is pasted in.
func (x Pasting) system(after bool) (on *desk.Tab, outcomes []editkeys.Outcome) {
	t := x.Desk.Editable()
	if t == nil {
		return nil, nil
	}
	if s, ok := clipboard.Read(); ok {
		return t, editkeys.Put(t.Buf, s, after)
	}
	return nil, nil
}

// atCursor puts the text of the clipboard at the cursor of t.
func (x Pasting) atCursor(t *desk.Tab) {
	if s := x.text(); s != "" {
		t.Buf.InsertBlock(s)
	}
}

// field is in as a one-line field takes it: Ctrl+V becomes a paste of the
// clipboard, which the fields do not read.
func (x Pasting) field(in keys.Event) keys.Event {
	if k, ok := in.(keys.Key); ok && k.String() == "ctrl+v" {
		return keys.Paste{Content: x.text()}
	}
	return in
}

// text is the text on the clipboard, or the register of the modal editing
// when the clipboard cannot be read.
func (x Pasting) text() string {
	if s, ok := clipboard.Read(); ok {
		return s
	}
	return x.Keys.Register()
}
