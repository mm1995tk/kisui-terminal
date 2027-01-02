package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/server"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

func startFast(t *testing.T) (*testServer, string) {
	t.Helper()
	return startFastWith(t, nil)
}

func startFastWith(t *testing.T, mod func(*server.Options)) (*testServer, string) {
	t.Helper()
	return startWith(t, func(o *server.Options) {
		o.CwdInterval = 20 * time.Millisecond
		if mod != nil {
			mod(o)
		}
	})
}

// all は method の通知をすべて返す。
func (n *notes) all(method string) []*json.RawMessage {
	n.mu.Lock()
	defer n.mu.Unlock()
	var out []*json.RawMessage
	for _, m := range n.got {
		if m.Method == method {
			p := m.Params
			out = append(out, &p)
		}
	}
	return out
}

type wsList struct {
	Workspaces []workspace.Info `json:"workspaces"`
	Focus      *string          `json:"focus"`
}

// listWS は workspace.list の結果。
func listWS(t *testing.T, c *rpc.Conn) wsList {
	t.Helper()
	var l wsList
	if err := c.Call(context.Background(), "workspace.list", map[string]any{}, &l); err != nil {
		t.Fatal(err)
	}
	return l
}

// find は id のワークスペース。無ければ nil。
func (l wsList) find(id string) *workspace.Info {
	for i := range l.Workspaces {
		if l.Workspaces[i].ID == id {
			return &l.Workspaces[i]
		}
	}
	return nil
}

func cd(t *testing.T, c *rpc.Conn, term, dir string) {
	t.Helper()
	if err := c.Call(context.Background(), "term.input", map[string]any{"termId": term, "data": b64("cd '" + dir + "'\n")}, nil); err != nil {
		t.Fatal(err)
	}
}

// folderOfWS は id のワークスペースのフォルダ。未定なら ""。
func folderOfWS(t *testing.T, c *rpc.Conn, id string) string {
	t.Helper()
	x := listWS(t, c).find(id)
	if x == nil {
		t.Fatalf("no workspace %s", id)
	}
	if x.Folder == nil {
		return ""
	}
	return *x.Folder
}

// project は .git のあるフォルダ（pkg というサブフォルダ付き）。
func project(t *testing.T) (root, sub string) {
	t.Helper()
	root = workspace.NormalizePath(t.TempDir())
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	sub = filepath.Join(root, "pkg")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	return root, sub
}

func needCwd(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		return
	}
	if _, err := os.Readlink("/proc/self/cwd"); err != nil {
		t.Skipf("cannot read cwd: %v", err)
	}
}

// workspace.create はワークスペースと最初のターミナルをすぐ作る。シェルは start_dir（無ければ ~）で始まり、
// ~ で始まったときもフォルダは ~ になる（git なし）。
func TestWorkspaceCreateStartsInStartDir(t *testing.T) {
	home := workspace.NormalizePath(t.TempDir())
	t.Setenv("HOME", home)
	_, sock := startFast(t)
	c, nt := termClient(t, sock)
	id, first := createWS(t, c)

	l := listWS(t, c)
	x := l.find(id)
	if x == nil || x.Folder == nil || *x.Folder != home || x.Kind == nil || *x.Kind != "cwd" || x.Name == nil || len(x.Terms) != 1 || x.Terms[0] != first {
		t.Fatalf("workspace: %+v", x)
	}
	if l.Focus != nil {
		t.Errorf("create must not take the focus: %v", *l.Focus)
	}
	waitFor(t, "workspace.changed", func() bool { return len(nt.all("workspace.changed")) > 0 })

	var tl struct {
		Terms []struct {
			TermID      string `json:"termId"`
			Cwd         string `json:"cwd"`
			WorkspaceID string `json:"workspaceId"`
		} `json:"terms"`
	}
	if err := c.Call(context.Background(), "term.list", map[string]any{}, &tl); err != nil || len(tl.Terms) != 1 {
		t.Fatalf("terms: %+v %v", tl, err)
	}
	if tm := tl.Terms[0]; tm.TermID != first || tm.Cwd != home || tm.WorkspaceID != id {
		t.Errorf("the first terminal: %+v", tm)
	}
	// 新しい要求は新しいワークスペースを作る（同じフォルダでも）。
	id2, _ := createWS(t, c)
	if id2 == id || len(listWS(t, c).Workspaces) != 2 {
		t.Errorf("second workspace: %s %s", id, id2)
	}
}

