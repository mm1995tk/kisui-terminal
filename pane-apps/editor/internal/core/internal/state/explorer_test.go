package state_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// explorerApp is a State with the keys in the tree of a folder that has
// dir/in.txt, a.txt and big.txt, which is too large to open.
func explorerApp(t *testing.T) (*editor, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"a.txt", "dir/in.txt"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	big := filepath.Join(dir, "big.txt")
	if err := os.WriteFile(big, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(big, desk.MaxOpenSize+1); err != nil {
		t.Fatal(err)
	}
	a, _ := newTestCore(t, dir, "", 100, 30)
	if a.Facts().Focus != regions.FocusExplorer {
		t.Fatalf("focus = %v, want the tree", a.Facts().Focus)
	}
	return a, dir
}

// answer types v for the question that is open.
func answer(t *testing.T, a *editor, question dict.Sentence, v string) {
	t.Helper()
	if !inside(a).Pal.Open() || !dicttest.Is(inside(a).Pal.Prompt(), question) {
		t.Fatalf("question = %+v (open %v), want %s", inside(a).Pal.Prompt(), inside(a).Pal.Open(), question(dict.Current()))
	}
	inside(a).Pal.Input().SetValue(v)
	pressKeys(a, "enter")
}

// Enter shows the file and goes to the editor, l shows it in the transient tab
// and stays, and neither leaves the tree when the file cannot be shown.
func TestTreeKeysOpenFiles(t *testing.T) {
	a, dir := explorerApp(t)
	inside(a).Explorer.Reveal(filepath.Join(dir, "a.txt"))
	pressKeys(a, "l")
	if len(inside(a).Desk.All()) != 1 || !inside(a).Desk.All()[0].Transient() || a.Facts().Focus != regions.FocusExplorer {
		t.Fatalf("l: %d tabs, focus %v", len(inside(a).Desk.All()), a.Facts().Focus)
	}
	pressKeys(a, "enter")
	if len(inside(a).Desk.All()) != 1 || inside(a).Desk.All()[0].Transient() || a.Facts().Focus != regions.FocusEditor {
		t.Fatalf("enter: %d tabs, focus %v", len(inside(a).Desk.All()), a.Facts().Focus)
	}
	a.SetFocus(regions.FocusExplorer)
	inside(a).Explorer.Reveal(filepath.Join(dir, "big.txt"))
	pressKeys(a, "enter")
	if len(inside(a).Desk.All()) != 1 || a.Facts().Focus != regions.FocusExplorer || !inside(a).Status.Bad() {
		t.Errorf("a file too large: %d tabs, focus %v, status %+v", len(inside(a).Desk.All()), a.Facts().Focus, inside(a).Status)
	}
}

// A press shows the file and takes the keys to the tree; a double press takes
// them to the editor, if it shows the file.
func TestClickSideOnTheTree(t *testing.T) {
	a, dir := explorerApp(t)
	row := func(name string) int {
		inside(a).Explorer.Reveal(filepath.Join(dir, name))
		return inside(a).Explorer.Sel() - inside(a).Explorer.Scroll() + 1 // under the title
	}
	y := row("a.txt")
	a.SetFocus(regions.FocusEditor)
	a.SidePointer().Click(y, false)
	if a.Facts().Focus != regions.FocusExplorer || len(inside(a).Desk.All()) != 1 || !inside(a).Desk.All()[0].Transient() {
		t.Fatalf("a press: focus %v, %d tabs", a.Facts().Focus, len(inside(a).Desk.All()))
	}
	a.SidePointer().Click(y, true)
	if a.Facts().Focus != regions.FocusEditor || inside(a).Desk.All()[0].Transient() {
		t.Fatalf("a double press: focus %v", a.Facts().Focus)
	}
	a.SidePointer().Click(row("big.txt"), true)
	if a.Facts().Focus != regions.FocusExplorer || len(inside(a).Desk.All()) != 1 {
		t.Errorf("a double press on a file too large: focus %v, %d tabs", a.Facts().Focus, len(inside(a).Desk.All()))
	}
	a.SetFocus(regions.FocusEditor)
	a.SidePointer().Click(0, false)
	if a.Facts().Focus != regions.FocusExplorer {
		t.Errorf("a press on the title: focus %v", a.Facts().Focus)
	}
}

// a, A, r and d of the tree ask for what they need, and the editor follows
// what happened to the files.
func TestTreeKeysChangeFiles(t *testing.T) {
	a, dir := explorerApp(t)
	at := func(name string) string { return filepath.Join(dir, name) }

	inside(a).Explorer.Reveal(at("a.txt"))
	pressKeys(a, "a")
	answer(t, a, dict.Dict.NewFile, "made.txt")
	if a.CurPath().Path() != at("made.txt") || a.Facts().Focus != regions.FocusEditor {
		t.Fatalf("a: shows %q, focus %v", a.CurPath().Path(), a.Facts().Focus)
	}

	a.SetFocus(regions.FocusExplorer)
	pressKeys(a, "r")
	answer(t, a, dict.Dict.NewName, "renamed.txt")
	if a.CurPath().Path() != at("renamed.txt") || !dicttest.Is(inside(a).Status.Msg(), dict.Dict.Renamed) || inside(a).Status.Bad() {
		t.Errorf("r: the tab is on %q, status %+v", a.CurPath().Path(), inside(a).Status)
	}
	if n := inside(a).Explorer.Selected(); n == nil || n.Path != at("renamed.txt") {
		t.Errorf("r: the tree is on %+v", n)
	}

	pressKeys(a, "r")
	answer(t, a, dict.Dict.NewName, "a.txt")
	if a.CurPath().Path() != at("renamed.txt") || !dicttest.Is(inside(a).Status.Msg(), dict.Dict.Exists) || !inside(a).Status.Bad() {
		t.Errorf("r to a file that exists: %q, status %+v", a.CurPath().Path(), inside(a).Status)
	}

	// one key answers whether to delete, and Enter and d are not an answer
	for _, no := range []string{"n", "esc", "ctrl+c"} {
		pressKeys(a, "d")
		p := popupNamed(t, a, view.PopupConfirm)
		if got := answers(p); p.Title != dict.Current().DeleteAsk("renamed.txt") || !slices.Equal(got, []string{"y " + dict.Current().ConfirmDelete(), "n " + dict.Current().ConfirmKeep()}) {
			t.Fatalf("d asks %q, answers %q", p.Title, got)
		}
		if pressKeys(a, "enter", "d"); !inside(a).Ask.Asking() {
			t.Fatal("answered by a key that is not an answer")
		}
		pressKeys(a, no)
		if _, err := os.Stat(at("renamed.txt")); err != nil || inside(a).Ask.Asking() {
			t.Fatalf("%s: %v, asked %v", no, err, inside(a).Ask.Current())
		}
	}
	pressKeys(a, "d", "y")
	if _, err := os.Stat(at("renamed.txt")); err == nil || !dicttest.Is(inside(a).Status.Msg(), dict.Dict.Deleted) {
		t.Errorf("d: %v, status %+v", err, inside(a).Status)
	}

	pressKeys(a, "A")
	answer(t, a, dict.Dict.NewFolder, "folder")
	if n := inside(a).Explorer.Selected(); n == nil || n.Path != at("folder") || a.Facts().Focus != regions.FocusExplorer {
		t.Errorf("A: the tree is on %+v, focus %v", n, a.Facts().Focus)
	}
}

// `:new` and Space b n make files relative to the root.
func TestNewFileCommand(t *testing.T) {
	a, dir := explorerApp(t)
	a.ExecCommand("new dir/x.txt")
	if a.CurPath().Path() != filepath.Join(dir, "dir", "x.txt") || a.Facts().Focus != regions.FocusEditor {
		t.Errorf(":new shows %q, focus %v", a.CurPath().Path(), a.Facts().Focus)
	}
	a.Tree().NewFile()
	if got := inside(a).Pal.Input().Value(); got != dir+"/" {
		t.Errorf("Space b n starts at %q", got)
	}
}
