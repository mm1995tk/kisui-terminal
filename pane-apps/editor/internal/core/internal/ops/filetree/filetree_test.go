package filetree_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/filetree"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// treed is the file tree of a folder that has a.txt, b.txt and sub/c.txt.
type treed struct {
	opstest.Folder
	filetree.FileTree
	ask *ask.State[func() []event.Effect]
	pal *ops.Palette
}

func open(t *testing.T) treed {
	t.Helper()
	f := opstest.Open(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n", "sub/c.txt": "c\n"})
	asked, pal := new(ask.State[func() []event.Effect]), ops.NewPalette()
	return treed{Folder: f, FileTree: treeOf(f, asked, pal), ask: asked, pal: pal}
}

// treeOf is the file tree of f, which asks in asked and pal.
func treeOf(f opstest.Folder, asked *ask.State[func() []event.Effect], pal *ops.Palette) filetree.FileTree {
	return filetree.NewFileTree(f.Tree, f.Desk, f.Files, f.Stage, asked, pal, f.UI, f.Copies(), f.Status, f.Root)
}

// do does act with the node name, whose row the menu took to be row.
func (x treed) do(row int, name string, act filetree.NodeAct) { x.Do(row, name, act) }

// row is the row of the node name, -1 when there is none.
func (x treed) row(name string) int {
	return slices.IndexFunc(x.Tree.Flat(), func(n *explorer.Node) bool { return n.Path == x.At(name) })
}

func TestCopyingFromANode(t *testing.T) {
	x := open(t)
	for act, want := range map[filetree.NodeAct]string{
		filetree.NodeCopyName: "c.txt", filetree.NodeCopyRel: filepath.Join("sub", "c.txt"), filetree.NodeCopyAbs: x.At("sub/c.txt"),
	} {
		x.Tree.Reveal(x.At("sub/c.txt"))
		x.UI.Told = nil
		x.do(x.row("sub/c.txt"), "sub/c.txt", act)
		if !slices.Equal(x.UI.Told, []string{"copy " + want}) || x.Keys.Register() != want {
			t.Errorf("%s: the UI is told %q, the register has %q", act, x.UI.Told, x.Keys.Register())
		}
		x.Says(t, dict.Current().PathCopied(want), false)
	}
	if got := x.Regions.Focus(); got != regions.FocusExplorer {
		t.Errorf("the keys are in %v", got)
	}
}

// The tree may have changed since the menu opened on a row: the act is for the node that was
// there, wherever it is now, and for no other when it is gone.
func TestActIsForTheNodeOfTheMenu(t *testing.T) {
	x := open(t)
	x.do(x.row("a.txt"), "b.txt", filetree.NodeCopyName)
	if want := []string{"copy b.txt"}; !slices.Equal(x.UI.Told, want) {
		t.Errorf("the UI is told %q, want %q", x.UI.Told, want)
	}
	x.UI.Told = nil
	x.do(x.row("a.txt"), "gone.txt", filetree.NodeDelete)
	x.Says(t, dict.Current().TreeNodeGone("gone.txt"), true)
	if x.ask.Current() != nil || x.UI.Told != nil {
		t.Errorf("asked %+v, told %q", x.ask.Current(), x.UI.Told)
	}
}

func TestNewFileIsShown(t *testing.T) {
	x := open(t)
	x.do(x.row("sub"), "sub", filetree.NodeNewFile)
	if got, want := x.pal.Input().Value(), x.At("sub")+string(filepath.Separator); !x.pal.Open() || got != want {
		t.Fatalf("asked %v with %q, want %q", x.pal.Open(), got, want)
	}
	x.pal.Answered(x.At("sub/new.txt"))
	x.Shows(t, "sub/new.txt", 0)
	if got := x.Regions.Focus(); got != regions.FocusEditor {
		t.Errorf("the keys are in %v", got)
	}

	x.Stage.Single = true
	x.pal.Close()
	if treeOf(x.Folder, x.ask, x.pal).NewFile(); x.pal.Open() {
		t.Error("single-file mode asks for a name")
	}
}

// An open file goes along with its new name, with what is typed in it.
func TestRenamingMovesTheOpenFile(t *testing.T) {
	x := open(t)
	tab := x.Show(t, "a.txt")
	tab.Buf.Insert("typed ")
	x.do(x.row("a.txt"), "a.txt", filetree.NodeRename)
	x.pal.Answered("z.txt")
	if tab.Path() != x.At("z.txt") || tab.Buf.Text() != "typed a\n" || x.Tree.Selected().Path != x.At("z.txt") {
		t.Errorf("the file is %s with %q, %s is selected", tab.Path(), tab.Buf.Text(), x.Tree.Selected().Path)
	}
	x.Holds(t, "z.txt", "a\n")

	x.do(x.row("z.txt"), "z.txt", filetree.NodeRename)
	x.pal.Answered("b.txt")
	x.Says(t, dict.Current().Exists("b.txt"), true)
	x.Holds(t, "b.txt", "b\n")
}

func TestDeletingIsAskedFirst(t *testing.T) {
	x := open(t)
	x.do(x.row("a.txt"), "a.txt", filetree.NodeDelete)
	if q := x.ask.Current(); q == nil || q.Prompt.String() != dict.Current().DeleteAsk("a.txt") {
		t.Fatalf("asked %+v", q)
	}
	if x.ask.MayDiscard() {
		t.Error("auto-save waits, and would bring the file back")
	}
	ops.AnswerKey(x.ask, "n")
	x.Holds(t, "a.txt", "a\n")
	x.do(x.row("a.txt"), "a.txt", filetree.NodeDelete)
	ops.AnswerKey(x.ask, "y")
	if _, err := os.Stat(x.At("a.txt")); err == nil || x.row("a.txt") >= 0 {
		t.Errorf("the file is there (%v), on row %d", err == nil, x.row("a.txt"))
	}
}

// The name of a folder is typed into the shell, which a control character would edit.
func TestTerminalGoesToAFolder(t *testing.T) {
	x := open(t)
	x.do(x.row("sub"), "sub", filetree.NodeCd)
	x.do(x.row("a.txt"), "a.txt", filetree.NodeCd)
	if want := []string{"cd " + x.At("sub")}; !slices.Equal(x.UI.Told, want) {
		t.Errorf("the UI is told %q, want %q", x.UI.Told, want)
	}
	x.UI.Told = nil
	const bad = "x\x15rm"
	if err := os.Mkdir(x.At(bad), 0o755); err != nil {
		t.Skip(err)
	}
	x.Tree.Refresh()
	x.do(x.row(bad), bad, filetree.NodeCd)
	if x.UI.Told != nil || !x.Status.Bad() {
		t.Errorf("the UI is told %q, the status line says %q", x.UI.Told, x.Status.Msg())
	}
}

// From the tree the keys go to a place that has something to show, and stay where there is none.
func TestLeavingTheTree(t *testing.T) {
	next, leave := explorer.Outcome(explorer.Next{}), explorer.Outcome(explorer.Leave{})
	for name, c := range map[string]struct {
		out    explorer.Outcome
		opened bool
		diff   bool
		want   regions.Focus
	}{
		"next, nothing open":  {out: next, opened: false, diff: false, want: regions.FocusExplorer},
		"next, a file":        {out: next, opened: true, diff: false, want: regions.FocusEditor},
		"next, diff mode":     {out: next, opened: true, diff: true, want: regions.FocusChanges},
		"leave, nothing open": {out: leave, opened: false, diff: true, want: regions.FocusExplorer},
		"leave, a file":       {out: leave, opened: true, diff: true, want: regions.FocusEditor},
	} {
		x := open(t)
		if c.opened {
			x.Show(t, "a.txt")
		}
		if c.diff {
			x.Desk.Diff().Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
		}
		x.Regions.SetFocus(regions.FocusExplorer)
		x.Did([]explorer.Outcome{c.out})
		if got := x.Regions.Focus(); got != c.want {
			t.Errorf("%s: the keys are in %v, want %v", name, got, c.want)
		}
	}
}

func TestFocusSelectsTheFileThatIsEdited(t *testing.T) {
	x := open(t)
	x.Show(t, "sub/c.txt")
	x.Tree.SelectRow(x.row("a.txt"))
	x.Focus()
	if got := x.Tree.Selected().Path; got != x.At("sub/c.txt") || x.Regions.Focus() != regions.FocusExplorer || !x.Regions.Layout().SideShown {
		t.Errorf("%s is selected, the keys are in %v, layout %+v", got, x.Regions.Focus(), x.Regions.Layout())
	}
}