// start_dir がプロジェクトの中なら、作ったときにフォルダが決まる。同じフォルダを指すワークスペースは
// 2 つ以上作れて、id はフォルダから作らない。
func TestWorkspaceStartDirInProjectAndSameFolder(t *testing.T) {
	root, sub := project(t)
	_, sock := startFastWith(t, func(o *server.Options) { o.StartDir = sub })
	c, _ := termClient(t, sock)
	a, _ := createWS(t, c)
	b, _ := createWS(t, c)
	l := listWS(t, c)
	if len(l.Workspaces) != 2 || a == b {
		t.Fatalf("workspaces: %+v", l)
	}
	for _, id := range []string{a, b} {
		x := l.find(id)
		if x == nil || x.Folder == nil || *x.Folder != root || *x.Kind != "git" || *x.Name != filepath.Base(root) {
			t.Errorf("workspace %s: %+v", id, x)
		}
	}
}

// フォーカスしているターミナルが別のフォルダへ cd したら、ワークスペースのフォルダが切り替わる（新しいワークスペースは
// 増えず、id も変わらない）。~ と / へ移ると、そこに切り替わる。同じフォルダの中で移っても、
// 切り替えない。フォーカスしていないターミナルの cd は何も起こさない（ここでは、配置の最初のターミナルがフォーカスの元）。
func TestWorkspaceFollowsFocusedCd(t *testing.T) {
	needCwd(t)
	home := workspace.NormalizePath(t.TempDir())
	t.Setenv("HOME", home)
	repo, sub := project(t)
	repo2, _ := project(t)
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	id, first := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	if err := c.Call(ctx, "workspace.focus", map[string]any{"id": id}, nil); err != nil {
		t.Fatal(err)
	}

	// フォーカスしていないターミナルの cd は何もしない。
	cd(t, c, split, repo)
	time.Sleep(200 * time.Millisecond)
	if f := folderOfWS(t, c, id); f != home {
		t.Fatalf("a split terminal's cd changed the folder: %s", f)
	}

	// フォーカスの元のターミナル（配置の最初）の cd でフォルダが決まる（サブフォルダからでも、.git のあるフォルダに）。
	cd(t, c, first, sub)
	waitFor(t, "folder", func() bool { return folderOfWS(t, c, id) == repo })
	if n := len(listWS(t, c).Workspaces); n != 1 {
		t.Fatalf("%d workspaces", n)
	}
	changed := len(nt.all("workspace.changed"))

	// 同じフォルダの中の cd では何も起きない。
	cd(t, c, first, repo)
	time.Sleep(200 * time.Millisecond)
	if len(nt.all("workspace.changed")) != changed {
		t.Errorf("cd inside the folder switched it")
	}

	// ~ と / へ移ると、そこに切り替わる（git なし）。
	for _, d := range []string{home, "/"} {
		cd(t, c, first, d)
		waitFor(t, "cwd "+d, func() bool {
			return srv.fake(first).State().Folder == workspace.NormalizePath(d)
		})
		want := workspace.NormalizePath(d)
		waitFor(t, "folder "+d, func() bool { return folderOfWS(t, c, id) == want })
		if x := listWS(t, c).find(id); x == nil || x.Kind == nil || *x.Kind != "cwd" {
			t.Fatalf("cd %s: %+v", d, x)
		}
	}

	// 別のプロジェクトへ cd すると切り替わる。
	cd(t, c, first, repo2)
	waitFor(t, "switch", func() bool { return folderOfWS(t, c, id) == repo2 })
	x := listWS(t, c).find(id)
	if x == nil || len(x.Terms) != 2 || x.Terms[0] != first || x.Terms[1] != split {
		t.Errorf("after switch: %+v", x)
	}
	var upd bool
	for _, raw := range nt.all("workspace.changed") {
		var m struct{ Updated []workspace.Info }
		json.Unmarshal(*raw, &m)
		for _, u := range m.Updated {
			upd = upd || (u.ID == id && u.Folder != nil && *u.Folder == repo2)
		}
	}
	if !upd {
		t.Error("no workspace.changed with the new folder")
	}
}

