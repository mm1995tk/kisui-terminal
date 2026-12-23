package server

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

// waitCwd は、ターミナル id のシェルの cwd が dir になるまで待つ（serve が見回りで読むまで）。
func waitCwd(t *testing.T, srv *Server, id, dir string) {
	t.Helper()
	waitFor(t, "cwd "+dir, func() bool { return termCwd(t, srv, id) == dir })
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
	id, first := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	cd(t, c, first, repo)
	cd(t, c, split, sub2)
	waitCwd(t, srv, first, repo)
	waitCwd(t, srv, split, sub2)

	// まだ知らされていない間は、配置の最初のターミナルのペイン（ここでは最初のターミナル）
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
	cd(t, c, first, home)
	waitCwd(t, srv, first, home)
	if f := folderOfWS(t, c, id); f != repo2 {
		t.Errorf("cd in a pane without the focus changed the folder: %s", f)
	}

	focusPane(t, c, id, first)
	if f := folderOfWS(t, c, id); f != home {
		t.Errorf("after focusing the first: %s", f)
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
	for _, p := range []map[string]any{{"workspaceId": id, "pane": "t999"}, {"workspaceId": "wnone", "pane": first}} {
		if err := c.Call(context.Background(), "pane.focus", p, nil); rpcCode(err) != rpc.CodeNotFound {
			t.Errorf("pane.focus %v: %v", p, err)
		}
	}
	// 別のワークスペースのペインも not_found
	other, _ := createWS(t, c)
	if err := c.Call(context.Background(), "pane.focus", map[string]any{"workspaceId": other, "pane": first}, nil); rpcCode(err) != rpc.CodeNotFound {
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
	id, first := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": first, "dir": "right"}})
	if got := termCwd(t, srv, split); got != home {
		t.Fatalf("split of a pane in ~ starts in %q", got)
	}
	cd(t, c, first, sub)
	cd(t, c, split, sub2)
	waitCwd(t, srv, first, sub)
	waitCwd(t, srv, split, sub2)

	a := createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": split, "dir": "down"}})
	if got := termCwd(t, srv, a); got != sub2 {
		t.Errorf("split of the split pane starts in %q, want %q", got, sub2)
	}
	b := createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": first, "dir": "down"}})
	if got := termCwd(t, srv, b); got != sub {
		t.Errorf("split of the first starts in %q, want %q", got, sub)
	}

	focusPane(t, c, id, split)
	d := createTerm(t, c, map[string]any{"workspaceId": id})
	if got := termCwd(t, srv, d); got != sub2 {
		t.Errorf("a pane without a target starts in %q, want the cwd of the focused pane %q", got, sub2)
	}
	// from は dir より先に使う（dir は、from を知らない古い serve のためのもの）
	_, p2, err := createWith(t, c, map[string]any{"from": id, "dir": home})
	if err != nil {
		t.Fatal(err)
	}
	if got := termCwd(t, srv, p2); got != sub2 {
		t.Errorf("a tab made from this tab starts in %q, want %q", got, sub2)
	}
	// from のワークスペースが無ければ dir
	_, p3, err := createWith(t, c, map[string]any{"from": "wnone", "dir": sub})
	if err != nil {
		t.Fatal(err)
	}
	if got := termCwd(t, srv, p3); got != sub {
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
	id, first := createWS(t, c)
	cd(t, c, first, sub)
	tm, _ := srv.terms.get(first)
	waitFor(t, "shell moved", func() bool {
		tm.mu.Lock()
		pid := tm.pid
		tm.mu.Unlock()
		d, _ := shellCwd(pid)
		return d == sub
	})
	a := createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": first, "dir": "right"}})
	if got := termCwd(t, srv, a); got != sub {
		t.Errorf("starts in %q, want %q", got, sub)
	}
}

func TestFocusSource(t *testing.T) {
	terms := map[string]bool{"t1": true, "t2": true, "t3": true}
	isTerm := func(id string) bool { return terms[id] }
	tree := &layoutNode{
		Dir:   dirRight,
		Ratio: 0.5,
		A:     leaf("x1"),
		B: &layoutNode{
			Dir:   dirDown,
			Ratio: 0.5,
			A:     leaf("t3"),
			B:     leaf("t1"),
			Pane:  "",
		},
		Pane: "",
	}
	for _, tc := range []struct {
		name, focus, want string
		layout            *layoutNode
	}{
		{"the focused terminal", "t2", "t2", tree},
		{"nothing told: the first terminal of the layout", "", "t3", tree},
		{"the focused pane is gone", "t9", "t3", tree},
		{"no terminal", "", "", leaf("x1")},
	} {
		if got := focusSource(tc.focus, tc.layout, isTerm); got != tc.want {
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
	tree := &layoutNode{
		Dir:   dirRight,
		Ratio: 0.3,
		A:     leaf("t1"),
		B: &layoutNode{
			Dir:   dirDown,
			Ratio: 0.6,
			A:     leaf("t4"),
			B:     leaf("t7"),
			Pane:  "",
		},
		Pane: "",
	}
	got := layoutRemap(tree, map[string]string{"t1": "t2", "t7": "t3"})
	want := &layoutNode{
		Dir:   dirRight,
		Ratio: 0.3,
		A:     leaf("t2"),
		B:     leaf("t3"),
		Pane:  "",
	}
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
	id, first := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	focusPane(t, c, id, split)
	if err := call(t, c, "term.cd", map[string]any{"termId": first, "workspaceId": id, "path": sub}, nil); err != nil {
		t.Fatal(err)
	}
	waitCwd(t, srv, split, sub)
	waitFor(t, "folder", func() bool { return folderOfWS(t, c, id) == repo })
	if got := termCwd(t, srv, first); got != home {
		t.Errorf("the first moved to %q", got)
	}
	if err := call(t, c, "term.cd", map[string]any{"termId": first, "workspaceId": "wnone", "path": sub}, nil); rpcCode(err) != rpc.CodeNotFound {
		t.Errorf("term.cd with a missing workspace: %v", err)
	}
}

// フォーカスを移してフォルダが替わると、git の印は移った先のリポジトリのものだけになる。前のフォルダとの差は、
// git.changed でも tree.changed でも送らない（Window は workspace.changed でフォルダが替わったのを知り、取り直す）。
func TestGitMarksAndWatchFollowFocusedPane(t *testing.T) {
	needCwd(t)
	t.Setenv("HOME", normalizePath(t.TempDir()))
	repo := func(file string) string {
		root := normalizePath(t.TempDir())
		gitInit(t, root)
		write(t, filepath.Join(root, file), "1")
		write(t, filepath.Join(root, "dir-of-"+file, "x"), "1")
		gitDo(t, root, "add", ".")
		gitDo(t, root, "commit", "-qm", "init")
		write(t, filepath.Join(root, file), "2")
		return root
	}
	repoA, repoB := repo("a.txt"), repo("b.txt")
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	id, first := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	cd(t, c, first, repoA)
	cd(t, c, split, repoB)
	waitCwd(t, srv, first, repoA)
	waitCwd(t, srv, split, repoB)
	fakeShjGit(t, sock, first, repoA)
	fakeShjGit(t, sock, split, repoB)
	focusPane(t, c, id, first)
	waitFor(t, "folder a", func() bool { return folderOfWS(t, c, id) == repoA })

	type status struct {
		Marks map[string]string `json:"marks"`
	}
	marksOf := func() map[string]string {
		t.Helper()
		var st status
		if err := call(t, c, "git.status", map[string]any{"workspaceId": id}, &st); err != nil {
			t.Fatal(err)
		}
		return st.Marks
	}
	waitFor(t, "marks of the first repository", func() bool { m := marksOf(); return len(m) == 1 && m["a.txt"] == "M" })
	// ルートを見張らせる（2 つのリポジトリは、ルートの中身が違う）
	if err := call(t, c, "tree.watch", map[string]any{"workspaceId": id, "paths": []string{""}}, nil); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	git, tree := len(nt.all("git.changed")), len(nt.all("tree.changed"))

	// フォーカスを移す。見回り（ツリー 20ms・git 50ms）が何度か回る間、差は送られない
	focusPane(t, c, id, split)
	time.Sleep(300 * time.Millisecond)
	if n := len(nt.all("git.changed")); n != git {
		t.Errorf("git.changed was sent for the change of the folder (x%d)", n-git)
	}
	if n := len(nt.all("tree.changed")); n != tree {
		t.Errorf("tree.changed was sent for the change of the folder (x%d)", n-tree)
	}
	if m := marksOf(); len(m) != 1 || m["b.txt"] != "M" {
		t.Errorf("marks after moving the focus: %v", m)
	}
	// 移った先の変化は、今までどおり届く（見張りは新しいフォルダを基準にしている）
	write(t, filepath.Join(repoB, "new.txt"), "")
	waitFor(t, "tree.changed in the new folder", func() bool { return len(nt.all("tree.changed")) > tree })
	waitFor(t, "git.changed in the new folder", func() bool { return len(nt.all("git.changed")) > git })

	// 戻しても同じ
	focusPane(t, c, id, first)
	if m := marksOf(); len(m) != 1 || m["a.txt"] != "M" {
		t.Errorf("marks after moving the focus back: %v", m)
	}
}

// pane.cwd は、頼んだペインのシェルの今の cwd を、見回りを待たずに答える（#610）。pane が無ければ、フォーカスしているペイン。
// 無いペイン・別のワークスペースのペイン・無いワークスペースは not_found（ほかのペインの cwd では答えない）。
func TestPaneCwd(t *testing.T) {
	needCwd(t)
	home := normalizePath(t.TempDir())
	t.Setenv("HOME", home)
	_, sub := project(t)
	_, sub2 := project(t)
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	cd(t, c, first, sub)
	cd(t, c, split, sub2)
	waitCwd(t, srv, first, sub)
	waitCwd(t, srv, split, sub2)
	cwd := func(p map[string]any) (string, error) {
		var r struct {
			Cwd string `json:"cwd"`
		}
		err := c.Call(context.Background(), "pane.cwd", p, &r)
		return r.Cwd, err
	}
	for _, tc := range []struct {
		pane, want string
	}{{first, sub}, {split, sub2}} {
		if got, err := cwd(map[string]any{"workspaceId": id, "pane": tc.pane}); err != nil || got != tc.want {
			t.Errorf("pane %s: %q, %v, want %q", tc.pane, got, err, tc.want)
		}
	}
	// pane が無ければ、フォーカスしているペイン
	focusPane(t, c, id, split)
	if got, err := cwd(map[string]any{"workspaceId": id}); err != nil || got != sub2 {
		t.Errorf("without pane: %q, %v, want %q", got, err, sub2)
	}
	other, _ := createWS(t, c)
	for _, p := range []map[string]any{
		{"workspaceId": id, "pane": "t999"},
		{"workspaceId": "wnone", "pane": first},
		{"workspaceId": other, "pane": first},
	} {
		if _, err := cwd(p); rpcCode(err) != rpc.CodeNotFound {
			t.Errorf("pane.cwd %v: %v", p, err)
		}
	}
	if _, err := cwd(map[string]any{"pane": first}); rpcCode(err) != rpc.CodeInvalidParams {
		t.Errorf("without workspaceId: %v", err)
	}
	// シェルが動いているのに今読めないとき（ここでは、無いプロセスの番号にして読めなくする）は、前に読めた値では答えずに not_found
	tm, err := srv.terms.get(first)
	if err != nil {
		t.Fatal(err)
	}
	tm.mu.Lock()
	pid := tm.pid
	tm.pid = 1 << 30
	tm.mu.Unlock()
	_, err = cwd(map[string]any{"workspaceId": id, "pane": first})
	tm.mu.Lock()
	tm.pid = pid
	tm.mu.Unlock()
	if rpcCode(err) != rpc.CodeNotFound {
		t.Errorf("pane.cwd while the cwd cannot be read: %v", err)
	}
}

// シェルの cwd の外のフォルダを開いた shj（`shj coneko-term` のように引数でフォルダを渡したもの）が名乗ると、フォルダ（File tree の根）は
// shj が開いたフォルダになる。shj が終われば、シェルの cwd に戻る。Root を送らない古い shj では cwd のまま。
func TestFolderFollowsShjRoot(t *testing.T) {
	needCwd(t)
	t.Setenv("HOME", normalizePath(t.TempDir()))
	parent := normalizePath(t.TempDir())
	repo, _ := project(t)
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	cd(t, c, first, parent)
	waitCwd(t, srv, first, parent)
	waitFor(t, "folder of the shell", func() bool { return folderOfWS(t, c, id) == parent })

	r, old := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   first,
		Socket:   "/run/old.sock",
		PID:      10,
		Protocol: 0,
		Root:     "",
	})
	if !r.OK {
		t.Fatalf("reply: %+v", r)
	}
	if f := folderOfWS(t, c, id); f != parent {
		t.Errorf("a shj without root changed the folder: %s", f)
	}
	old.Close()
	waitFor(t, "old shj gone", func() bool { return primaryShjOf(t, c, id) == nil })

	r, conn := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   first,
		Socket:   "/run/a.sock",
		PID:      11,
		Root:     repo,
		Protocol: 0,
	})
	if !r.OK {
		t.Fatalf("reply: %+v", r)
	}
	x := listWS(t, c).find(id)
	if x.Folder == nil || *x.Folder != repo || x.Kind == nil || *x.Kind != "git" {
		t.Fatalf("folder with the shj: %v kind %v", x.Folder, x.Kind)
	}

	conn.Close()
	waitFor(t, "folder back to the shell", func() bool { return folderOfWS(t, c, id) == parent })
}
