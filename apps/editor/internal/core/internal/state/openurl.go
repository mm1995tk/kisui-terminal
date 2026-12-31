package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"

// webPages is what opens web pages.
func (a *State) webPages() ops.WebPages {
	return ops.NewWebPages(a.out.ui, &a.status, a.Copies())
}
