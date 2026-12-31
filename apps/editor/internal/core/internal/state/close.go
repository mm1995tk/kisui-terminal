package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/saving"

// Closing is what closes the tabs.
func (a *State) Closing() saving.Closing {
	return saving.NewClosing(&a.desk, a.files(), &a.ask, a.Leaving(), a.root, a.single)
}
