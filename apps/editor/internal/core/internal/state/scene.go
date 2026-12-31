package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// scene.go gives each part of the screen (package scene) what it is drawn from, as it is at
// the moment it is asked for.

// texts is where things are in the texts that the panes show.
func (a *State) texts() scene.Texts {
	return scene.Texts{Desk: &a.desk, Link: &a.link, Sizes: a.regions.Sizes()}
}

// DiffOf is the diff view that t shows, nil when it shows none. DiffFor brings it up to date.
func (a *State) DiffOf(t *desk.Tab) *desk.DiffView { return a.texts().DiffOf(t) }

// CursorAt is where the cursor is in the texts that the pane of t shows.
func (a *State) CursorAt(t *desk.Tab) view.AtText { return a.texts().Cursor(t) }

// PlaceOf is where the character at p is in the text of t, or when base is set,
// where the character at p of the base is in the text beside it.
func (a *State) PlaceOf(t *desk.Tab, base bool, p buffer.Pos) view.AtText {
	if base {
		return a.texts().AtBase(t, p)
	}
	return a.texts().At(t, p)
}
