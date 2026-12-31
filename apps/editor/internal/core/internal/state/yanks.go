package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The history of yanks (internal/core/internal/feature/yanks) in the editor: Space r
// lists it in the palette, with the whole text of the selected row under the
// list.

// YankPicker lists the history of yanks, and copies or pastes the text that is picked.
type YankPicker struct {
	history *yanks.History
	copy    ops.Copies
	keys    *editkeys.State // has the register
	desk    *desk.State
	pal     *ops.Palette
	status  *statusline.State
	root    string // the folder that a path is told from
}

// YankPicker is the list of the history of yanks.
func (a *State) YankPicker() YankPicker {
	return YankPicker{
		history: &a.yanks, copy: a.Copies(), keys: &a.editKeys, desk: &a.desk, pal: a.pal, status: &a.status, root: a.root,
	}
}

// pick is Space r: pick a text of the history, to paste or copy it.
func (x YankPicker) pick() []event.Effect {
	shown := yanks.NewList(x.history)
	list := shown.All()
	if len(list) == 0 {
		x.status.Info(msg.T(dict.Dict.YankNone))
		return nil
	}
	items := make([]palette.Item, len(list))
	for i, y := range list {
		items[i] = x.item(y)
	}
	effs := x.pal.PickYank(msg.T(dict.Dict.YankTitle), items, shown)
	x.pal.PickAlsoWith("shift+enter", "ctrl+y")
	return effs
}

// item is the row of y: its first line, how many more it has, where it is
// from and when it was yanked.
func (x YankPicker) item(y yanks.Yank) palette.Item {
	first, more := y.First()
	when := msg.Ago(y.At)
	detail, path, others := when, "", ""
	if y.Path != "" {
		path = cells.Visible(paths.RelTo(x.root, y.Path))
		detail = msg.Cat(filepath.Base(y.Path), ":", y.Line, "  ", when)
	}
	if more > 0 {
		lines := msg.T1(dict.Dict.YankMore, more)
		if more == 1 {
			lines = msg.T(dict.Dict.YankMoreOne)
		}
		others = shape.Say(lines)
		detail = msg.Cat(lines, "  ", detail)
	}
	about := view.About{
		Path: path, Line: y.Line, Kind: "", Grave: view.GraveNone, Lead: 0, In: others, Keys: false,
		Code: true, When: shape.Say(when),
	}
	return palette.Item{Label: msg.S(shape.ExpandTabs(cutLine(first))), Detail: detail, About: &about}
}

// cutLine is s without what is after its first yanks.MostCols characters.
func cutLine(s string) string {
	n := 0
	for i := range s {
		if n == yanks.MostCols {
			return s[:i]
		}
		n++
	}
	return s
}

// picked does what key does with y. y becomes what "p" pastes too, and the
// history stays as it is. outcomes is what is left to do in on, the text that y is
// pasted in.
func (x YankPicker) picked(y yanks.Yank, key string) (on *desk.Tab, outcomes []editkeys.Outcome) {
	if key == "ctrl+y" {
		x.copy.Only(y.Text)
		x.status.Info(msg.T(dict.Dict.EditingCopied))
		return nil, nil
	}
	x.keys.Keep(y.Text)
	t := x.desk.Editable()
	if t == nil {
		return nil, nil
	}
	return t, editkeys.Put(t.Buf, y.Text, key == "enter")
}
