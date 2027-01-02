package explorer_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
)

// Folders come before files, and the names that begin with a dot before the others of
// their kind; upper and lower case are alike.
func TestOrderOfTheEntries(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{".github", "src"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{".gitignore", "README.md", "go.mod", ".env"} {
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{".github", "src", ".env", ".gitignore", "go.mod", "README.md"}
	if got := names(explorer.New(root)); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestOpenAndPeek(t *testing.T) {
	tree, root := treeWith(t)
	same(t, tree.OpenSelected())
	if len(tree.Flat()) != 3 {
		t.Fatalf("Enter did not open the folder: %v", names(tree))
	}
	same(t, tree.PeekSelected()) // expands only: an open folder stays open
	if len(tree.Flat()) != 3 {
		t.Fatalf("l closed the folder: %v", names(tree))
	}
	same(t, tree.OpenSelected())
	if len(tree.Flat()) != 2 {
		t.Fatalf("Enter did not close the folder: %v", names(tree))
	}
	same(t, tree.PeekSelected())
	if len(tree.Flat()) != 3 {
		t.Fatalf("l did not open the folder: %v", names(tree))
	}
	tree.Down(1)
	in := filepath.Join(root, "dir", "in.txt")
	same(t, tree.PeekSelected(), explorer.Peek{Path: in})
	outs := tree.OpenSelected()
	same(t, outs, explorer.Open{Path: in})
	same(t, tree.NotOpened(outs[0].(explorer.Open)))
	tree.CollapseOrParent()
	if tree.Sel() != 0 {
		t.Errorf("h went to row %d", tree.Sel())
	}
}

// A press gives the tree the keys, but for a double press on a file that the
// editor shows.
func TestClick(t *testing.T) {
	tree, root := treeWith(t)
	top := filepath.Join(root, "top.txt")
	same(t, tree.Click(1, false), explorer.Peek{Path: top}, explorer.Focus{})
	if tree.Sel() != 1 {
		t.Errorf("the cursor is on row %d", tree.Sel())
	}
	outs := tree.Click(1, true)
	open, ok := outs[0].(explorer.Open)
	if len(outs) != 1 || !ok || open.Path != top {
		t.Fatalf("a double press gives %#v", outs)
	}
	same(t, tree.NotOpened(open), explorer.Focus{})
	for _, y := range []int{-1, 2} {
		same(t, tree.Click(y, false), explorer.Focus{})
		if tree.Sel() != 1 {
			t.Errorf("a press on row %d moved the cursor", y)
		}
	}
	same(t, tree.Click(0, false), explorer.Focus{})
	if len(tree.Flat()) != 3 {
		t.Errorf("the folder did not open: %v", names(tree))
	}
	tree.Wheel(1, 2)
	same(t, tree.Click(1, false), explorer.Peek{Path: top}, explorer.Focus{})
}

func TestCursorAndWheel(t *testing.T) {
	root := t.TempDir()
	for _, n := range []string{"a", "b", "c", "d", "e"} {
		if err := os.WriteFile(filepath.Join(root, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tree := explorer.New(root)
	for i, c := range []struct {
		do   func()
		want int
	}{
		{do: func() { tree.Down(3) }, want: 3},
		{do: func() { tree.Down(3) }, want: 4},
		{do: func() { tree.Up(1) }, want: 3},
		{do: func() { tree.Up(9) }, want: 0},
		{do: tree.Bottom, want: 4},
		{do: tree.Top, want: 0},
		{do: func() { tree.Wheel(2, 2) }, want: 2},  // rows 2 and 3 in view
		{do: func() { tree.Wheel(9, 2) }, want: 3},  // rows 3 and 4
		{do: func() { tree.Wheel(-9, 2) }, want: 1}, // rows 0 and 1
	} {
		if c.do(); tree.Sel() != c.want {
			t.Errorf("step %d: row %d, want %d", i, tree.Sel(), c.want)
		}
	}
	if tree.Scroll() != 0 {
		t.Errorf("scroll = %d", tree.Scroll())
	}
}

// The tree is reloaded every RefreshTicks ticks, at once when open files
// changed, and earlier when it was told to.
func TestTick(t *testing.T) {
	tree, root := treeWith(t)
	reloaded := func() bool {
		t.Helper()
		f := filepath.Join(root, "zz.txt")
		seen := tree.Flat()[len(tree.Flat())-1].Name == "zz.txt"
		if exists(f) == seen { // what the tree shows is up to date: change it
			if seen {
				os.Remove(f)
			} else {
				os.WriteFile(f, nil, 0o644)
			}
			return true
		}
		return false
	}
	reloaded()
	step := func(changed, want bool) {
		t.Helper()
		tree.Tick(changed)
		if got := reloaded(); got != want {
			t.Errorf("reloaded = %v, want %v", got, want)
		}
	}
	for range 2 {
		for range explorer.RefreshTicks - 1 {
			step(false, false)
		}
		step(false, true)
	}
	step(false, false)
	step(true, true)
	step(false, false)
	tree.RefreshIn(1)
	step(false, true)
}

// The tree of single-file mode reads nothing.
func TestUnread(t *testing.T) {
	_, root := treeWith(t)
	tree := explorer.Unread(root)
	if len(tree.Flat()) != 0 || tree.Selected() != nil || tree.TargetDir() != root || tree.RootName() != filepath.Base(root) {
		t.Errorf("rows = %v, target = %s", names(tree), tree.TargetDir())
	}
}
