package state_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/spacemenu"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
)

// spaceApp is a State with a.txt open in the editor, and its front.
func spaceApp(t *testing.T) (*editor, *testFront, string) {
	t.Helper()
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(f, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, front := newTestCore(t, dir, "", 120, 40)
	if !inside(a).Files.Open(f) {
		t.Fatal("open")
	}
	a.SetFocus(regions.FocusEditor)
	return a, front, f
}

// menuKeys is the keys of the guide waiting now, or nil when none is.
func menuKeys(a *editor) []string {
	_, items, ok := a.SpaceMenu().Guide()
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
	for _, n := range spacemenu.Tree {
		all = append(all, n.Key)
	}
	if want := []string{"f", "b", "/", "e", "t", "m", "a", "y", "p", "P", "r", "l", "k", "g", "v", "w", "o", "q", "?"}; !slices.Equal(all, want) {
		t.Errorf("table first level = %v, want %v", all, want)
	}
}

// The guide and the keys come from the table: on every level, every key the
// guide shows is a usable row of the table, a group key opens the guide of
// its rows, and a key that is not in the table does nothing.
func TestSpaceGuideAndKeysComeFromTheTable(t *testing.T) {
	a, front, f := spaceApp(t)
	now := spacemenu.Now{Single: false, Field: false, Text: true, FullPreview: false, Diff: false, PullRequest: false, Restarts: false}
	notInTable := []string{"k", "c", "z", "Z", "1", "enter", "tab", "ctrl+s"}
	var check func(path []string, rows []spacemenu.Node)
	check = func(path []string, rows []spacemenu.Node) {
		state.SpaceMode(a.State, path...)
		shown := menuKeys(a)
		inside(a).EditKeys.LeaveSpace()
		for _, k := range shown {
			if spacemenu.Find(rows, k) == nil {
				t.Errorf("Space %v: the guide shows %q, which is not in the table", path, k)
			}
		}
		for i := range rows {
			n := &rows[i]
			if n.Usable(now) != slices.Contains(shown, n.Key) {
				t.Errorf("Space %v %s: usable=%v but shown=%v", path, n.Key, n.Usable(now), slices.Contains(shown, n.Key))
			}
		}
		for _, k := range notInTable {
			if spacemenu.Find(rows, k) != nil {
				continue
			}
			before, focus, side := a.Facts().Cur.Text().Buf.Text(), a.Facts().Focus, a.Facts().Layout.SideShown
			if effs := state.SpaceMode(a.State, append(slices.Clone(path), k)...); len(effs) != 0 || inside(a).EditKeys.Pending() != "" {
				t.Errorf("Space %v %s: not in the table but did %v (pending %q)", path, k, effs, inside(a).EditKeys.Pending())
			}
			if a.Facts().Cur.Text() == nil || a.Facts().Cur.Text().Buf.Text() != before || a.Facts().Focus != focus || a.Facts().Layout.SideShown != side || front.exited {
				t.Errorf("Space %v %s: not in the table but changed something", path, k)
			}
		}
		for i := range rows {
			n := &rows[i]
			if n.Rows != nil && n.Usable(now) {
				state.SpaceMode(a.State, append(slices.Clone(path), n.Key)...)
				if inside(a).EditKeys.SpaceGroup() != n.Key {
					t.Errorf("Space %v %s: the group does not wait (pending %q)", path, n.Key, inside(a).EditKeys.Pending())
				}
				inside(a).EditKeys.LeaveSpace()
				check(append(slices.Clone(path), n.Key), n.Rows)
			}
		}
	}
	check(nil, spacemenu.Tree)
	if a.Facts().Cur.Text() == nil || a.Facts().Cur.Text().Path() != f {
		t.Fatal("the test file is no longer shown")
	}
}

// The leaves of the groups run: save, the resize mode, the file tree, close
// and quit.
func TestSpaceGroupLeavesRun(t *testing.T) {
	a, front, f := spaceApp(t)
	pressKeys(a, "i", "x", "esc")
	if !a.Facts().Cur.Text().Dirty() {
		t.Fatal("the edit did not make the buffer dirty")
	}
	state.SpaceMode(a.State, "b", "s")
	if b, _ := os.ReadFile(f); string(b) != "xhello\n" || a.Facts().Cur.Text().Dirty() {
		t.Errorf("Space b s did not save: %q", b)
	}
	state.SpaceMode(a.State, "w", "r")
	if !a.Facts().Layout.ResizeMode {
		t.Error("Space w r did not start the resize mode")
	}
	inside(a).Regions.ResizeKey("esc")
	side := a.Facts().Layout.SideShown
	state.SpaceMode(a.State, "w", "b")
	if a.Facts().Layout.SideShown == side {
		t.Error("Space w b did not toggle the file tree")
	}
	state.SpaceMode(a.State, "b", "d")
	if len(inside(a).Desk.All()) != 0 {
		t.Errorf("Space b d did not close the tab: %d tabs", len(inside(a).Desk.All()))
	}
	state.SpaceMode(a.State, "q", "q")
	if !front.exited {
		t.Error("Space q q did not quit")
	}
}

// Space q q refuses with unsaved changes, like :q; Space q Q quits anyway.
func TestSpaceQuitKeepsUnsavedChanges(t *testing.T) {
	a, front, _ := spaceApp(t)
	pressKeys(a, "i", "x", "esc")
	state.SpaceMode(a.State, "q", "q")
	if front.exited || !inside(a).Status.Bad() {
		t.Errorf("Space q q quit with unsaved changes (msg %q)", inside(a).Status.Msg())
	}
	state.SpaceMode(a.State, "q", "Q")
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
	inside(a).EditKeys.EnterSpace("")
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
	inside(a).EditKeys.LeaveSpace()
	if state.SpaceMode(a.State, "e"); a.Facts().Focus == regions.FocusExplorer {
		t.Error("Space e ran in single-file mode")
	}
	// Save as works here too: the command palette, which also has it, does not
	if state.SpaceMode(a.State, "b", "a"); !inside(a).Pal.Open() {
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
	inside(a).Explorer.Reveal(filepath.Join(dir, "a.txt")) // the tree's cursor went elsewhere
	if n := inside(a).Explorer.Selected(); n == nil || n.Name != "a.txt" {
		t.Fatalf("setup: tree on %+v", n)
	}
	state.SpaceMode(a.State, "e")
	if a.Facts().Focus != regions.FocusExplorer {
		t.Fatalf("focus = %v, want the tree", a.Facts().Focus)
	}
	if n := inside(a).Explorer.Selected(); n == nil || n.Path != filepath.Join(sub, "b.txt") {
		t.Errorf("tree on %+v, want b.txt", n)
	}
}
