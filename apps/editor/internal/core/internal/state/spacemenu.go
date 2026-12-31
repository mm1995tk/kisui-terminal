package state

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/spacemenu"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The menu of Space (internal/core/internal/feature/spacemenu) in the editor: what it is
// told of what the editor is at, and what runs its rows.

// menuNow is what the menu has to know of the editor.
func (a *State) menuNow() spacemenu.Now {
	t := a.desk.Cur()
	text := t != nil && t.Kind() == desk.TabText
	return spacemenu.Now{
		Single:      a.single,
		Field:       a.embedded != nil,
		Text:        text,
		FullPreview: text && a.desk.FullPreview(t),
		Diff:        a.desk.Diff().On(),
		PullRequest: a.desk.Diff().PrShown(),
		Restarts:    a.restarts,
	}
}

// boundLeaf runs the command name of the menu for a key bound to it, under the conditions
// that the menu has for it.
func (a *State) boundLeaf(name string) []Effect {
	if !spacemenu.CanRun(name, a.menuNow()) {
		return nil
	}
	return a.operate(name, "")
}

// spaceKey runs key on the level of the menu that waits for it, and leaves the menu; a
// group waits for the next key. What it runs acts on the file (Cur), also with the cursor on
// the left side of a diff, except that what edits at the cursor is refused there
// (desk.State.Editable).
func (a *State) spaceKey(key string) []Effect {
	n := spacemenu.Press(a.editKeys.SpaceGroup(), key, a.menuNow())
	a.editKeys.LeaveSpace()
	switch {
	case n == nil:
		return nil
	case n.Rows != nil:
		a.editKeys.EnterSpace(n.Key)
		return nil
	}
	return a.operate(n.Cmd, n.Ex)
}

// spaceKeyAllowed reports whether key may be pressed over the full-width Markdown preview
// while the menu waits for it.
func (a *State) spaceKeyAllowed(key string) bool {
	return key == "esc" || spacemenu.Press(a.editKeys.SpaceGroup(), key, a.menuNow()) != nil
}

// SpaceMode runs Space and then keys, as if they were pressed one after
// another: SpaceMode("g", "p") is Space g p.
func (a *State) SpaceMode(keys ...string) []Effect {
	a.editKeys.EnterSpace("")
	var out []Effect
	for _, k := range keys {
		out = append(out, a.spaceKey(k)...)
	}
	return out
}

// SpaceMenu is the guide of the level of the menu waiting for a key: its heading and the
// rows usable now. ok is false when no level is waiting.
func (a *State) SpaceMenu() (title msg.Msg, items []shape.KeyItem, ok bool) {
	if !a.editKeys.InSpaceTree() || a.pal.Open() || a.cmd.IsOpen() {
		return msg.S(""), nil, false
	}
	rows, in := spacemenu.Level(a.editKeys.SpaceGroup())
	title = msg.S(" Space")
	if in != nil {
		title = msg.T(in.Title)
	}
	now := a.menuNow()
	for i := range rows {
		if n := &rows[i]; n.Usable(now) {
			items = append(items, shape.KeyItem{Key: n.Key, Label: n.Label, Group: n.Rows != nil})
		}
	}
	return title, items, true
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
		if p.title != nil {
			out = append(out, p.title)
		}
		for _, it := range p.list(slices.Clone(p.rows)) {
			out = append(out, it.Label)
		}
	}
	return out
}
