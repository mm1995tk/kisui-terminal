package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/saving"

// Leaving is what ends the program.
func (a *State) Leaving() saving.Leaving {
	return saving.NewLeaving(
		&a.desk, a.saves(), &a.ask, &a.link, &a.status, a.out.ui, a.embedded != nil,
	)
}
