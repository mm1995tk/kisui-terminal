package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
)

// handleCmdlineKey handles a key of the open line, which acts on the text of t.
func (a *State) handleCmdlineKey(t *desk.Tab, key keys.Key) []event.Effect {
	entered, handled := a.cmd.Key(key.String())
	if !handled {
		a.cmd.Type(key)
	}
	switch entered.Kind {
	case cmdline.GoTo:
		// The editor gets the keys: Go to line may be chosen while the file tree has them.
		if n, ok := entered.Line(); ok && t.IsText() {
			a.files().GoToLine(t, n)
		}
	case cmdline.Select:
		if t.IsText() {
			return a.edited(t, a.editKeys.SelectMatches(t.Buf, entered.Text))
		}
	case cmdline.None:
		// the line is typed in, or closed
	}
	return nil
}