// 行き先を指すワークスペースがすでにあっても、まとめない。
func TestWorkspaceCdDoesNotMerge(t *testing.T) {
	needCwd(t)
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	repo, _ := project(t)
	_, sock := startFast(t)
	c, _ := termClient(t, sock)
	a, pa := createWS(t, c)
	b, _ := createWS(t, c)
	cd(t, c, pa, repo)
	waitFor(t, "a", func() bool { return folderOfWS(t, c, a) == repo })
	// b も同じフォルダへ。
	pb := listWS(t, c).find(b).Terms[0]
	cd(t, c, pb, repo)
	waitFor(t, "b", func() bool { return folderOfWS(t, c, b) == repo })
	if n := len(listWS(t, c).Workspaces); n != 2 {
		t.Errorf("%d workspaces, want 2", n)
	}
}

// workspace.close は、ターミナルを全部終わらせてワークスペースを消す。
func TestWorkspaceClose(t *testing.T) {
	root, _ := project(t)
	srv, sock := startFastWith(t, func(o *server.Options) { o.StartDir = root })
	c, nt := termClient(t, sock)
	ctx := context.Background()
	id, first := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	other, _ := createWS(t, c)

	if err := c.Call(ctx, "workspace.close", map[string]any{"id": "nope"}, nil); !isCode(err, rpc.CodeNotFound) {
		t.Errorf("unknown: %v", err)
	}
	if err := c.Call(ctx, "workspace.close", map[string]any{"id": id}, nil); err != nil {
		t.Fatal(err)
	}
	l := listWS(t, c)
	if l.find(id) != nil || l.find(other) == nil {
		t.Errorf("list: %+v", l)
	}
	for _, tm := range []string{first, split} {
		if srv.fake(tm) != nil {
			t.Errorf("terminal %s is still there", tm)
		}
	}
	waitFor(t, "removed", func() bool {
		for _, raw := range nt.all("workspace.changed") {
			var m struct{ Removed []string }
			if json.Unmarshal(*raw, &m); len(m.Removed) == 1 && m.Removed[0] == id {
				return true
			}
		}
		return false
	})
}

// プログラムが動いているターミナルがあれば、force が無い限り busy で断る（何も閉じない）。
func TestWorkspaceCloseBusyWhenProgramRuns(t *testing.T) {
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	ctx := context.Background()
	id, first := createWS(t, c)
	c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64("sleep 60\n")}, nil)
	tm := srv.fake(first)
	waitFor(t, "program running", func() bool { return running(tm) })
	// 閉じる前に聞くと、同じ理由が返り、何も閉じない
	if got := closeCheck(t, c, id); got != "running" {
		t.Errorf("closeCheck = %q", got)
	}
	err := c.Call(ctx, "workspace.close", map[string]any{"id": id}, nil)
	if !isCode(err, rpc.CodeBusy) {
		t.Fatalf("err = %v", err)
	}
	e := err.(*rpc.Error)
	var d struct{ Reason string }
	json.Unmarshal(e.Data, &d)
	if d.Reason != "running" || listWS(t, c).find(id) == nil {
		t.Fatalf("data %s, list %+v", e.Data, listWS(t, c))
	}
	if err := c.Call(ctx, "workspace.close", map[string]any{"id": id, "force": true}, nil); err != nil {
		t.Fatal(err)
	}
	if listWS(t, c).find(id) != nil {
		t.Error("force did not close")
	}
}

// closeCheck は workspace.closeCheck の返事の理由。
func closeCheck(t *testing.T, c *rpc.Conn, id string) string {
	t.Helper()
	var r struct{ Reason string }
	if err := c.Call(context.Background(), "workspace.closeCheck", map[string]any{"id": id}, &r); err != nil {
		t.Fatalf("workspace.closeCheck: %v", err)
	}
	return r.Reason
}

// 何も動いていなければ、workspace.closeCheck は理由を返さず、閉じもしない。無いワークスペースは not_found。
func TestWorkspaceCloseCheck(t *testing.T) {
	_, sock := startFast(t)
	c, _ := termClient(t, sock)
	id, _ := createWS(t, c)
	waitFor(t, "the shell is idle", func() bool { return closeCheck(t, c, id) == "" })
	if listWS(t, c).find(id) == nil {
		t.Error("closeCheck closed the workspace")
	}
	err := c.Call(context.Background(), "workspace.closeCheck", map[string]any{"id": "nope"}, nil)
	if !isCode(err, rpc.CodeNotFound) {
		t.Errorf("err = %v", err)
	}
}

