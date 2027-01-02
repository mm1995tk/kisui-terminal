package explorer_test

import (
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
)

// The keys of the tree act on it alone, and say what the editor has to do for them.
func TestKeys(t *testing.T) {
	tree, root := treeWith(t)
	press := func(key string) []explorer.Outcome {
		outs, handled := explorer.Keys.Run(explorer.Place{Tree: tree, Half: 1}, key)
		if !handled {
			t.Errorf("%s is no key of the tree", key)
		}
		return outs
	}
	same(t, press("ctrl+d"))
	if tree.Sel() != 1 {
		t.Errorf("half a page down is row %d", tree.Sel())
	}
	same(t, press("y"), explorer.CopyPath{Path: filepath.Join(root, "top.txt"), Abs: false})
	same(t, press("Y"), explorer.CopyPath{Path: filepath.Join(root, "top.txt"), Abs: true})
	same(t, press("l"), explorer.Peek{Path: filepath.Join(root, "top.txt")})
	same(t, press("tab"), explorer.Next{})
	same(t, press("q"), explorer.Leave{})
	if _, handled := explorer.Keys.Run(explorer.Place{Tree: tree, Half: 1}, "z"); handled {
		t.Error("z is a key of the tree")
	}
}
