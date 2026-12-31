package state

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// explorerApp is a State with the keys in the tree of a folder that has
// dir/in.txt, a.txt and big.txt, which is too large to open.
func explorerApp(t *testing.T) (*State, string) {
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
	if a.regions.Focus() != regions.FocusExplorer {
		t.Fatalf("focus = %v, want the tree", a.regions.Focus())
	}
	return a, dir
}

// answer types v for the question that is open.
func answer(t *testing.T, a *State, question dict.Sentence, v string) {
	t.Helper()
	if !a.pal.Open() || !dicttest.Is(a.pal.Prompt(), question) {
		t.Fatalf("question = %+v (open %v), want %s", a.pal.Prompt(), a.pal.Open(), question(dict.Current()))
	}
	a.pal.Input().SetValue(v)
	pressKeys(a, "enter")
}

// Enter shows the file and goes to the editor, l shows it in the transient tab
// and stays, and neither leaves the tree when the file cannot be shown.
func TestTreeKeysOpenFiles(t *testing.T) {
	a, dir := explorerApp(t)
	a.explorer.Reveal(filepath.Join(dir, "a.txt"))
	pressKeys(a, "l")
	if len(a.desk.All()) != 1 || !a.desk.All()[0].Transient() || a.regions.Focus() != regions.FocusExplorer {
		t.Fatalf("l: %d tabs, focus %v", len(a.desk.All()), a.regions.Focus())
	}
	pressKeys(a, "enter")
	if len(a.desk.All()) != 1 || a.desk.All()[0].Transient() || a.regions.Focus() != regions.FocusEditor {
		t.Fatalf("enter: %d tabs, focus %v", len(a.desk.All()), a.regions.Focus())
	}
	a.SetFocus(regions.FocusExplorer)
	a.explorer.Reveal(filepath.Join(dir, "big.txt"))
	pressKeys(a, "enter")
	if len(a.desk.All()) != 1 || a.regions.Focus() != regions.FocusExplorer || !a.status.Bad() {
		t.Errorf("a file too large: %d tabs, focus %v, status %+v", len(a.desk.All()), a.regions.Focus(), a.status)
	}
}

// A press shows the file and takes the keys to the tree; a double press takes
// them to the editor, if it shows the file.
func TestClickSideOnTheTree(t *testing.T) {
	a, dir := explorerApp(t)
	row := func(name string) int {
		a.explorer.Reveal(filepath.Join(dir, name))
		return a.explorer.Sel() - a.explorer.Scroll() + 1 // under the title
	}
	y := row("a.txt")
	a.SetFocus(regions.FocusEditor)
	a.SidePointer().Click(y, false)
	if a.regions.Focus() != regions.FocusExplorer || len(a.desk.All()) != 1 || !a.desk.All()[0].Transient() {
		t.Fatalf("a press: focus %v, %d tabs", a.regions.Focus(), len(a.desk.All()))
	}
	a.SidePointer().Click(y, true)
	if a.regions.Focus() != regions.FocusEditor || a.desk.All()[0].Transient() {
		t.Fatalf("a double press: focus %v", a.regions.Focus())
	}
	a.SidePointer().Click(row("big.txt"), true)
	if a.regions.Focus() != regions.FocusExplorer || len(a.desk.All()) != 1 {
		t.Errorf("a double press on a file too large: focus %v, %d tabs", a.regions.Focus(), len(a.desk.All()))
	}
	a.SetFocus(regions.FocusEditor)
	a.SidePointer().Click(0, false)
	if a.regions.Focus() != regions.FocusExplorer {
		t.Errorf("a press on the title: focus %v", a.regions.Focus())
	}
}

// a, A, r and d of the tree ask for what they need, and the editor follows
// what happened to the files.
func TestTreeKeysChangeFiles(t *testing.T) {
	a, dir := explorerApp(t)
	at := func(name string) string { return filepath.Join(dir, name) }

	a.explorer.Reveal(at("a.txt"))
	pressKeys(a, "a")
	answer(t, a, dict.Dict.NewFile, "made.txt")
	if a.CurPath().path() != at("made.txt") || a.regions.Focus() != regions.FocusEditor {
		t.Fatalf("a: shows %q, focus %v", a.CurPath().path(), a.regions.Focus())
	}

	a.SetFocus(regions.FocusExplorer)
	pressKeys(a, "r")
	answer(t, a, dict.Dict.NewName, "renamed.txt")
	if a.CurPath().path() != at("renamed.txt") || !dicttest.Is(a.status.Msg(), dict.Dict.Renamed) || a.status.Bad() {
		t.Errorf("r: the tab is on %q, status %+v", a.CurPath().path(), a.status)
	}
	if n := a.explorer.Selected(); n == nil || n.Path != at("renamed.txt") {
		t.Errorf("r: the tree is on %+v", n)
	}

	pressKeys(a, "r")
	answer(t, a, dict.Dict.NewName, "a.txt")
	if a.CurPath().path() != at("renamed.txt") || !dicttest.Is(a.status.Msg(), dict.Dict.Exists) || !a.status.Bad() {
		t.Errorf("r to a file that exists: %q, status %+v", a.CurPath().path(), a.status)
	}

	// one key answers whether to delete, and Enter and d are not an answer
	for _, no := range []string{"n", "esc", "ctrl+c"} {
		pressKeys(a, "d")
		p := popupNamed(t, a, view.PopupConfirm)
		if got := answers(p); p.Title != dict.Current().DeleteAsk("renamed.txt") || !slices.Equal(got, []string{"y " + dict.Current().ConfirmDelete(), "n " + dict.Current().ConfirmKeep()}) {
			t.Fatalf("d asks %q, answers %q", p.Title, got)
		}
		if pressKeys(a, "enter", "d"); !a.ask.Asking() {
			t.Fatal("answered by a key that is not an answer")
		}
		pressKeys(a, no)
		if _, err := os.Stat(at("renamed.txt")); err != nil || a.ask.Asking() {
			t.Fatalf("%s: %v, asked %v", no, err, a.ask.Current())
		}
	}
	pressKeys(a, "d", "y")
	if _, err := os.Stat(at("renamed.txt")); err == nil || !dicttest.Is(a.status.Msg(), dict.Dict.Deleted) {
		t.Errorf("d: %v, status %+v", err, a.status)
	}

	pressKeys(a, "A")
	answer(t, a, dict.Dict.NewFolder, "folder")
	if n := a.explorer.Selected(); n == nil || n.Path != at("folder") || a.regions.Focus() != regions.FocusExplorer {
		t.Errorf("A: the tree is on %+v, focus %v", n, a.regions.Focus())
	}
}

// `:new` and Space b n make files relative to the root.
func TestNewFileCommand(t *testing.T) {
	a, dir := explorerApp(t)
	a.ExecCommand("new dir/x.txt")
	if a.CurPath().path() != filepath.Join(dir, "dir", "x.txt") || a.regions.Focus() != regions.FocusEditor {
		t.Errorf(":new shows %q, focus %v", a.CurPath().path(), a.regions.Focus())
	}
	a.Tree().NewFile()
	if got := a.pal.Input().Value(); got != dir+"/" {
		t.Errorf("Space b n starts at %q", got)
	}
}
