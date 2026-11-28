package server

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/rpc"
)

// waitCwd は、ターミナル id のシェルの cwd が dir になるまで待つ（serve が見回りで読むまで）。
func waitCwd(t *testing.T, srv *Server, id, dir string) {
	t.Helper()
	waitFor(t, "cwd "+dir, func() bool { return primaryCwd(t, srv, id) == dir })
}

func focusPane(t *testing.T, c *rpc.Conn, ws, pane string) {
	t.Helper()
	if err := c.Call(context.Background(), "pane.focus", map[string]any{"workspaceId": ws, "pane": pane}, nil); err != nil {
		t.Fatalf("pane.focus %s: %v", pane, err)
	}
}

// session.hello の capabilities に、pane.focus を受けられる印がある。
func TestHelloHasPaneFocus(t *testing.T) {
	_, sock := start(t)
	c := dial(t, sock)
	var r struct {
		Capabilities []string `json:"capabilities"`
	}
	if err := c.Call(context.Background(), "session.hello", hello(Protocol.Major), &r); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(r.Capabilities, CapPaneFocus) {
		t.Errorf("capabilities: %v", r.Capabilities)
	}
}

// 2 つのペインが別々のリポジトリにいるとき、フォルダ（File tree の根・名前）は、フォーカスしているペインのものになる。
// pane.focus でフォーカスを移すと、返事の前に workspace.changed で切り替わり、ツリーも新しいフォルダのものを返す。
func TestFolderFollowsFocusedPane(t *testing.T) {
	needCwd(t)
	home := normalizePath(t.TempDir())
	t.Setenv("HOME", home)
	repo, _ := project(t)
	repo2, sub2 := project(t)
	write(t, filepath.Join(repo, "one.txt"), "1")
	write(t, filepath.Join(repo2, "two.txt"), "2")
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	id, primary := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	cd(t, c, primary, repo)
	cd(t, c, split, sub2)
	waitCwd(t, srv, primary, repo)
	waitCwd(t, srv, split, sub2)

	// まだ知らされていない間は、配置の最初のターミナルのペイン（ここではプライマリ）
	waitFor(t, "folder of the first pane", func() bool { return folderOfWS(t, c, id) == repo })
	if x := listWS(t, c).find(id); x.Focused != "" {
		t.Errorf("focused before pane.focus: %q", x.Focused)
	}

	focusPane(t, c, id, split)
	x := listWS(t, c).find(id)
	if x.Folder == nil || *x.Folder != repo2 || x.Name == nil || *x.Name != filepath.Base(repo2) || x.Focused != split {
		t.Fatalf("after focusing the split pane: folder %v name %v focused %q", x.Folder, x.Name, x.Focused)
	}
	var told bool
	for _, raw := range nt.all("workspace.changed") {
		var m struct{ Updated []wsInfo }
		json.Unmarshal(*raw, &m)
		for _, u := range m.Updated {
			told = told || (u.ID == id && u.Folder != nil && *u.Folder == repo2 && u.Focused == split)
		}
	}
	if !told {
		t.Error("no workspace.changed with the folder of the focused pane")
	}
	var l tList
	if err := call(t, c, "tree.list", map[string]any{"workspaceId": id, "path": ""}, &l); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(names(l), "two.txt") || slices.Contains(names(l), "one.txt") {
		t.Errorf("tree of the focused pane: %v", names(l))
	}

	// フォーカスしていないペインの cd は、フォルダを変えない
	cd(t, c, primary, home)
	waitCwd(t, srv, primary, home)
	if f := folderOfWS(t, c, id); f != repo2 {
		t.Errorf("cd in a pane without the focus changed the folder: %s", f)
	}

	focusPane(t, c, id, primary)
	if f := folderOfWS(t, c, id); f != home {
		t.Errorf("after focusing the primary: %s", f)
	}

	// フォーカスしていたペインが閉じたら、忘れて、残ったペインのフォルダになる
	focusPane(t, c, id, split)
	if err := c.Call(context.Background(), "term.close", map[string]any{"termId": split}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "folder after closing the focused pane", func() bool {
		x := listWS(t, c).find(id)
		return x.Focused == "" && x.Folder != nil && *x.Folder == home
	})

	// 無いペイン・無いワークスペースは not_found
	for _, p := range []map[string]any{{"workspaceId": id, "pane": "t999"}, {"workspaceId": "wnone", "pane": primary}} {
		if err := c.Call(context.Background(), "pane.focus", p, nil); rpcCode(err) != rpc.CodeNotFound {
			t.Errorf("pane.focus %v: %v", p, err)
		}
	}
	// 別のワークスペースのペインも not_found
	other, _ := createWS(t, c)
	if err := c.Call(context.Background(), "pane.focus", map[string]any{"workspaceId": other, "pane": primary}, nil); rpcCode(err) != rpc.CodeNotFound {
		t.Errorf("pane.focus with a pane of another workspace: %v", err)
	}
}

