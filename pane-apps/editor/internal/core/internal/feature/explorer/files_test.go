package explorer_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// treeWith is the tree of a new folder with dir/in.txt and top.txt in it. The
// rows are dir and top.txt.
func treeWith(t *testing.T) (tree *explorer.Tree, root string) {
	t.Helper()
	root = t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"dir/in.txt", "top.txt"} {
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return explorer.New(root), root
}

func asked(t *testing.T, outs []explorer.Outcome) explorer.Ask {
	t.Helper()
	if len(outs) == 1 {
		if q, ok := outs[0].(explorer.Ask); ok {
			return q
		}
	}
	t.Fatalf("got %#v, want a question", outs)
	panic("unreachable")
}

func same(t *testing.T, got []explorer.Outcome, want ...explorer.Outcome) {
	t.Helper()
	// %+v writes the text of the messages, whose values cannot be compared
	if got, want := fmt.Sprintf("%T %+v", got, got), fmt.Sprintf("%T %+v", want, want); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func names(tree *explorer.Tree) []string {
	var out []string
	for _, n := range tree.Flat() {
		out = append(out, n.Name)
	}
	return out
}

// A symbolic link to a folder opens as the folder does.
func TestLinkToAFolder(t *testing.T) {
	root, to := t.TempDir(), t.TempDir()
	if err := os.Symlink(to, filepath.Join(root, "link")); err != nil {
		t.Skip("no symbolic links here")
	}
	if nodes := explorer.New(root).Flat(); len(nodes) != 1 || !nodes[0].IsDir() {
		t.Errorf("the link is not a folder: %+v", nodes)
	}
}

func TestCreateFile(t *testing.T) {
	tree, root := treeWith(t)
	if q := asked(t, tree.NewFileAtRoot()); q.Initial != root+"/" || !dicttest.Is(q.Question, dict.Dict.NewFile) {
		t.Errorf("at the root: %+v", q)
	}
	q := asked(t, tree.NewFileHere())
	if q.Initial != filepath.Join(root, "dir")+"/" {
		t.Errorf("here: %+v", q)
	}
	same(t, tree.Answered(q, " "))
	same(t, tree.Answered(q, q.Initial))
	made := filepath.Join(root, "sub", "new.txt")
	same(t, tree.Answered(q, " sub/new.txt "), explorer.Open{Path: made})
	if !exists(made) {
		t.Error("the file was not made")
	}
	if got := names(tree); !reflect.DeepEqual(got, []string{"dir", "sub", "top.txt"}) {
		t.Errorf("rows = %v", got)
	}

	// a file that exists is only opened
	top := filepath.Join(root, "top.txt")
	os.WriteFile(top, []byte("kept\n"), 0o644)
	same(t, tree.CreateFile("top.txt"), explorer.Open{Path: top})
	if b, _ := os.ReadFile(top); string(b) != "kept\n" {
		t.Errorf("the file was written: %q", b)
	}

	outs := tree.CreateFile("top.txt/x")
	if n, ok := outs[0].(explorer.Notice); len(outs) != 1 || !ok || !n.Bad {
		t.Errorf("under a file: %#v", outs)
	}
}

func TestCreateFolder(t *testing.T) {
	tree, root := treeWith(t)
	q := asked(t, tree.NewFolderHere())
	if q.Initial != filepath.Join(root, "dir")+"/" || !dicttest.Is(q.Question, dict.Dict.NewFolder) {
		t.Errorf("%+v", q)
	}
	same(t, tree.Answered(q, ""))
	same(t, tree.Answered(q, q.Initial+"deep"))
	if n := tree.Selected(); n == nil || n.Path != filepath.Join(root, "dir", "deep") || !n.IsDir() {
		t.Errorf("the cursor is on %+v", n)
	}
}

// The files are renamed on disk first; the tree follows once the editor has
// moved the open files along.
func TestRename(t *testing.T) {
	tree, root := treeWith(t)
	top, dir := filepath.Join(root, "top.txt"), filepath.Join(root, "dir")
	tree.Reveal(top)
	q := asked(t, tree.Rename())
	if q.Initial != top || !dicttest.Is(q.Question, dict.Dict.NewName) {
		t.Errorf("%+v", q)
	}
	tree.Reveal(dir) // the question stays about the entry it was asked for
	same(t, tree.Answered(q, ""))
	same(t, tree.Answered(q, top))
	same(t, tree.Answered(q, "dir"), explorer.Notice{Msg: msg.T1(dict.Dict.Exists, "dir"), Bad: true})
	if !exists(top) {
		t.Fatal("renamed too early")
	}
	to := filepath.Join(root, "moved.txt")
	r := explorer.Renamed{From: top, To: to}
	same(t, tree.Answered(q, "moved.txt"), r)
	if exists(top) || !exists(to) {
		t.Error("not renamed on disk")
	}
	same(t, tree.ShowRenamed(r), explorer.Notice{Msg: msg.T1(dict.Dict.Renamed, "moved.txt"), Bad: false})
	if n := tree.Selected(); n == nil || n.Path != to {
		t.Errorf("the cursor is on %+v", n)
	}
}

func TestDelete(t *testing.T) {
	tree, root := treeWith(t)
	dir := filepath.Join(root, "dir")
	outs := tree.Delete()
	if len(outs) != 1 {
		t.Fatalf("got %#v, want a question", outs)
	}
	q, ok := outs[0].(explorer.Confirm)
	if !ok || !dicttest.Is(q.Question, dict.Dict.DeleteAsk) || !dicttest.Is(q.Yes, dict.Dict.ConfirmDelete) || !dicttest.Is(q.No, dict.Dict.ConfirmKeep) {
		t.Fatalf("got %#v, want a question", outs)
	}
	if want := msg.T1(dict.Dict.DeleteAsk, "dir").String(); q.Question.String() != want {
		t.Errorf("asks %q, want %q", q.Question, want)
	}
	if !exists(dir) {
		t.Fatal("deleted without a yes")
	}
	tree.Reveal(filepath.Join(root, "top.txt")) // the question stays about the entry it was asked for
	same(t, tree.Confirmed(q), explorer.Notice{Msg: msg.T1(dict.Dict.Deleted, "dir"), Bad: false})
	if exists(dir) || !reflect.DeepEqual(names(tree), []string{"top.txt"}) {
		t.Errorf("not deleted: rows = %v", names(tree))
	}
}

// With no entry under the cursor there is nothing to act on, and new entries go
// to the root.
func TestEmptyTree(t *testing.T) {
	root := t.TempDir()
	tree := explorer.New(root)
	for _, outs := range [][]explorer.Outcome{tree.Rename(), tree.Delete(), tree.OpenSelected(), tree.PeekSelected()} {
		same(t, outs)
	}
	if q := asked(t, tree.NewFileHere()); q.Initial != root+"/" {
		t.Errorf("%+v", q)
	}
	same(t, tree.Click(0, false), explorer.Focus{})
}
