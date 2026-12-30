package state

import (
	"path/filepath"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The history of yanks (internal/core/internal/feature/yanks) in the editor: Space r
// lists it in the palette, with the whole text of the selected row under the
// list.

// keepYank adds text, which is from at on in t, to the history. t is nil for a
// text that is not from a file.
func (a *State) keepYank(t *desk.Tab, text string, at buffer.Pos) {
	path, line := "", 0
	if t.IsText() && t.Buf.Path != "" {
		path, line = t.Buf.Path, at.Row+1
	}
	a.yanks.Add(yanks.Yank{Text: text, Path: path, Line: line, At: time.Now()})
}

// yankPicker is Space r: pick a text of the history, to paste or copy it.
func (a *State) yankPicker() []Effect {
	shown := yanks.NewList(&a.yanks)
	list := shown.All()
	if len(list) == 0 {
		a.status.Info(msg.T(dict.Dict.YankNone))
		return nil
	}
	items := make([]palette.Item, len(list))
	for i, y := range list {
		items[i] = a.yankItem(y)
	}
	effs := a.pal.Pick(msg.T(dict.Dict.YankTitle), items, nil)
	a.pal.PickAlsoWith("shift+enter", "ctrl+y")
	a.pal.yanks = shown
	return effs
}

// yankItem is the row of y: its first line, how many more it has, where it is
// from and when it was yanked.
func (a *State) yankItem(y yanks.Yank) palette.Item {
	first, more := y.First()
	when := msg.Ago(y.At)
	detail, path, others := when, "", ""
	if y.Path != "" {
		path = cells.Visible(a.Rel(y.Path))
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

// pickYank does what key does with y. y becomes what "p" pastes too, and the
// history stays as it is.
func (a *State) pickYank(y yanks.Yank, key string) []Effect {
	if key == "ctrl+y" {
		a.copyOnly(y.Text)
		a.status.Info(msg.T(dict.Dict.EditingCopied))
		return nil
	}
	a.editKeys.Keep(y.Text)
	t := a.desk.Editable()
	if t == nil {
		return nil
	}
	return a.edited(t, editkeys.Put(t.Buf, y.Text, key == "enter"))
}

// fitYanks makes the text under the list that of the selected row, and as high
// as the screen has room for.
func (a *State) fitYanks() {
	if a.pal.yanks == nil {
		return
	}
	_, items, _ := a.pal.InView()
	const around = 8 // the rows of the palette besides the two, and those above it
	a.pal.yanks.Fit(a.pal.Selected(), a.regions.Sizes().ScreenH-len(items)-around)
}
