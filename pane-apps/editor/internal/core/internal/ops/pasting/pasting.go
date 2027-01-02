package pasting

import (
	"errors"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Pasting puts a text that is pasted, or the one on the clipboard, in a text or a field.
type Pasting struct {
	desk   *desk.State
	keys   *editkeys.State // the mode, and the register
	status *statusline.State
	system event.SystemPort // has the clipboard
	wait   *Wait
}

// NewPasting is what pastes in the texts of desk.
func NewPasting(
	desk *desk.State, keys *editkeys.State, status *statusline.State, system event.SystemPort, wait *Wait,
) Pasting {
	return Pasting{desk: desk, keys: keys, status: status, system: system, wait: wait}
}

// Typed takes a paste while the editor has the keys: it goes to the
// text of t in insert mode. It gives back what is left to do in t.
func (x Pasting) Typed(t *desk.Tab, in keys.Paste) []editkeys.Outcome {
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

// timeout is how long the answer to a ReadClipboard is waited for.
const timeout = 5 * time.Second

// Beside is Space p (to After) / Space P (to Before): paste the system clipboard after or
// before the selection.
func (x Pasting) Beside(to Target) []event.Effect {
	t := x.desk.Editable()
	if t == nil {
		return nil
	}
	return x.read(to, t, route.TakerNone)
}

// AtCursor is Ctrl+V in insert mode: paste the system clipboard at the cursor of t.
func (x Pasting) AtCursor(t *desk.Tab) []event.Effect { return x.read(cursor, t, route.TakerNone) }

// InField is Ctrl+V in a field: paste the system clipboard in the field of at, which takes
// every key.
func (x Pasting) InField(at route.Taker) []event.Effect { return x.read(Field, nil, at) }

// read asks for the text of the clipboard, which goes to the place to: in t, or in the field at.
func (x Pasting) read(to Target, t *desk.Tab, at route.Taker) []event.Effect {
	n := x.wait.begin(to, t, at)
	x.system.ReadClipboard(n)
	late := event.ClipboardRead{N: n, Text: "", Err: event.NoClipboardError{}}
	return []event.Effect{event.StartTimer{After: timeout, Fire: late}}
}

// Text is the text that ev pastes. When the clipboard cannot be read it says so, and
// Ctrl+V pastes the register of the modal editing.
func (x Pasting) Text(ev event.ClipboardRead, to Target) string {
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
	if to == cursor || to == Field {
		return x.keys.Register()
	}
	return ""
}

// Put puts text where w asked for it, unless another text is edited by now. It gives back
// what is left to do in the text of w. The field of a w that goes in one takes its text
// itself.
func (x Pasting) Put(w Waited, text string) []editkeys.Outcome {
	if w.To == Field || x.desk.Editable() != w.Tab {
		return nil
	}
	if w.To == cursor {
		w.Tab.Buf.InsertBlock(text)
		return nil
	}
	return editkeys.Put(w.Tab.Buf, text, w.To == After)
}
