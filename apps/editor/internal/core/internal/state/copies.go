package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"

// Copies is what copies a text.
func (a *State) Copies() ops.Copies {
	return ops.NewCopies(&a.yanks, &a.editKeys, a.out.ui, &a.status, a.root)
}
