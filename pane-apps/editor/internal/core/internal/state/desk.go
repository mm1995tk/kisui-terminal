package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
)

// The desk (internal/core/internal/desk) in the editor: which text a key acts on, and the
// operations on its files and panes.

// onSide handles a key or a paste with handle, which is given the tab it acts
// on (nil: no tab is open): the side of the diff that the cursor is on.
func (a *State) onSide(handle func(t *desk.Tab) []event.Effect) []event.Effect {
	var effs []event.Effect
	a.desk.OnSide(max(0, a.regions.Sizes().EditRows), func(t *desk.Tab) { effs = handle(t) })
	return effs
}

// ---- the operations ----

// deskOperations is the operations on the files that are open and the panes that show them.
var deskOperations = operations{
	"file_picker":             func(a *State) []event.Effect { return a.pal.Show(a.root, "") },
	"command_palette":         func(a *State) []event.Effect { return a.pal.Show(a.root, ">") },
	"buffer_picker":           func(a *State) []event.Effect { return a.BufferPicker().Pick() },
	"new_file":                func(a *State) []event.Effect { return a.Tree().NewFile() },
	"save_as":                 func(a *State) []event.Effect { return a.saves().SaveAs() },
	"quit_editor":             func(a *State) []event.Effect { return a.Leaving().Quit() },
	"restart_editor":          func(a *State) []event.Effect { return a.Restarting().Restart() },
	"jump_backward":           quiet(func(a *State) { a.files().Jump(a.desk.Cur(), -1, a.texts().Hang) }),
	"jump_forward":            quiet(func(a *State) { a.files().Jump(a.desk.Cur(), 1, a.texts().Hang) }),
	"goto_last_accessed_file": quiet(func(a *State) { a.files().Did(a.desk.ShowLast(a.desk.Cur())) }),
	"jump_view_left":          quiet(func(a *State) { a.TwoPanes().Focus(0) }),
	"jump_view_right":         quiet(func(a *State) { a.TwoPanes().Focus(1) }),
	"rotate_view":             quiet(func(a *State) { a.TwoPanes().FocusOther() }),
	"wclose":                  quiet(func(a *State) { a.files().Did(a.desk.Unsplit(false)) }),
}
