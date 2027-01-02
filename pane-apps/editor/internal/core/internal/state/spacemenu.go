package state

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/spacemenu"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// SpaceMenu is the menu of Space (internal/core/internal/feature/spacemenu) in the editor:
// which of its rows can be used now, and its guide. What runs them is State.operate.
type SpaceMenu struct {
	keys    *editkeys.State // which level of the menu waits for a key
	palette *ops.Palette    // hides the guide while it is open, and so does Line
	line    *cmdline.State
	now     spacemenu.Now // what the menu has to know of the editor
}

// SpaceMenu is the menu of Space as the editor is now.
func (a *State) SpaceMenu() SpaceMenu {
	t := a.desk.Cur()
	text := t != nil && t.Kind() == desk.TabText
	return SpaceMenu{
		keys:    &a.editKeys,
		palette: a.pal,
		line:    &a.cmd,
		now: spacemenu.Now{
			Single:      a.single,
			Field:       a.embedded != nil,
			Text:        text,
			FullPreview: text && a.desk.FullPreview(t),
			Diff:        a.desk.Diff().On(),
			PullRequest: a.desk.Diff().PrShown(),
			Restarts:    a.restarts,
		},
	}
}

// allows reports whether key may be pressed over the full-width Markdown preview
// while the menu waits for it.
func (m SpaceMenu) allows(key string) bool {
	return key == "esc" || spacemenu.Press(m.keys.SpaceGroup(), key, m.now) != nil
}

// press takes key on the level of the menu that waits for it, and leaves the menu; a
// group waits for the next key. It gives the row to run, or nil when there is none.
func (m SpaceMenu) press(key string) *spacemenu.Node {
	n := spacemenu.Press(m.keys.SpaceGroup(), key, m.now)
	m.keys.LeaveSpace()
	if n != nil && n.Rows != nil {
		m.keys.EnterSpace(n.Key)
		return nil
	}
	return n
}

// Guide is the guide of the level of the menu waiting for a key: its heading and the
// rows usable now. ok is false when no level is waiting.
func (m SpaceMenu) Guide() (title msg.Msg, items []shape.KeyItem, ok bool) {
	if !m.keys.InSpaceTree() || m.palette.Open() || m.line.IsOpen() {
		return msg.S(""), nil, false
	}
	rows, in := spacemenu.Level(m.keys.SpaceGroup())
	title = msg.S(" Space")
	if in != nil {
		title = msg.T(in.Title)
	}
	for i := range rows {
		if n := &rows[i]; n.Usable(m.now) {
			items = append(items, shape.KeyItem{Key: n.Key, Label: n.Label, Group: n.Rows != nil})
		}
	}
	return title, items, true
}

// boundLeaf runs the command name of the menu for a key bound to it, under the conditions
// that the menu has for it.
func (a *State) boundLeaf(name string) []event.Effect {
	if !spacemenu.CanRun(name, a.SpaceMenu().now) {
		return nil
	}
	return a.operate(name, "")
}

// spaceKey runs key on the level of the menu that waits for it. What it runs acts on the
// file (Cur), also with the cursor on the left side of a diff, except that what edits at
// the cursor is refused there (desk.State.Editable).
func (a *State) spaceKey(key string) []event.Effect {
	if n := a.SpaceMenu().press(key); n != nil {
		return a.operate(n.Cmd, n.Ex)
	}
	return nil
}

// SpaceMode runs Space and then keys in a, as if they were pressed one after
// another, for the tests: SpaceMode(a, "g", "p") is Space g p.
func SpaceMode(a *State, keys ...string) []event.Effect {
	a.editKeys.EnterSpace("")
	var out []event.Effect
	for _, k := range keys {
		out = append(out, a.spaceKey(k)...)
	}
	return out
}

// KeyTableLabels is every label and heading in the Space tree and the tables of
// the places, for a test of them.
func KeyTableLabels() []dict.Sentence {
	var out []dict.Sentence
	var walk func(rows []spacemenu.Node)
	walk = func(rows []spacemenu.Node) {
		for _, n := range rows {
			out = append(out, n.Label)
			if n.Rows != nil {
				out = append(out, n.Title)
				walk(n.Rows)
			}
		}
	}
	walk(spacemenu.Tree)
	out = append(out, dict.Dict.KeyInsertTitle)
	for _, k := range editkeys.AllCtrlKeys() {
		out = append(out, k.Label)
	}
	for _, ar := range regions.Areas() {
		p := placeKeys[ar]
		out = append(out, p.title)
		for _, it := range p.list(slices.Clone(p.rows)) {
			out = append(out, it.Label)
		}
	}
	for _, it := range slices.Concat(search.Keys.All(), find.Keys.All()) {
		out = append(out, it.Label)
	}
	return out
}
