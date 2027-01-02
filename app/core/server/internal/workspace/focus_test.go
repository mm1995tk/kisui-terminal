package workspace_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// フォルダは、最後にフォーカスしていたターミナルのもの。知らされていない・そのターミナルがもう無いなら、最初のターミナルのもの。
func TestFolderOfFocusedTerminal(t *testing.T) {
	t.Setenv("HOME", "/h")
	one, two := workspace.NormalizePath(t.TempDir()), workspace.NormalizePath(t.TempDir())
	h := newFakeWSHost()
	w := workspace.New(h.deps())
	id, first, err := w.Create("", one, "", false, workspace.TabCommand{PaneID: "", Argv: nil, Env: nil, Name: "", Shell: "", CloseOnExit: false, Ancestors: nil})
	if err != nil {
		t.Fatal(err)
	}
	p, perr := w.CreatePane(workspace.SplitParams{Target: first, Dir: "right"}, nil, workspace.PaneStart{
		ID: "", Cols: 80, Rows: 24, Dir: two, WorkspaceID: id, Shell: "", Env: nil, Argv: nil, KeepOnExit: false, Name: "", Ancestors: nil, Proxy: false,
	})
	if perr != nil {
		t.Fatal(perr)
	}
	want := func(what, dir string) {
		t.Helper()
		if got := str(infoOf(w, id).Folder); got != dir {
			t.Errorf("%s: the folder is %q, want %q", what, got, dir)
		}
	}
	want("nothing told", one)
	if err := w.FocusPane(id, p.ID); err != nil {
		t.Fatal(err)
	}
	want("the second terminal has the focus", two)
	w.CloseTerminal(p.ID)
	want("the focused terminal is gone", one)
}

// 保存する形（版 2）と、版 1 の読み方。
func TestLoadStateVersions(t *testing.T) {
	dir := t.TempDir()
	file := func(data string) string {
		p := filepath.Join(dir, "workspaces.json")
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if l, err := workspace.LoadState(file(`{"version":1,"workspaces":[{"id":"w1","folder":"/a"}]}`)); err != nil || len(l) != 1 || l[0].Folder != "/a" {
		t.Errorf("version 1: %+v %v", l, err)
	}
	v2 := `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1","cwd":"/a"},{"id":"t4","cwd":"/b"}],` +
		`"layout":{"dir":"right","ratio":0.3,"a":{"pane":"t1"},"b":{"pane":"t4"}},"focus":"t4"}]}`
	l, err := workspace.LoadState(file(v2))
	if err != nil || len(l) != 1 || len(l[0].Panes) != 2 || l[0].Panes[1].Cwd != "/b" || l[0].Focus != "t4" || l[0].Layout == nil {
		t.Fatalf("version 2: %+v %v", l, err)
	}
	for name, bad := range map[string]string{
		"version 3":        `{"version":3,"workspaces":[]}`,
		"relative cwd":     `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1","cwd":"a"}]}]}`,
		"pane without id":  `{"version":2,"workspaces":[{"id":"w1","panes":[{"cwd":"/a"}]}]}`,
		"same pane twice":  `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1"},{"id":"t1"}]}]}`,
		"unknown property": `{"version":2,"workspaces":[{"id":"w1","nope":1}]}`,
	} {
		if _, err := workspace.LoadState(file(bad)); err == nil {
			t.Errorf("%s: read without an error", name)
		}
	}
}
