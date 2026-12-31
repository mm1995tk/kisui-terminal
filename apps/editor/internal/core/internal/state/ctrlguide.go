package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// HoldCtrl says that Ctrl has been held for a while with no other key, or that it was
// let go. Insert mode then shows the keys that go with it. Only a UI that sees Ctrl
// itself says so, which a terminal does not report.
func (a *State) HoldCtrl(on bool) { a.ctrlHeld = on }

// ctrlGuide is the guide of the keys that go with Ctrl in insert mode. ok is false when it
// is not shown.
func (a *State) ctrlGuide() (title msg.Msg, items []shape.KeyItem, ok bool) {
	t := a.desk.CurText()
	if !a.ctrlHeld || a.editKeys.Mode() != editkeys.Insert || t == nil || a.desk.FullPreview(t) ||
		a.regions.Focus() != regions.FocusEditor || a.taker() != takerNone {
		return msg.S(""), nil, false
	}
	for _, k := range a.editKeys.CtrlKeys() {
		if k.Name == "S" && a.isField() { // a field has nothing to save
			continue
		}
		items = append(items, shape.KeyItem{Key: k.Name, Label: k.Label, Group: false})
	}
	return msg.T(dict.Dict.KeyInsertTitle), items, true
}
