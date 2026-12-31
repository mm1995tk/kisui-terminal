package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"

// outside is what a State reaches outside itself. The rest of State is what the
// editor knows: values that say what is shown.
type outside struct {
	ui  event.Port // the UI's side of what the editor cannot do itself (New)
	app FieldHost  // the App a field is in; nil = not a field (field.go)
}

// SetPort sets the Port of a core made by hand: a test helper (New takes the Port already). A nil
// Port is one that does nothing.
func (a *State) SetPort(p event.Port) { a.out.ui = event.PortOrNop(p) }
