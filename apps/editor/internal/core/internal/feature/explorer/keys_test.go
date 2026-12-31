package explorer

import (
	"path/filepath"
	"testing"
)

// The keys of the tree act on it alone, and say what the editor has to do for them.
func TestKeys(t *testing.T) {
	tree, root := treeWith(t)
	press := func(key string) []Outcome {
		outs, handled := Keys.Run(Place{Tree: tree, Half: 1}, key)
		if !handled {
			t.Errorf("%s is no key of the tree", key)
		}
		return outs
	}
	same(t, press("ctrl+d"))
	if tree.Sel() != 1 {
		t.Errorf("half a page down is row %d", tree.Sel())
	}
	same(t, press("y"), CopyPath{Path: filepath.Join(root, "top.txt"), Abs: false})
	same(t, press("Y"), CopyPath{Path: filepath.Join(root, "top.txt"), Abs: true})
	same(t, press("l"), Peek{Path: filepath.Join(root, "top.txt")})
	same(t, press("tab"), Next{})
	same(t, press("q"), Leave{})
	if _, handled := Keys.Run(Place{Tree: tree, Half: 1}, "z"); handled {
		t.Error("z is a key of the tree")
	}
}
