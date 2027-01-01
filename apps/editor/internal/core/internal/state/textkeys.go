package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/route"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// HoldCtrl says that Ctrl has been held for a while with no other key, or that it was
// let go. Insert mode then shows the keys that go with it. Only a UI that sees Ctrl
// itself says so, which a terminal does not report.
func (a *State) HoldCtrl(on bool) { a.ctrlHeld = on }

// textKeys is which of the keys that act on the text of the editor work now.
type textKeys struct {
	desk     *desk.State
	keys     *editkeys.State
	focus    regions.Focus
	taker    route.Taker // what takes the keys before the text
	ctrlHeld bool        // Ctrl has been held for a while (HoldCtrl)
	field    bool        // the text is that of a field
}

// textKeys is what the keys that act on the text can do.
func (a *State) textKeys() textKeys {
	return textKeys{
		desk: &a.desk, keys: &a.editKeys, focus: a.regions.Focus(), taker: a.route().Taker(), ctrlHeld: a.ctrlHeld, field: a.embedded != nil,
	}
}

// typedInto is the buffer that a key types text into, or nil: the keys are not
// the editor's, or it is not in insert mode.
func (x textKeys) typedInto() *buffer.Buffer {
	if t := x.desk.CurText(); t != nil && x.focus == regions.FocusEditor && x.keys.Mode() == editkeys.Insert {
		return t.Buf
	}
	return nil
}

// wantsReleases reports whether Ctrl+D / Ctrl+U would scroll now: the Helix
// normal or select mode in the editor, with nothing open that takes the keys. Text is not typed there, so losing IME input to
// key-release reporting does no harm.
func (x textKeys) wantsReleases() bool {
	return x.keys.Mode() != editkeys.Insert && x.focus == regions.FocusEditor && x.desk.CurText() != nil && x.taker == route.TakerNone
}

// ctrlGuide is the guide of the keys that go with Ctrl in insert mode. ok is false when it
// is not shown.
func (x textKeys) ctrlGuide() (title msg.Msg, items []shape.KeyItem, ok bool) {
	t := x.desk.CurText()
	if !x.ctrlHeld || x.keys.Mode() != editkeys.Insert || t == nil || x.desk.FullPreview(t) ||
		x.focus != regions.FocusEditor || x.taker != route.TakerNone {
		return msg.S(""), nil, false
	}
	for _, k := range x.keys.CtrlKeys() {
		if k.Name == "S" && x.field { // a field has nothing to save
			continue
		}
		items = append(items, shape.KeyItem{Key: k.Name, Label: k.Label, Group: false})
	}
	return msg.T(dict.Dict.KeyInsertTitle), items, true
}
