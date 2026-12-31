package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/searching"

// SearchWindow is the project search with the files it is about.
func (a *State) SearchWindow() searching.SearchWindow {
	return searching.NewSearchWindow(
		a.search, &a.desk, a.files(), &a.editKeys, a.edits(), &a.status, a.regions.Sizes(), a.root, a.single,
		a.settings.Config.Search,
	)
}
