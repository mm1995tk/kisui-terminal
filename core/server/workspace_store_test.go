package server

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

// lockedBuf はログを溜める（ログは別の goroutine から書かれる）。
type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func termAlive(t *testing.T, c *rpc.Conn, id string) bool {
	t.Helper()
	var l struct {
		Terms []struct {
			TermID string `json:"termId"`
			Alive  bool   `json:"alive"`
		} `json:"terms"`
	}
	if err := c.Call(context.Background(), "term.list", struct{}{}, &l); err != nil {
		t.Fatal(err)
	}
	for _, x := range l.Terms {
		if x.TermID == id {
			return x.Alive
		}
	}
	return false
}

func termCwd(t *testing.T, srv *Server, id string) string {
	t.Helper()
	tm, err := srv.terms.get(id)
	if err != nil {
		t.Fatalf("no terminal %s", id)
	}
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.cwd
}

// ワークスペースを 2 つ作って止めると、次の起動で同じ id・並びで戻る。ペインそれぞれが、最後の cwd で動いていて
// （プロジェクトのルートではなく、いたフォルダ）、配置とフォーカスしていたペインも戻る。フォルダは、フォーカスしていた
// ペインの cwd から求まる。
func TestWorkspacesRestoredAfterShutdown(t *testing.T) {
	needCwd(t)
	home := normalizePath(t.TempDir())
	t.Setenv("HOME", home)
	state := filepath.Join(t.TempDir(), "state", "workspaces.json")
	repo, sub := project(t)
	repo2, sub2 := project(t)
	withState := func(o *Options) { o.StatePath = state }

	srv1, sock1 := startFastWith(t, withState)
	c1, _ := termClient(t, sock1)
	a, aFirst := createWS(t, c1) // start_dir（~）のまま
	b, bFirst := createWS(t, c1)
	cd(t, c1, bFirst, sub)
	waitFor(t, "folder", func() bool { return folderOfWS(t, c1, b) == repo })
	// 足したターミナル（最初のターミナルの左に置く）は別のリポジトリへ。こちらにフォーカスしておく
	bSplit := createTerm(t, c1, map[string]any{"workspaceId": b, "split": map[string]any{"target": bFirst, "dir": "left"}})
	cd(t, c1, bSplit, sub2)
	focusPane(t, c1, b, bSplit)
	// シェルが終わったペインは保存しない
	dead := createTerm(t, c1, map[string]any{"workspaceId": b})
	if err := c1.Call(context.Background(), "term.input", map[string]any{"termId": dead, "data": b64("exit\n")}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "saved", func() bool {
		l, err := loadState(state)
		if err != nil || len(l) != 2 || len(l[1].Panes) != 2 {
			return false
		}
		p := l[1].Panes
		return l[1].Folder == "" && p[0].ID == bFirst && p[0].Cwd == sub && p[1].ID == bSplit && p[1].Cwd == sub2 && l[1].Focus == bSplit
	})
	if err := c1.Call(context.Background(), "server.shutdown", map[string]any{"force": true}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "stopped", func() bool { _, err := os.Stat(sock1); return err != nil })
	_ = srv1

	srv2, sock2 := startFastWith(t, withState)
	c2, _ := termClient(t, sock2)
	l := listWS(t, c2)
	if len(l.Workspaces) != 2 || l.Workspaces[0].ID != a || l.Workspaces[1].ID != b {
		t.Fatalf("restored: %+v", l.Workspaces)
	}
	if l.Focus != nil {
		t.Errorf("focus must not be restored")
	}
	xa, xb := l.Workspaces[0], l.Workspaces[1]
	if xa.Folder == nil || *xa.Folder != home {
		t.Errorf("a folder (start_dir): %v", xa.Folder)
	}
	// フォーカスしていたのは分割したペイン（repo2 にいた）
	if xb.Folder == nil || *xb.Folder != repo2 {
		t.Errorf("b folder: %v", xb.Folder)
	}
	if len(xa.Terms) != 1 || len(xb.Terms) != 2 {
		t.Fatalf("panes: a %+v b %+v", xa.Terms, xb.Terms)
	}
	// ペインの id も同じ（Window が覚えている並びが使える）。新しいペインは、保存した番号の先から振る
	if xa.Terms[0] != aFirst || !slices.Equal(xb.Terms, []string{bFirst, bSplit}) {
		t.Errorf("pane ids: a %v b %v, want %s and %s %s", xa.Terms, xb.Terms, aFirst, bFirst, bSplit)
	}
	for _, id := range []string{xa.Terms[0], xb.Terms[0], xb.Terms[1]} {
		if !termAlive(t, c2, id) {
			t.Errorf("pane %s is not running", id)
		}
	}
	if got := termCwd(t, srv2, xa.Terms[0]); got != home {
		t.Errorf("a starts in %q, want start_dir %q", got, home)
	}
	if got := termCwd(t, srv2, xb.Terms[0]); got != sub {
		t.Errorf("the first of b starts in %q, want %q", got, sub)
	}
	if got := termCwd(t, srv2, xb.Terms[1]); got != sub2 {
		t.Errorf("the split pane of b starts in %q, want %q", got, sub2)
	}
	if xb.Focused != xb.Terms[1] {
		t.Errorf("focused: %q, want the split pane %q", xb.Focused, xb.Terms[1])
	}
	if srv2.terms.count() != 3 {
		t.Errorf("terminals: %d", srv2.terms.count())
	}
}

