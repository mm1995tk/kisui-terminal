package server_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// bareClient は、ターミナルの無いタブを扱える Window。
func bareClient(t *testing.T, sock string) *rpc.Conn {
	t.Helper()
	c := dial(t, sock)
	h := hello(server.Protocol.Major)
	h["capabilities"] = []string{server.CapBareWorkspace}
	if err := c.Call(context.Background(), "session.hello", h, nil); err != nil {
		t.Fatal(err)
	}
	return c
}

// openFile は、ペイン term で kisui open <path> を打ち、できたペインの id を返す。
func openFile(t *testing.T, srv *testServer, sock, term, path string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	var rq panecmd.Request
	rq.Cmd, rq.Pane, rq.Token, rq.Target = "open", term, termToken(t, srv, term), path
	r := paneCmdDo(t, sock, rq)
	if !r.OK {
		t.Fatalf("open: %+v", r)
	}
	return r.ID
}

func callOK(t *testing.T, c *rpc.Conn, method string, params map[string]any) {
	t.Helper()
	if err := c.Call(context.Background(), method, params, nil); err != nil {
		t.Fatalf("%s %v: %v", method, params, err)
	}
}

func extraIDs(x *workspace.Info) []string {
	var out []string
	for _, e := range x.Extras {
		out = append(out, e.ID)
	}
	return out
}

// 最後のターミナルを閉じても、画像のペインがあればタブは残る。フォルダは、最後に分かっていたもの、画像にフォーカスすれば、その
// ファイルのフォルダになる。新しいシェルもそこで始まる。最後のペインを閉じると、タブも閉じる。
func TestWorkspaceWithoutTerminals(t *testing.T) {
	needCwd(t)
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	repo, sub := project(t)
	pics, _ := project(t)
	srv, sock := startFast(t)
	c := bareClient(t, sock)
	id, first := createWS(t, c)
	cd(t, c, first, sub)
	waitFor(t, "the folder of the shell", func() bool { return folderOfWS(t, c, id) == repo })
	x := openFile(t, srv, sock, first, filepath.Join(pics, "a.png"))

	callOK(t, c, "term.input", map[string]any{"termId": first, "data": b64("exit\n")})
	waitFor(t, "the terminal to close", func() bool { ws := listWS(t, c).find(id); return ws == nil || len(ws.Terms) == 0 })
	ws := listWS(t, c).find(id)
	if ws == nil || !slices.Equal(extraIDs(ws), []string{x}) {
		t.Fatalf("after the last terminal exited: %+v", ws)
	}
	if got := folderOfWS(t, c, id); got != repo {
		t.Errorf("folder = %q, want the last one %q", got, repo)
	}
	focusPane(t, c, id, x)
	if got := folderOfWS(t, c, id); got != pics {
		t.Errorf("folder = %q, want the folder of the image %q", got, pics)
	}
	var r struct {
		Cwd string `json:"cwd"`
	}
	if err := c.Call(context.Background(), "pane.cwd", map[string]any{"workspaceId": id}, &r); err != nil || r.Cwd != pics {
		t.Errorf("pane.cwd = %q, %v, want %q", r.Cwd, err, pics)
	}
	term := createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": x, "dir": "right"}})
	if got := termCwd(t, srv, term); got != pics {
		t.Errorf("the new shell starts in %q, want %q", got, pics)
	}
	callOK(t, c, "term.close", map[string]any{"termId": term})
	if ws := listWS(t, c).find(id); ws == nil || len(ws.Terms) != 0 {
		t.Fatalf("after closing the terminal again: %+v", ws)
	}
	callOK(t, c, "extra.close", map[string]any{"workspaceId": id, "id": x})
	if ws := listWS(t, c).find(id); ws != nil {
		t.Errorf("the workspace stays without panes: %+v", ws)
	}
}

// 保存していないもののある App の横で最後のターミナルを閉じると、代わりのシェルは始めず、App が残る。App が終わると、タブも閉じる。
func TestUnsavedAppWithoutTerminals(t *testing.T) {
	_, _, w, openPane := appServer(t)
	h := hello(server.Protocol.Major)
	h["capabilities"] = []string{server.CapBareWorkspace}
	callOK(t, w.c, "session.hello", h)
	startApp(t, w, openPane)
	w.send(unsavedNow(true))
	w.waitReplies(1)
	callOK(t, w.c, "term.close", map[string]any{"termId": listWS(t, w.c).find(w.ws).Terms[0]})
	if ws := listWS(t, w.c).find(w.ws); ws == nil || len(ws.Terms) != 0 || len(ws.Extras) != 1 {
		t.Fatalf("after closing the last terminal: %+v", ws)
	}
	w.send(exitWith(0))
	waitFor(t, "the workspace to close", func() bool { return listWS(t, w.c).find(w.ws) == nil })
}

// ターミナルの無いタブを扱えない（古い）Window には、シェルを 1 つ足してから見せる。
func TestOldWindowGetsTerminals(t *testing.T) {
	srv, sock := startFast(t)
	c := bareClient(t, sock)
	id, first := createWS(t, c)
	x := openFile(t, srv, sock, first, filepath.Join(workspace.NormalizePath(t.TempDir()), "a.png"))
	callOK(t, c, "term.close", map[string]any{"termId": first})

	old, _ := termClient(t, sock)
	ws := listWS(t, old).find(id)
	if ws == nil || len(ws.Terms) != 1 || ws.Terms[0] == first || !slices.Equal(extraIDs(ws), []string{x}) {
		t.Fatalf("an old window sees %+v", ws)
	}
	callOK(t, old, "term.close", map[string]any{"termId": ws.Terms[0]})
	if ws := listWS(t, old).find(id); ws != nil {
		t.Errorf("an old window keeps a workspace without terminals: %+v", ws)
	}
}