// ターミナルが 1 つしか無いワークスペースは、そのシェルが終わると閉じる（#453。画面ではターミナルのタブが閉じる）。
// exit でも Ctrl+D（EOF）でも同じ。ほかのワークスペースは残り、保存した一覧（次の起動で作り直すもの）からも消える。
func TestWorkspaceClosesWhenLastShellExits(t *testing.T) {
	for name, input := range map[string]string{"exit": "exit\n", "ctrl+d": "\x04"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
			state := filepath.Join(t.TempDir(), "workspaces.json")
			srv, sock := startFastWith(t, func(o *server.Options) { o.StatePath = state })
			c, nt := termClient(t, sock)
			ctx := context.Background()
			id, first := createWS(t, c)
			other, _ := createWS(t, c)
			waitFor(t, "two saved", func() bool {
				l, err := workspace.LoadState(state)
				return err == nil && len(l) == 2
			})
			// シェルがプロンプトを出して入力を読むようになってから送る（Ctrl+D は、読む前に届くと EOF にならない）
			c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64("printf 'rea''dy\\n'\n")}, nil)
			waitFor(t, "shell reads", func() bool {
				out, _ := nt.output(t, first)
				return bytes.Contains(out, []byte("ready"))
			})
			c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64(input)}, nil)
			waitFor(t, "removed", func() bool {
				for _, raw := range nt.all("workspace.changed") {
					var m struct{ Removed []string }
					if json.Unmarshal(*raw, &m); len(m.Removed) == 1 && m.Removed[0] == id {
						return true
					}
				}
				return false
			})
			l := listWS(t, c)
			if l.find(id) != nil || l.find(other) == nil {
				t.Errorf("list: %+v", l)
			}
			if srv.fake(first) != nil {
				t.Error("the terminal of the closed workspace is still there")
			}
			// 終わったターミナルは開き直せない（タブはもう無い）
			if err := c.Call(ctx, "term.restart", map[string]any{"termId": first}, nil); !isCode(err, rpc.CodeNotFound) {
				t.Errorf("restart after the tab closed: %v", err)
			}
			waitFor(t, "one saved", func() bool {
				l, err := workspace.LoadState(state)
				return err == nil && len(l) == 1 && l[0].ID == other
			})
		})
	}
}

// つながっている GUI が無い間にシェルが終わっても、serve がワークスペースを閉じる。あとからつないだ GUI の一覧に、
// 終わったタブは出ない。
func TestWorkspaceClosesWhileNoClient(t *testing.T) {
	state := filepath.Join(t.TempDir(), "workspaces.json")
	srv, sock := startFastWith(t, func(o *server.Options) { o.StatePath = state })
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	other, _ := createWS(t, c)
	saved := func(n int) func() bool {
		return func() bool {
			l, err := workspace.LoadState(state)
			return err == nil && len(l) == n
		}
	}
	waitFor(t, "two saved", saved(2))
	srv.closeWindow(t, c)
	if err := syscall.Kill(srv.fake(first).State().PID, syscall.SIGHUP); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "closed without a client", saved(1))
	c2, _ := termClient(t, sock)
	if l := listWS(t, c2); l.find(id) != nil || l.find(other) == nil {
		t.Errorf("list after reconnecting: %+v", l)
	}
}

// workspace.create の dir は、最初のターミナルのシェルを始めるフォルダ。フォルダでない・絶対パスでないときは start_dir（~）。
func TestWorkspaceCreateWithDir(t *testing.T) {
	home := workspace.NormalizePath(t.TempDir())
	t.Setenv("HOME", home)
	dir := workspace.NormalizePath(filepath.Join(home, "proj"))
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	_, sock := startFast(t)
	c, _ := termClient(t, sock)
	for _, tc := range []struct{ dir, want string }{
		{dir, dir},
		{filepath.Join(home, "gone"), home},
		{"relative", home},
	} {
		id, _ := createWSIn(t, c, tc.dir)
		x := listWS(t, c).find(id)
		if x == nil || x.Folder == nil || *x.Folder != tc.want {
			t.Errorf("dir %q: workspace %+v, want folder %q", tc.dir, x, tc.want)
		}
	}
}

// startFastAll は、ペインの中のコマンドが全部のペインに届く設定（[server] pane_reach = "all"）の startFast。
// 届く範囲によらない動き（送る・読む・名前）を、別のワークスペースのペインどうしで確かめるテストが使う。
func startFastAll(t *testing.T) (*testServer, string) {
	t.Helper()
	return startFastWith(t, func(o *server.Options) { o.PaneReachAll = func() bool { return true } })
}
