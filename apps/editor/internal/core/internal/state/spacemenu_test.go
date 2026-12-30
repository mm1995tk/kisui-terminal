package state

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// spaceApp is a State with a.txt open in the editor, and its front.
func spaceApp(t *testing.T) (*State, *testFront, string) {
	t.Helper()
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(f, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, front := newTestCore(t, dir, "", 120, 40)
	if !a.OpenFile(f) {
		t.Fatal("open")
	}
	a.SetFocus(regions.FocusEditor)
	return a, front, f
}

// menuKeys is the keys of the guide waiting now, or nil when none is.
func menuKeys(a *State) []string {
	_, items, ok := a.SpaceMenu()
	if !ok {
		return nil
	}
	var ks []string
	for _, it := range items {
		ks = append(ks, it.Key)
	}
	return ks
}

// The first level is the one the tree is designed to have, in this order.
func TestSpaceTreeFirstLevel(t *testing.T) {
	a, _, _ := spaceApp(t)
	pressKeys(a, "space")
	want := []string{"f", "b", "/", "e", "t", "m", "a", "y", "p", "P", "r", "l", "k", "g", "w", "o", "q", "?"}
	if got := menuKeys(a); !slices.Equal(got, want) {
		t.Errorf("first level = %v, want %v (v shows only while reviewing a PR)", got, want)
	}
	var all []string
	for _, n := range spaceTree {
		all = append(all, n.key)
	}
	if want := []string{"f", "b", "/", "e", "t", "m", "a", "y", "p", "P", "r", "l", "k", "g", "v", "w", "o", "q", "?"}; !slices.Equal(all, want) {
		t.Errorf("table first level = %v, want %v", all, want)
	}
}

// No level has the same key twice, every row has a label, a leaf runs
// something and a group has rows and a heading.
func TestSpaceTreeIsWellFormed(t *testing.T) {
	var walk func(path string, rows []keyNode)
	walk = func(path string, rows []keyNode) {
		seen := map[string]bool{}
		for _, n := range rows {
			for _, k := range append([]string{n.key}, n.also...) {
				if seen[k] {
					t.Errorf("%s%s: key used twice", path, k)
				}
				seen[k] = true
			}
			if n.label == nil {
				t.Errorf("%s%s: no label", path, n.key)
			}
			switch {
			case n.rows != nil:
				if n.run != nil || n.title == nil || len(n.rows) == 0 {
					t.Errorf("%s%s: a group needs rows and a heading and no run", path, n.key)
				}
				walk(path+n.key+" ", n.rows)
			case n.run == nil:
				t.Errorf("%s%s: a leaf without run", path, n.key)
			}
		}
	}
	walk("Space ", spaceTree)
}

// The guide and the keys come from the table: on every level, every key the
// guide shows is a usable row of the table, a group key opens the guide of
// its rows, and a key that is not in the table does nothing.
func TestSpaceGuideAndKeysComeFromTheTable(t *testing.T) {
	a, front, f := spaceApp(t)
	notInTable := []string{"k", "c", "z", "Z", "1", "enter", "tab", "ctrl+s"}
	var check func(path []string, rows []keyNode)
	check = func(path []string, rows []keyNode) {
		a.SpaceMode(path...)
		shown := menuKeys(a)
		a.editKeys.LeaveSpace()
		for _, k := range shown {
			if findKeyNode(rows, k) == nil {
				t.Errorf("Space %v: the guide shows %q, which is not in the table", path, k)
			}
		}
		for i := range rows {
			n := &rows[i]
			if a.usable(n) != slices.Contains(shown, n.key) {
				t.Errorf("Space %v %s: usable=%v but shown=%v", path, n.key, a.usable(n), slices.Contains(shown, n.key))
			}
		}
		for _, k := range notInTable {
			if findKeyNode(rows, k) != nil {
				continue
			}
			before, focus, side := a.desk.CurText().Buf.Text(), a.regions.Focus(), a.regions.Layout().SideShown
			if effs := a.SpaceMode(append(slices.Clone(path), k)...); len(effs) != 0 || a.editKeys.Pending() != "" {
				t.Errorf("Space %v %s: not in the table but did %v (pending %q)", path, k, effs, a.editKeys.Pending())
			}
			if a.desk.CurText() == nil || a.desk.CurText().Buf.Text() != before || a.regions.Focus() != focus || a.regions.Layout().SideShown != side || front.exited {
				t.Errorf("Space %v %s: not in the table but changed something", path, k)
			}
		}
		for i := range rows {
			n := &rows[i]
			if n.rows != nil && a.usable(n) {
				a.SpaceMode(append(slices.Clone(path), n.key)...)
				if a.editKeys.SpaceGroup() != n.key {
					t.Errorf("Space %v %s: the group does not wait (pending %q)", path, n.key, a.editKeys.Pending())
				}
				a.editKeys.LeaveSpace()
				check(append(slices.Clone(path), n.key), n.rows)
			}
		}
	}
	check(nil, spaceTree)
	if a.desk.CurText() == nil || a.desk.CurText().Path() != f {
		t.Fatal("the test file is no longer shown")
	}
}

// The hover and the line comment are not in the tree: K and Ctrl+C in the
// editor do those. Space c is gone, and Space k is the marks (shj mark) now.
func TestSpaceHasNoHoverOrComment(t *testing.T) {
	if findKeyNode(spaceTree, "c") != nil {
		t.Error("Space c is still in the tree")
	}
	if n := findKeyNode(spaceTree, "k"); n == nil || !dicttest.Is(msg.T(n.label), dict.Dict.SpaceMarks) {
		t.Errorf("Space k = %+v, want the marks", n)
	}
}

// The leaves of the groups run: save, the resize mode, the file tree, close
// and quit.
func TestSpaceGroupLeavesRun(t *testing.T) {
	a, front, f := spaceApp(t)
	pressKeys(a, "i", "x", "esc")
	if !a.desk.CurText().Dirty() {
		t.Fatal("the edit did not make the buffer dirty")
	}
	a.SpaceMode("b", "s")
	if b, _ := os.ReadFile(f); string(b) != "xhello\n" || a.desk.CurText().Dirty() {
		t.Errorf("Space b s did not save: %q", b)
	}
	a.SpaceMode("w", "r")
	if !a.regions.Layout().ResizeMode {
		t.Error("Space w r did not start the resize mode")
	}
	a.regions.ResizeKey("esc")
	side := a.regions.Layout().SideShown
	a.SpaceMode("w", "b")
	if a.regions.Layout().SideShown == side {
		t.Error("Space w b did not toggle the file tree")
	}
	a.SpaceMode("b", "d")
	if len(a.desk.All()) != 0 {
		t.Errorf("Space b d did not close the tab: %d tabs", len(a.desk.All()))
	}
	a.SpaceMode("q", "q")
	if !front.exited {
		t.Error("Space q q did not quit")
	}
}

// Space q q refuses with unsaved changes, like :q; Space q Q quits anyway.
func TestSpaceQuitKeepsUnsavedChanges(t *testing.T) {
	a, front, _ := spaceApp(t)
	pressKeys(a, "i", "x", "esc")
	a.SpaceMode("q", "q")
	if front.exited || !a.status.Bad() {
		t.Errorf("Space q q quit with unsaved changes (msg %q)", a.status.Msg())
	}
	a.SpaceMode("q", "Q")
	if !front.exited {
		t.Error("Space q Q did not quit")
	}
}

// In single-file mode the rows that need the project are neither shown nor run.
func TestSpaceTreeInSingleFileMode(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(f, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := newSingleCore(f)
	if err != nil {
		t.Fatal(err)
	}
	a.editKeys.EnterSpace("")
	got := menuKeys(a)
	for _, k := range []string{"f", "/", "e", "t", "a", "i", "g", "w", "?"} {
		if slices.Contains(got, k) {
			t.Errorf("single-file mode shows Space %s", k)
		}
	}
	for _, k := range []string{"b", "m", "y", "l", "o", "q"} {
		if !slices.Contains(got, k) {
			t.Errorf("single-file mode lacks Space %s", k)
		}
	}
	a.editKeys.LeaveSpace()
	if a.SpaceMode("e"); a.regions.Focus() == regions.FocusExplorer {
		t.Error("Space e ran in single-file mode")
	}
	// Save as works here too: the command palette, which also has it, does not
	if a.SpaceMode("b", "a"); !a.pal.Open() {
		t.Error("Space b a did not ask for a path in single-file mode")
	}
}

// Space e puts the tree's cursor on the file being edited, also after it was
// moved elsewhere in the tree.
func TestSpaceTreeFocusSelectsTheCurrentFile(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{filepath.Join(dir, "a.txt"), filepath.Join(sub, "b.txt")} {
		if err := os.WriteFile(f, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, _ := newTestCore(t, dir, filepath.Join(sub, "b.txt"), 100, 30)
	a.explorer.Reveal(filepath.Join(dir, "a.txt")) // the tree's cursor went elsewhere
	if n := a.explorer.Selected(); n == nil || n.Name != "a.txt" {
		t.Fatalf("setup: tree on %+v", n)
	}
	a.SpaceMode("e")
	if a.regions.Focus() != regions.FocusExplorer {
		t.Fatalf("focus = %v, want the tree", a.regions.Focus())
	}
	if n := a.explorer.Selected(); n == nil || n.Path != filepath.Join(sub, "b.txt") {
		t.Errorf("tree on %+v, want b.txt", n)
	}
}