// 新しいシェルは、頼んだペインのシェルの cwd で始まる：分割（term.create の split.target）は分けるペイン、
// split の無い term.create と、今のタブから作る新しいタブ（workspace.create の from）は、フォーカスしているペイン。
func TestNewShellStartsInCwdOfAskedPane(t *testing.T) {
	needCwd(t)
	home := normalizePath(t.TempDir())
	t.Setenv("HOME", home)
	_, sub := project(t)
	_, sub2 := project(t)
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	id, primary := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": primary, "dir": "right"}})
	if got := primaryCwd(t, srv, split); got != home {
		t.Fatalf("split of a pane in ~ starts in %q", got)
	}
	cd(t, c, primary, sub)
	cd(t, c, split, sub2)
	waitCwd(t, srv, primary, sub)
	waitCwd(t, srv, split, sub2)

	a := createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": split, "dir": "down"}})
	if got := primaryCwd(t, srv, a); got != sub2 {
		t.Errorf("split of the split pane starts in %q, want %q", got, sub2)
	}
	b := createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": primary, "dir": "down"}})
	if got := primaryCwd(t, srv, b); got != sub {
		t.Errorf("split of the primary starts in %q, want %q", got, sub)
	}

	focusPane(t, c, id, split)
	d := createTerm(t, c, map[string]any{"workspaceId": id})
	if got := primaryCwd(t, srv, d); got != sub2 {
		t.Errorf("a pane without a target starts in %q, want the cwd of the focused pane %q", got, sub2)
	}
	// from は dir より先に使う（dir は、from を知らない古い serve のためのもの）
	_, p2, err := createWith(t, c, map[string]any{"from": id, "dir": home})
	if err != nil {
		t.Fatal(err)
	}
	if got := primaryCwd(t, srv, p2); got != sub2 {
		t.Errorf("a tab made from this tab starts in %q, want %q", got, sub2)
	}
	// from のワークスペースが無ければ dir
	_, p3, err := createWith(t, c, map[string]any{"from": "wnone", "dir": sub})
	if err != nil {
		t.Fatal(err)
	}
	if got := primaryCwd(t, srv, p3); got != sub {
		t.Errorf("a tab made from a missing tab starts in %q, want dir %q", got, sub)
	}
}

// 見回りを待たずに、cd した直後に分けても、そのペインの今の cwd で始まる（頼まれたときに OS から読み直す）。
func TestSplitReadsCwdOfAskedPaneAgain(t *testing.T) {
	needCwd(t)
	home := normalizePath(t.TempDir())
	t.Setenv("HOME", home)
	_, sub := project(t)
	// 見回りを止めておく（起動のときの 1 回のあとは、ほぼ読まない）
	srv, sock := startWith(t, func(o *Options) { o.CwdInterval = 1 << 40 })
	c, _ := termClient(t, sock)
	id, primary := createWS(t, c)
	cd(t, c, primary, sub)
	tm, _ := srv.terms.get(primary)
	waitFor(t, "shell moved", func() bool {
		tm.mu.Lock()
		pid := tm.pid
		tm.mu.Unlock()
		d, _ := shellCwd(pid)
		return d == sub
	})
	a := createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": primary, "dir": "right"}})
	if got := primaryCwd(t, srv, a); got != sub {
		t.Errorf("starts in %q, want %q", got, sub)
	}
}

