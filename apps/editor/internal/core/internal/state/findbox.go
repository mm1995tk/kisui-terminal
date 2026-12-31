package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// The find box (internal/core/internal/feature/find) in the editor: the keys it takes, what
// the editor does about what happened in it, and the matches in the text.

// FindBox searches the text that the cursor is in with the find box.
type FindBox struct {
	Box    *find.Box
	Desk   *desk.State
	Keys   *editkeys.State // n and N go on with what was looked for
	Stage  stage.Stage
	Status *statusline.State
	Texts  scene.Texts
}

// FindBox is the find box with the text it searches.
func (a *State) FindBox() FindBox {
	return FindBox{Box: &a.find, Desk: &a.desk, Keys: &a.editKeys, Stage: a.stage(), Status: &a.status, Texts: a.texts()}
}

// Open opens the find box on the text of t, to search towards its end, or with
// backward towards its start. In insert mode the selected text is in it.
func (x FindBox) Open(t *desk.Tab, backward bool) {
	if !t.IsText() {
		return
	}
	x.Stage.Focus(regions.FocusEditor)
	text := ""
	if s, e, ok := t.Buf.Selection(); ok && s.Row == e.Row && x.Keys.Mode() == editkeys.Insert {
		text = t.Buf.SelectedText()
	}
	x.Box.Show(t.Buf, text, backward, x.Keys.Search())
}

// takesKeys reports whether the find box has the keys.
func (x FindBox) takesKeys() bool {
	return x.Box.Open() && x.Stage.Regions.Focus() == regions.FocusEditor
}

// tab is the tab whose text the open find box searches: the one that the cursor is
// in, which may be another than the box was opened on, since a file is opened and closed
// without a key or a press too (by another process, by an agent). It is nil when the box
// is closed, and closes it when there is no text for it (an image, no tab). What reads
// the box together with a text gets the text here.
func (x FindBox) tab() *desk.Tab {
	if !x.Box.Open() {
		return nil
	}
	t := x.Desk.Side()
	if !t.IsText() {
		x.Box.Close()
		return nil
	}
	x.Box.On(t.Buf)
	return t
}

// Take takes a key or a paste while the find box has the keys: a key of its table
// (find.Keys), or what is typed into it. in is as a one-line field takes it (Pasting.field).
func (x FindBox) Take(in keys.Event) {
	t := x.tab()
	if t == nil {
		return
	}
	if k, ok := in.(keys.Key); ok && x.run(t, k.String()) {
		return
	}
	x.did(t, x.Box.Type(in))
}

// run runs a key of the table of the find box, which searches t. handled is false when the
// key is not in it.
func (x FindBox) run(t *desk.Tab, key string) (handled bool) {
	outs, handled := find.Keys.Run(x.Box, key)
	x.did(t, outs)
	return handled
}

// did does what the outcomes of the find box, which searches t, ask of the editor.
func (x FindBox) did(t *desk.Tab, outcomes []find.Outcome) {
	for _, o := range outcomes {
		switch o := o.(type) {
		case find.Reached:
			x.Keys.Reach(t.Buf, o.Hit)
			x.Desk.ShowMatch(t, o.Hit.Row, underBox, x.Texts.Sight(t.File()))
		case find.Decided:
			x.Desk.MarkJumpFrom(t, o.From)
			x.Keys.SearchFor(o.Search, o.Backward)
			x.Status.About(t.Buf.Doc, x.Keys.Found(t.Buf).Msg)
		}
	}
}

// underBox is the rows at the top of the text that a UI may have the find box over, in
// a narrow pane too.
const underBox = 9

// Leave closes the find box because the person goes on elsewhere: a press outside
// it does what Enter does.
func (x FindBox) Leave() {
	if t := x.tab(); t != nil {
		x.did(t, x.Box.Leave())
	}
}

// ---- the box ----

// The places of the lists of the find box among the lists of its body.
const (
	findTogglesAt = iota
	findEndsAt
	findMovesAt
)

// lists is the keys of the find box, from its table, as it shows them: the
// conditions, those that close it, and those that go from match to match.
func (x FindBox) lists() [3][]shape.KeyItem {
	var out [3][]shape.KeyItem
	for _, it := range placeKeys[regions.AreaFind].list(find.Keys.Items(x.Box)) {
		switch it.Key {
		case "up", "down":
			out[findMovesAt] = append(out[findMovesAt], it)
		case "enter", "esc":
			out[findEndsAt] = append(out[findEndsAt], it)
		default:
			out[findTogglesAt] = append(out[findTogglesAt], it)
		}
	}
	return out
}

// press is a press on the item row of the list at list of the find box.
func (x FindBox) press(list, row int) {
	lists := x.lists()
	if !x.Box.Open() || list < 0 || list >= len(lists) || row < 0 || row >= len(lists[list]) {
		return
	}
	x.Stage.Focus(regions.FocusEditor)
	x.Desk.OnSide(max(0, x.Texts.Sizes.EditRows), func(*desk.Tab) {
		if t := x.tab(); t != nil {
			x.run(t, lists[list][row].Key)
		}
	})
}

// shown is what the find box is drawn from.
func (x FindBox) shown() shape.FindIn {
	lists := x.lists()
	return shape.FindIn{
		Box: x.Box, Text: x.Desk.Side().Buf, Ends: lists[findEndsAt], Moves: lists[findMovesAt],
		Toggles: toggleKeys(regions.AreaFind, x.Box.Case(), x.Box.Word(), x.Box.Regex()),
	}
}