// ターミナルの無いタブは、動いたまま新しい serve に替えても、フォルダと一緒に残る。
func TestHandoverWithoutTerminals(t *testing.T) {
	needCwd(t)
	repo, sub := project(t)
	srv, sock := startFast(t)
	c := bareClient(t, sock)
	id, first := createWS(t, c)
	cd(t, c, first, sub)
	waitFor(t, "the folder of the shell", func() bool { return folderOfWS(t, c, id) == repo })
	openFile(t, srv, sock, first, filepath.Join(workspace.NormalizePath(t.TempDir()), "a.png"))
	callOK(t, c, "term.close", map[string]any{"termId": first})
	handOver(t, c, sock)
	c = bareClient(t, sock)
	ws := listWS(t, c).find(id)
	if ws == nil || len(ws.Terms) != 0 || len(ws.Extras) != 1 || folderOfWS(t, c, id) != repo {
		t.Errorf("after the handover: %+v", ws)
	}
}

// 画像と App のペインは、起動し直しても同じ id で、同じファイルを開いて戻る。ターミナルの無いタブも、そのまま戻る。
// 組になる workspaces.json を前の版が書き換えていたら戻さず、ターミナルの無いタブは、最後のフォルダのシェルになる。
func TestExtrasRestored(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	state := filepath.Join(t.TempDir(), "workspaces.json")
	opts := func(o *server.Options) { o.StatePath, o.Apps = state, []string{fakeAppName} }
	stop := func(c *rpc.Conn, sock string) {
		t.Helper()
		callOK(t, c, "server.shutdown", map[string]any{"force": true})
		waitFor(t, "stopped", func() bool { _, err := os.Stat(sock); return err != nil })
	}
	srv, sock := startFastWith(t, opts)
	c := bareClient(t, sock)
	dir := workspace.NormalizePath(t.TempDir())
	both, term := createWS(t, c)
	bare, last := createWS(t, c)
	img := openFile(t, srv, sock, term, filepath.Join(dir, "a.png"))
	gone := openFile(t, srv, sock, term, filepath.Join(dir, "a.pdf"))
	app := paneCmdDo(t, sock, appRequestOf(last, termToken(t, srv, last), fakeAppName, filepath.Join(dir, "a.txt")))
	if !app.OK {
		t.Fatalf("open the app: %+v", app)
	}
	focusPane(t, c, bare, app.ID)
	callOK(t, c, "app.open", map[string]any{"workspaceId": bare, "id": app.ID})
	callOK(t, c, "term.close", map[string]any{"termId": last})
	stop(c, sock)
	if err := os.Remove(filepath.Join(dir, "a.pdf")); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(state)
	if err != nil {
		t.Fatal(err)
	}
	extras, err := os.ReadFile(workspace.ExtrasPath(state))
	if err != nil {
		t.Fatal(err)
	}

	srv, sock = startFastWith(t, opts)
	c = bareClient(t, sock)
	x, y := listWS(t, c).find(both), listWS(t, c).find(bare)
	if x == nil || !slices.Equal(x.Terms, []string{term}) || !slices.Equal(extraIDs(x), []string{img}) || x.Extras[0].MIME != "image/png" || x.Extras[0].Size != 5 {
		t.Errorf("the tab with a terminal and an image: %+v (%s is gone)", x, gone)
	}
	if y == nil || len(y.Terms) != 0 || !slices.Equal(extraIDs(y), []string{app.ID}) || y.Focused != app.ID || folderOfWS(t, c, bare) != dir {
		t.Fatalf("the tab with an app: %+v", y)
	}
	if e := y.Extras[0]; e.App != fakeAppName {
		t.Errorf("the app: %+v", e)
	}
	// 新しいペインの番号は、戻したものの先から
	if id := openFile(t, srv, sock, term, filepath.Join(dir, "b.mp4")); workspace.ExtraIDNum(id) <= workspace.ExtraIDNum(app.ID) {
		t.Errorf("a new pane took the id %s", id)
	}
	// App は、開いたペインの PATH で始まる
	w := newAppWindow(t, sock, bare, app.ID)
	w.open()
	w.send(envAsk("PATH"))
	if got := w.waitReplies(1)[0].Env; !strings.HasPrefix(got, "PATH=/from/the/pane:") {
		t.Errorf("PATH of the app: %q", got)
	}
	stop(w.c, sock)

	// 前の版が書いた形：内容が 1 文字でも違えば、組ではない
	if err := os.WriteFile(state, append(before, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(workspace.ExtrasPath(state), extras, 0o600); err != nil {
		t.Fatal(err)
	}
	srv, sock = startFastWith(t, opts)
	c = bareClient(t, sock)
	x, y = listWS(t, c).find(both), listWS(t, c).find(bare)
	if x == nil || len(x.Terms) != 1 || len(x.Extras) != 0 || y == nil || len(y.Terms) != 1 || len(y.Extras) != 0 {
		t.Fatalf("restored with a workspaces file of another version: %+v, %+v", x, y)
	}
	if got := termCwd(t, srv, y.Terms[0]); got != dir {
		t.Errorf("the shell starts in %q, want %q", got, dir)
	}
	if _, err := os.Stat(workspace.ExtrasPath(state)); err == nil {
		t.Error("the file of the panes stays without panes")
	}
}