// 作り直すペインの id は、保存したときのもの。使えない id（形が違う・重なっている・無い）だけ、保存したどの番号よりも後の番号になる。
func TestRestoredPaneIDs(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	state := filepath.Join(t.TempDir(), "workspaces.json")
	data := `{"version":2,"workspaces":[` +
		`{"id":"w1"},` +
		`{"id":"w2","panes":[{"id":"t7"},{"id":"t2"}],"layout":{"dir":"down","ratio":0.3,"a":{"pane":"t2"},"b":{"pane":"t7"}}},` +
		`{"id":"w3","panes":[{"id":"t7"},{"id":"pane"}],"layout":{"dir":"down","ratio":0.3,"a":{"pane":"t7"},"b":{"pane":"pane"}}}]}`
	if err := os.WriteFile(state, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	_, sock := startFastWith(t, func(o *Options) { o.StatePath = state })
	c, _ := termClient(t, sock)
	l := listWS(t, c)
	for id, want := range map[string][]string{"w1": {"t8"}, "w2": {"t2", "t7"}, "w3": {"t9", "t10"}} {
		x := l.find(id)
		if x == nil || !slices.Equal(x.Terms, want) {
			t.Errorf("%s: %+v, want %v", id, x, want)
		}
	}
	// 並びを serve が持っていた版が残した木は、ペインを同じ id で作り直せたときだけ、そのまま Window に渡す
	if got := string(l.find("w2").Layout); got != `{"dir":"down","ratio":0.3,"a":{"pane":"t2"},"b":{"pane":"t7"}}` {
		t.Errorf("the old layout of w2: %s", got)
	}
	if got := l.find("w3").Layout; got != nil {
		t.Errorf("the old layout of w3: %s", got)
	}
	waitFor(t, "the old layout stays in the file", func() bool {
		l, err := loadState(state)
		return err == nil && len(l) == 3 && l[1].Layout != nil && l[2].Layout == nil
	})
	if id := createTerm(t, c, map[string]any{"workspaceId": "w1"}); id != "t11" {
		t.Errorf("a new pane: %s", id)
	}
}

// 保存したフォルダがもう無いワークスペースは、start_dir（~）で始まり、フォルダもそこになる。
func TestWorkspaceRestoredWithoutMissingFolder(t *testing.T) {
	needCwd(t)
	home := normalizePath(t.TempDir())
	t.Setenv("HOME", home)
	gone := filepath.Join(t.TempDir(), "gone")
	state := filepath.Join(t.TempDir(), "workspaces.json")
	data := `{"version":1,"workspaces":[{"id":"wkeep","folder":"` + gone + `"}]}`
	if err := os.WriteFile(state, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	srv, sock := startFastWith(t, func(o *Options) { o.StatePath = state })
	c, _ := termClient(t, sock)
	x := listWS(t, c).find("wkeep")
	if x == nil || x.Folder == nil || *x.Folder != home {
		t.Fatalf("restored: %+v", x)
	}
	if got := termCwd(t, srv, x.Terms[0]); got != home {
		t.Errorf("starts in %q, want %q", got, home)
	}
	// 保存し直しても、ワークスペースは消えない（版 2 の形になり、ペインの cwd は start_dir になる）。
	waitFor(t, "saved", func() bool {
		l, err := loadState(state)
		return err == nil && len(l) == 1 && l[0].ID == "wkeep" && l[0].Folder == "" && len(l[0].Panes) == 1 && l[0].Panes[0].Cwd == home
	})
}

// 壊れたファイルは、ワークスペースを戻さずに起動し、ログに書く。起動は止めない。
func TestWorkspacesFileBroken(t *testing.T) {
	for name, content := range map[string]string{
		"garbage":      "not json",
		"wrong shape":  `{"version":1,"workspaces":{"id":"w1"}}`,
		"unknown key":  `{"version":1,"workspaces":[],"extra":1}`,
		"version":      `{"version":99,"workspaces":[{"id":"w1"}]}`,
		"relative":     `{"version":1,"workspaces":[{"id":"w1","folder":"rel/dir"}]}`,
		"duplicate id": `{"version":1,"workspaces":[{"id":"w1"},{"id":"w1"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", normalizePath(t.TempDir()))
			state := filepath.Join(t.TempDir(), "workspaces.json")
			if err := os.WriteFile(state, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			var logs lockedBuf
			_, sock := startFastWith(t, func(o *Options) {
				o.StatePath = state
				o.Logger = slog.New(slog.NewTextHandler(&logs, nil))
			})
			c, _ := termClient(t, sock)
			if n := len(listWS(t, c).Workspaces); n != 0 {
				t.Fatalf("%d workspaces restored", n)
			}
			if !strings.Contains(logs.String(), "workspaces file is not read") {
				t.Errorf("log: %s", logs.String())
			}
			// そのあとはふつうに使え、新しい一覧で書き直す。
			id, _ := createWS(t, c)
			waitFor(t, "saved", func() bool {
				l, err := loadState(state)
				return err == nil && len(l) == 1 && l[0].ID == id
			})
		})
	}
}

// ワークスペースを閉じると、保存した一覧からも消える。StatePath が無ければ何も書かない。
func TestWorkspacesSavedOnChange(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	state := filepath.Join(t.TempDir(), "workspaces.json")
	_, sock := startFastWith(t, func(o *Options) { o.StatePath = state })
	c, _ := termClient(t, sock)
	a, _ := createWS(t, c)
	b, _ := createWS(t, c)
	waitFor(t, "two saved", func() bool {
		l, err := loadState(state)
		return err == nil && len(l) == 2 && l[0].ID == a && l[1].ID == b
	})
	if err := c.Call(context.Background(), "workspace.close", map[string]any{"id": a, "force": true}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "one saved", func() bool {
		l, err := loadState(state)
		return err == nil && len(l) == 1 && l[0].ID == b
	})
	if fi, err := os.Stat(state); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("state file: %v %v", fi, err)
	}
}

// workspace.rename は名前をつけ、空にすると外す。名前は保存して、止めたあとの次の起動でも出る。
// 長すぎる名前・制御文字・無い id は断る。
func TestWorkspaceRenameSavedAndRestored(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	state := filepath.Join(t.TempDir(), "workspaces.json")
	withState := func(o *Options) { o.StatePath = state }
	_, sock1 := startFastWith(t, withState)
	c1, _ := termClient(t, sock1)
	ctx := context.Background()
	a, _ := createWS(t, c1)
	b, _ := createWS(t, c1)
	rename := func(c *rpc.Conn, id, name string) error {
		return c.Call(ctx, "workspace.rename", map[string]any{"id": id, "name": name}, nil)
	}
	if err := rename(c1, a, "  作業用  "); err != nil {
		t.Fatal(err)
	}
	if got := listWS(t, c1).find(a).Label; got != "作業用" {
		t.Errorf("label = %q", got)
	}
	if got := listWS(t, c1).find(b).Label; got != "" {
		t.Errorf("the other workspace has a label: %q", got)
	}
	for _, bad := range []string{strings.Repeat("あ", maxPaneName+1), "a\nb"} {
		var re *rpc.Error
		if err := rename(c1, a, bad); !errors.As(err, &re) || re.Code != rpc.CodeInvalidParams {
			t.Errorf("rename %q: %v", bad, err)
		} else if len(re.Data) == 0 {
			t.Errorf("rename %q: no reason in data", bad)
		}
	}
	var re *rpc.Error
	if err := rename(c1, "wnone", "x"); !errors.As(err, &re) || re.Code != rpc.CodeNotFound {
		t.Errorf("rename of a missing workspace: %v", err)
	}
	waitFor(t, "label saved", func() bool {
		l, err := loadState(state)
		return err == nil && len(l) == 2 && l[0].Label == "作業用" && l[1].Label == ""
	})
	if err := c1.Call(ctx, "server.shutdown", map[string]any{"force": true}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "stopped", func() bool { _, err := os.Stat(sock1); return err != nil })

	_, sock2 := startFastWith(t, withState)
	c2, _ := termClient(t, sock2)
	if got := listWS(t, c2).find(a).Label; got != "作業用" {
		t.Errorf("restored label = %q", got)
	}
	// 空にすると外れ、保存からも消える
	if err := rename(c2, a, ""); err != nil {
		t.Fatal(err)
	}
	if got := listWS(t, c2).find(a).Label; got != "" {
		t.Errorf("label after clearing = %q", got)
	}
	waitFor(t, "label cleared in the file", func() bool {
		l, err := loadState(state)
		return err == nil && len(l) == 2 && l[0].Label == ""
	})
}

// 名前をつけていない保存は、名前の項目の無い（前の版の）形のまま読める。
func TestLoadStateWithoutLabel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspaces.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"workspaces":[{"id":"w1","folder":"/tmp"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	l, err := loadState(path)
	if err != nil || len(l) != 1 || l[0].Label != "" {
		t.Fatalf("loadState: %v %+v", err, l)
	}
}