func TestFocusSource(t *testing.T) {
	terms := map[string]bool{"t1": true, "t2": true, "t3": true}
	isTerm := func(id string) bool { return terms[id] }
	tree := &layoutNode{Dir: dirRight, Ratio: 0.5, A: leaf("x1"), B: &layoutNode{Dir: dirDown, Ratio: 0.5, A: leaf("t3"), B: leaf("t1")}}
	for _, tc := range []struct {
		name, focus, primary, want string
		layout                     *layoutNode
	}{
		{"the focused terminal", "t2", "t1", "t2", tree},
		{"nothing told: the first terminal of the layout", "", "t1", "t3", tree},
		{"the focused pane is gone", "t9", "t1", "t3", tree},
		{"no layout yet: the primary", "", "t1", "t1", nil},
		{"no terminal", "", "t9", "", leaf("x1")},
	} {
		if got := focusSource(tc.focus, tc.layout, tc.primary, isTerm); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// 保存する形（版 2）と、版 1 の読み方。
func TestLoadStateVersions(t *testing.T) {
	dir := t.TempDir()
	load := func(data string) ([]savedWS, error) {
		p := filepath.Join(dir, "workspaces.json")
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return loadState(p)
	}
	if l, err := load(`{"version":1,"workspaces":[{"id":"w1","folder":"/a"}]}`); err != nil || len(l) != 1 || l[0].Folder != "/a" {
		t.Errorf("version 1: %+v %v", l, err)
	}
	v2 := `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1","cwd":"/a"},{"id":"t4","cwd":"/b"}],` +
		`"layout":{"dir":"right","ratio":0.3,"a":{"pane":"t1"},"b":{"pane":"t4"}},"focus":"t4"}]}`
	l, err := load(v2)
	if err != nil || len(l) != 1 || len(l[0].Panes) != 2 || l[0].Panes[1].Cwd != "/b" || l[0].Focus != "t4" || l[0].Layout == nil {
		t.Fatalf("version 2: %+v %v", l, err)
	}
	for name, bad := range map[string]string{
		"version 3":        `{"version":3,"workspaces":[]}`,
		"relative cwd":     `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1","cwd":"a"}]}]}`,
		"pane without id":  `{"version":2,"workspaces":[{"id":"w1","panes":[{"cwd":"/a"}]}]}`,
		"same pane twice":  `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1"},{"id":"t1"}]}]}`,
		"broken layout":    `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1"}],"layout":{"dir":"right"}}]}`,
		"unknown property": `{"version":2,"workspaces":[{"id":"w1","nope":1}]}`,
	} {
		if _, err := load(bad); err == nil {
			t.Errorf("%s: read without an error", name)
		}
	}
}

func TestLayoutRemap(t *testing.T) {
	tree := &layoutNode{Dir: dirRight, Ratio: 0.3, A: leaf("t1"), B: &layoutNode{Dir: dirDown, Ratio: 0.6, A: leaf("t4"), B: leaf("t7")}}
	got := layoutRemap(tree, map[string]string{"t1": "t2", "t7": "t3"})
	want := &layoutNode{Dir: dirRight, Ratio: 0.3, A: leaf("t2"), B: leaf("t3")}
	if !layoutEqual(got, want) {
		g, _ := json.Marshal(got)
		t.Errorf("remap: %s", g)
	}
	if layoutRemap(tree, nil) != nil || layoutRemap(nil, map[string]string{"t1": "t2"}) != nil {
		t.Error("remap of nothing must be nil")
	}
}

// ツリーの「ここへ移動」（term.cd に workspaceId を付ける）は、フォーカスしているターミナルのペインに打つ。
// そのシェルが cd して、フォルダが切り替わる。
func TestTermCdGoesToFocusedPane(t *testing.T) {
	needCwd(t)
	home := normalizePath(t.TempDir())
	t.Setenv("HOME", home)
	repo, sub := project(t)
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	id, primary := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	focusPane(t, c, id, split)
	if err := call(t, c, "term.cd", map[string]any{"termId": primary, "workspaceId": id, "path": sub}, nil); err != nil {
		t.Fatal(err)
	}
	waitCwd(t, srv, split, sub)
	waitFor(t, "folder", func() bool { return folderOfWS(t, c, id) == repo })
	if got := primaryCwd(t, srv, primary); got != home {
		t.Errorf("the primary moved to %q", got)
	}
	if err := call(t, c, "term.cd", map[string]any{"termId": primary, "workspaceId": "wnone", "path": sub}, nil); rpcCode(err) != rpc.CodeNotFound {
		t.Errorf("term.cd with a missing workspace: %v", err)
	}
}
