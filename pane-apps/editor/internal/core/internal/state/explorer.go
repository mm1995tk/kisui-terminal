package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/filetree"
)

// Tree is the file tree.
func (a *State) Tree() filetree.FileTree {
	return filetree.NewFileTree(
		a.explorer, &a.desk, a.files(), a.stage(), &a.ask, a.pal, a.out.ui, a.Copies(), &a.status, a.root,
	)
}

// HandleExplorerKey handles a key press while the file tree has the focus.
func (a *State) HandleExplorerKey(in keys.Key) []event.Effect {
	key := in.String()
	if a.editKeys.InSpaceTree() {
		return a.spaceKey(key)
	}
	effs, _ := a.areaKey(regions.AreaTree, key)
	return effs
}

// treeOperations is the operations on the file tree.
var treeOperations = operations{
	"focus_file_tree": quiet(func(a *State) { a.Tree().Focus() }),
	"tree_refresh":    quiet(func(a *State) { a.explorer.Refresh() }),
	"tree_new_file":   func(a *State) []event.Effect { return a.Tree().Did(a.explorer.NewFileHere()) },
	"tree_new_folder": func(a *State) []event.Effect { return a.Tree().Did(a.explorer.NewFolderHere()) },
	"tree_rename":     func(a *State) []event.Effect { return a.Tree().Did(a.explorer.Rename()) },
	"tree_delete":     func(a *State) []event.Effect { return a.Tree().Did(a.explorer.Delete()) },
}
