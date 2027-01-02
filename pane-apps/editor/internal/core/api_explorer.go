package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"

// The file tree.
type (
	// Explorer is its state.
	Explorer = explorer.Tree
	// Node is a file or directory in it.
	Node = explorer.Node
)

// NewExplorer is the file tree of root, with root expanded.
func NewExplorer(root string) *Explorer { return explorer.New(root) }
