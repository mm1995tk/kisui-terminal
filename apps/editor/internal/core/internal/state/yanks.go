package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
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
	copy Copies // has the history and the register
	desk *desk.State
	pal  *Palette
}

// YankPicker is the list of the history of yanks.
func (a *State) YankPicker() YankPicker {
	return YankPicker{copy: a.Copies(), desk: &a.desk, pal: a.pal}
}

// pick is Space r: pick a text of the history, to paste or copy it.
func (x YankPicker) pick() []event.Effect {
	shown := yanks.NewList(x.copy.yanks)
	list := shown.All()
	if len(list) == 0 {
		x.copy.status.Info(msg.T(dict.Dict.YankNone))
		return nil
	}
	items := make([]palette.Item, len(list))
	for i, y := range list {
		items[i] = x.item(y)
	}
	effs := x.pal.Pick(msg.T(dict.Dict.YankTitle), items, nil)
	x.pal.PickAlsoWith("shift+enter", "ctrl+y")
	x.pal.yanks = shown
	return effs
}

// item is the row of y: its first line, how many more it has, where it is
// from and when it was yanked.
func (x YankPicker) item(y yanks.Yank) palette.Item {
	first, more := y.First()
	when := msg.Ago(y.At)
	detail, path, others := when, "", ""
	if y.Path != "" {
		path = cells.Visible(paths.RelTo(x.copy.root, y.Path))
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
		x.copy.only(y.Text)
		x.copy.status.Info(msg.T(dict.Dict.EditingCopied))
		return nil, nil
	}
	x.copy.keys.Keep(y.Text)
	t := x.desk.Editable()
	if t == nil {
		return nil, nil
	}
	return t, editkeys.Put(t.Buf, y.Text, key == "enter")
}

// fitYanks makes the text under the list that of the selected row, and as high
// as a screen of screenH rows has room for.
func (p *Palette) fitYanks(screenH int) {
	if p.yanks == nil {
		return
	}
	_, items, _ := p.InView()
	const around = 8 // the rows of the palette besides the two, and those above it
	p.yanks.Fit(p.Selected(), screenH-len(items)-around)
}
