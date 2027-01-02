package scene

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// TextKeys is which of the keys that act on the text of the editor work now.
type TextKeys struct {
	Desk     *desk.State
	Keys     *editkeys.State
	Focus    regions.Focus
	Taker    route.Taker // what takes the keys before the text
	CtrlHeld bool        // Ctrl has been held for a while (State.HoldCtrl)
	Field    bool        // the text is that of a field
}

// TypedInto is the buffer that a key types text into, or nil: the keys are not
// the editor's, or it is not in insert mode.
func (x TextKeys) TypedInto() *buffer.Buffer {
	if t := x.Desk.CurText(); t != nil && x.Focus == regions.FocusEditor && x.Keys.Mode() == editkeys.Insert {
		return t.Buf
	}
	return nil
}

// WantsReleases reports whether Ctrl+D / Ctrl+U would scroll now: the Helix
// normal or select mode in the editor, with nothing open that takes the keys. Text is not typed there, so losing IME input to
// key-release reporting does no harm.
func (x TextKeys) WantsReleases() bool {
	return x.Keys.Mode() != editkeys.Insert && x.Focus == regions.FocusEditor && x.Desk.CurText() != nil && x.Taker == route.TakerNone
}

// CtrlGuide is the guide of the keys that go with Ctrl in insert mode. ok is false when it
// is not shown.
func (x TextKeys) CtrlGuide() (title msg.Msg, items []shape.KeyItem, ok bool) {
	t := x.Desk.CurText()
	if !x.CtrlHeld || x.Keys.Mode() != editkeys.Insert || t == nil || x.Desk.FullPreview(t) ||
		x.Focus != regions.FocusEditor || x.Taker != route.TakerNone {
		return msg.S(""), nil, false
	}
	for _, k := range x.Keys.CtrlKeys() {
		if k.Name == "S" && x.Field { // a field has nothing to save
			continue
		}
		items = append(items, shape.KeyItem{Key: k.Name, Label: k.Label, Group: false})
	}
	return msg.T(dict.Dict.KeyInsertTitle), items, true
}
