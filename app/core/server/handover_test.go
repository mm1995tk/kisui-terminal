package server_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// handoverChildEnv があると、このテストの実行ファイルは `serve --handover` で起動されたとき、
// 引き継ぐ側の kisui serve として動く（値はソケットの場所）。handoverModeEnv で失敗のしかたを、handoverGateEnv で待つ所を選ぶ。
const (
	handoverChildEnv = "KISUI_SERVER_TEST_HANDOVER"
	handoverModeEnv  = "KISUI_SERVER_TEST_HANDOVER_MODE"
	// handoverGateEnv のファイル <値> ができるまで、状態を受け取った所で待つ。待ち始めたら <値>.waiting を作る
	handoverGateEnv = "KISUI_SERVER_TEST_HANDOVER_GATE"
	// handoverHelloEnv の 1 通を送り、受け取った 1 通を handoverGotEnv のファイルに書いて終わる（askSuccessor）
	handoverHelloEnv = "KISUI_SERVER_TEST_HANDOVER_HELLO"
	handoverGotEnv   = "KISUI_SERVER_TEST_HANDOVER_GOT"
)

func TestMain(m *testing.M) {
	if sock := os.Getenv(handoverChildEnv); sock != "" && len(os.Args) == 3 && os.Args[1] == "serve" && os.Args[2] == "--handover" {
		os.Exit(handoverChild(sock))
	}
	if len(os.Args) >= 4 && os.Args[1] == "app" && (os.Args[2] == fakeAppName || os.Args[3] == fakeAppName) { // serve が始めた App（apps_test.go）
		os.Exit(fakeApp(os.Args[2:]))
	}
	if len(os.Args) == 4 && (os.Args[1] == askInTerm || os.Args[1] == askInNestedPTY) { // ターミナルの中のプログラム（apprun_test.go）
		os.Exit(askFromTerm(os.Args[1], os.Args[2], os.Args[3]))
	}
	os.Exit(m.Run())
}

// handoverChild は cli の runServe の --handover と同じことをする。
func handoverChild(sock string) int {
	f := os.NewFile(3, "handover")
	if hello := os.Getenv(handoverHelloEnv); hello != "" {
		return talkOnce(f, []byte(hello), os.Getenv(handoverGotEnv))
	}
	terms := fakeTerminals()
	if gate := os.Getenv(handoverGateEnv); gate != "" {
		terms = gatedTerminals(gate)
	}
	if os.Getenv(handoverModeEnv) == "refuse" {
		server.RefuseHandover(f, errors.New("refused for the test"))
		return 1
	}
	srv, err := server.Adopt(server.Options{
		SocketPath: sock, Shj: server.Shj{Version: "v2", Commit: "def", Channel: "stable"},
		CwdInterval:  20 * time.Millisecond,
		ProxyCADir:   os.Getenv(handoverProxyDirEnv),
		Logger:       nil,
		IdleStop:     0,
		IdleCheck:    0,
		StartDir:     "",
		Shell:        "",
		ReadDefaults: nil,
		ReadIdleStop: nil,
		PaneReachAll: nil,
		Apps:         []string{fakeAppName},
		StatePath:    "",
		Now:          nil,
		Terminal:     terms,
		Backends:     filesApps(),
		ProxyRootCAs: nil,
	}, f)
	if err != nil {
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	if err := srv.Serve(ctx); err != nil {
		return 1
	}
	return 0
}

// talkOnce は、f でつながった古い serve に hello を送り、返ってきた 1 通を got に書く。
func talkOnce(f *os.File, hello []byte, got string) int {
	c, err := net.FileConn(f)
	if err != nil {
		return 1
	}
	if err := writeFrame(c, hello); err != nil {
		return 1
	}
	b, err := readFrame(c)
	if err != nil {
		return 1
	}
	// 断った古い serve は、このプロセスをすぐ止める。書きかけを読ませない
	part := got + ".part"
	if err := errors.Join(os.WriteFile(part, b, 0o600), os.Rename(part, got)); err != nil {
		return 1
	}
	return 0
}

// writeFrame・readFrame は、引き継ぎの socketpair の上の 1 通（4 バイトの長さ + JSON。docs/design/gui-protocol.md）。
func writeFrame(c net.Conn, b []byte) error {
	_, err := c.Write(append(binary.BigEndian.AppendUint32(nil, uint32(len(b))), b...))
	return err
}

func readFrame(c net.Conn) ([]byte, error) {
	n := make([]byte, 4)
	if _, err := io.ReadFull(c, n); err != nil {
		return nil, err
	}
	b := make([]byte, binary.BigEndian.Uint32(n))
	_, err := io.ReadFull(c, b)
	return b, err
}

// frame は、引き継ぎの 1 通のうち、テストが見る分。
type frame struct {
	Type     string       `json:"type"`
	Versions []int        `json:"versions,omitempty"`
	Error    string       `json:"error,omitempty"`
	State    *handedState `json:"state,omitempty"`
	Accepts  []string     `json:"accepts,omitempty"`
}

type handedState struct {
	Version int `json:"version"`
}

// askSuccessor は、最初に hello を名乗って、答えを 1 通受け取ったら終わる新しい serve への引き継ぎを、c から頼む。新しい serve が
// 受け取ったものと、頼みへの断りを返す（引き継ぎは必ず失敗し、古い serve が動き続ける）。
func askSuccessor(t *testing.T, c *rpc.Conn, sock string, hello frame) (got frame, refused error) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(hello)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "got")
	env := map[string]string{handoverChildEnv: sock, handoverHelloEnv: string(b), handoverGotEnv: file}
	if refused = c.Call(context.Background(), "server.handover", map[string]any{"executable": exe, "env": env}, nil); refused == nil {
		t.Fatal("a successor that does not take over was accepted")
	}
	if b, err = os.ReadFile(file); err != nil {
		return got, refused
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	return got, refused
}

// gatedTerminals は、引き継いだターミナルを作る所で、ファイル gate ができるまで待つ偽のターミナル。
func gatedTerminals(gate string) *apphost.TerminalSpec {
	return &apphost.TerminalSpec{
		New:     func(h apphost.TerminalHost) apphost.Terminals { return gated{fakeTerms: newFakeTerms(h), gate: gate} },
		Prepare: func() {},
	}
}

type gated struct {
	*fakeTerms
	gate string
}

func (g gated) Adopt(id string, h apphost.TerminalHandover) (*apphost.Program, error) {
	if err := os.WriteFile(g.gate+".waiting", nil, 0o600); err != nil {
		return nil, err
	}
	waitForFile(g.gate)
	return g.fakeTerms.Adopt(id, h)
}

// adoptFrom は、状態 state（socketPath などは足す）と conns を渡す、前の版の serve の役をして、引き継いだ serve を動かす。fd の並びは、
// 待ち受けが 0、conns が 1 から。
func adoptFrom(t *testing.T, state map[string]any, conns ...*net.UnixConn) (sock string, hello frame) {
	t.Helper()
	dir, err := os.MkdirTemp("", "shjsrv")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock = filepath.Join(dir, "serve.rpc")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false)
	var fds unixsock.FDList
	if _, err := fds.Add(ln.(*net.UnixListener)); err != nil {
		t.Fatal(err)
	}
	for _, c := range conns {
		if _, err := fds.Add(c); err != nil {
			t.Fatal(err)
		}
	}
	state["socketPath"], state["fds"], state["listener"], state["primaryListener"] = sock, len(fds), 0, -1
	old, f, err := unixsock.Pair("handover")
	if err != nil {
		t.Fatal(err)
	}
	type adopted struct {
		srv *server.Server
		err error
	}
	done := make(chan adopted, 1)
	go func() {
		srv, err := server.Adopt(server.Options{
			SocketPath: sock, Shj: server.Shj{Version: "v2", Commit: "def", Channel: "stable"},
			CwdInterval: 20 * time.Millisecond, ProxyCADir: "", Logger: nil, IdleStop: 0, IdleCheck: 0, StartDir: "", Shell: "",
			ReadDefaults: nil, ReadIdleStop: nil, PaneReachAll: nil, Apps: nil, StatePath: "", Now: nil,
			Terminal: fakeTerminals(), Backends: filesApps(), ProxyRootCAs: nil,
		}, f)
		done <- adopted{srv: srv, err: err}
	}()
	b, err := readFrame(old)
	if err == nil {
		err = json.Unmarshal(b, &hello)
	}
	if err != nil {
		t.Fatal(err)
	}
	if b, err = json.Marshal(map[string]any{"type": "state", "state": state}); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(writeFrame(old, b), unixsock.SendFDs(old, fds)); err != nil {
		t.Fatal(err)
	}
	ln.Close()
	for _, c := range conns {
		c.Close()
	}
	if _, err := readFrame(old); err != nil { // ready か、断る理由
		t.Error(err)
	}
	old.Close() // 古い serve が終わった
	a := <-done
	if a.err != nil {
		t.Fatal(a.err)
	}
	ended := make(chan struct{})
	go func() { _ = a.srv.Serve(context.Background()); close(ended) }()
	t.Cleanup(func() { a.srv.Close(); <-ended })
	return sock, hello
}

// handOver は c（古い serve につないだ GUI）から server.handover を頼み、新しい serve の pid を返す。
// 新しい serve はテストの終わりに SIGTERM で止める（シェルも終わる）。
func handOver(t *testing.T, c *rpc.Conn, sock string) int {
	t.Helper()
	return startHandOver(t, c, sock)()
}

// startHandOver は、handOver の頼みを送る。返した関数は、引き継ぎが終わり、古い serve が c を閉じるのを待って、新しい serve の pid を
// 返す。閉じるまでの間は、次につないだ接続を、まだ古い serve が受けて断ることがある。
func startHandOver(t *testing.T, c *rpc.Conn, sock string) (wait func() int) {
	t.Helper()
	t.Setenv(handoverChildEnv, sock)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		PID int `json:"pid"`
	}
	done := make(chan error, 1)
	go func() {
		done <- c.Call(context.Background(), "server.handover", map[string]any{"executable": exe, "env": map[string]string{"KISUI_TEST_MARK": "from-gui"}}, &r)
	}()
	return func() int {
		t.Helper()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if r.PID <= 0 || r.PID == os.Getpid() {
			t.Fatalf("pid of the new serve: %d", r.PID)
		}
		stopServe(t, r.PID)
		select {
		case <-c.Done():
		case <-time.After(5 * time.Second):
			t.Fatal("the old serve did not close the GUI connection")
		}
		return r.PID
	}
}

// stopServe は、テストの終わりに、pid の serve を SIGTERM で止める。
func stopServe(t *testing.T, pid int) {
	t.Helper()
	t.Cleanup(func() {
		p, err := os.FindProcess(pid)
		if err != nil {
			return
		}
		_ = p.Signal(syscall.SIGTERM)
		deadline := time.Now().Add(10 * time.Second)
		for p.Signal(syscall.Signal(0)) == nil && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
	})
}

func listTerms(t *testing.T, c *rpc.Conn) map[string]map[string]any {
	t.Helper()
	var l struct {
		Terms []map[string]any `json:"terms"`
	}
	if err := c.Call(context.Background(), "term.list", map[string]any{}, &l); err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]any{}
	for _, x := range l.Terms {
		out[x["termId"].(string)] = x
	}
	return out
}

// term.attach が返す書き出し。
type attachResult struct {
	Seq      int64  `json:"seq"`
	Snapshot string `json:"snapshot"`
	Cols     int    `json:"cols"`
	Rows     int    `json:"rows"`
}

func (a attachResult) snapshot(t *testing.T) []byte {
	t.Helper()
	b, err := base64.StdEncoding.DecodeString(a.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func attachTerm(t *testing.T, c *rpc.Conn, id string) attachResult {
	t.Helper()
	var a attachResult
	if err := c.Call(context.Background(), "term.attach", map[string]any{"termId": id}, &a); err != nil {
		t.Fatal(err)
	}
	return a
}

// 引き継いだあとも、欄のシェルとその中のプログラムが動き続け、入力と出力が新しい serve を通る。
// 引き継ぐ間に出た出力も落ちない。GUI は同じ serverId でつなぎ直せる。
func TestHandoverKeepsShellsRunning(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	t.Setenv(server.EnvShjDir, t.TempDir()) // 古い GUI が渡した、古い版の shj のフォルダ
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	wsID, first := createWS(t, c)
	id := createTerm(t, c, map[string]any{"workspaceId": wsID, "split": map[string]any{"target": first, "dir": "down"}})
	if err := c.Call(ctx, "workspace.rename", map[string]any{"id": wsID, "name": "引き継ぎの名前"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Call(ctx, "gws.set", map[string]any{"tabs": []map[string]any{{"workspaceId": wsID, "id": "gaaaaaaaaaa", "name": "Window の名前"}}}, nil); err != nil {
		t.Fatal(err)
	}
	focusPane(t, c, wsID, id)
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("echo reading; while read l; do echo \"got:$l\"; done\n")}, nil)
	// シェルが先に続きまで読むと、one はループに届かない
	waitFor(t, "the loop", func() bool { out, _ := nt.output(t, id); return bytes.Contains(out, []byte("reading")) })
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("one\n")}, nil)
	waitFor(t, "got:one", func() bool { out, _ := nt.output(t, id); return bytes.Contains(out, []byte("got:one")) })
	// 引き継ぐ間に出る出力
	c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64("sleep 0.2; echo LATE-OUTPUT\n")}, nil)
	before := listTerms(t, c)

	pid := handOver(t, c, sock)
	c2, nt2 := termClient(t, sock)
	var info server.InfoResult
	if err := c2.Call(ctx, "server.info", struct{}{}, &info); err != nil {
		t.Fatal(err)
	}
	if info.PID != pid || info.ServerID != srv.ServerID() || info.Shj.Version != "v2" {
		t.Fatalf("server.info after handover: %+v", info)
	}
	if got := listWS(t, c2).Workspaces[0].Label; got != "引き継ぎの名前" {
		t.Errorf("label after handover: %q", got)
	}
	var listed panecmd.Reply
	if err := c2.Call(ctx, "pane.run", map[string]any{"cmd": "list", "from": map[string]any{"pane": first}}, &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Panes) == 0 || listed.Panes[0].Workspace != "gaaaaaaaaaa" || listed.Panes[0].WorkspaceName != "Window の名前" {
		t.Errorf("the workspace of the window after handover: %+v", listed.Panes)
	}
	if got := listWS(t, c2).Workspaces[0].Places[id]; got != beside(first, "down") {
		t.Errorf("place after handover: %+v", got)
	}
	if got := listWS(t, c2).Workspaces[0].Focused; got != id {
		t.Errorf("the focused pane after handover: %q, want %q", got, id)
	}
	after := listTerms(t, c2)
	for tid, x := range before {
		y := after[tid]
		if y == nil || y["pid"] != x["pid"] || y["workspaceId"] != x["workspaceId"] || y["alive"] != true {
			t.Errorf("terminal %s: before %v, after %v", tid, x, y)
		}
	}
	// 動いていたプログラムに、新しい serve を通して入力が届き、出力が返る
	if err := c2.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("two\n")}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "got:two", func() bool { out, _ := nt2.output(t, id); return bytes.Contains(out, []byte("got:two")) })
	// 引き継ぐ間に出た出力は、画面の状態に入っている
	waitFor(t, "LATE-OUTPUT", func() bool {
		return bytes.Contains(attachTerm(t, c2, first).snapshot(t), []byte("LATE-OUTPUT"))
	})
	// 新しく作るターミナルの id は続きから
	nid := createTerm(t, c2, map[string]any{"workspaceId": wsID})
	if _, ok := before[nid]; ok || workspace.TermIDNum(nid) <= workspace.TermIDNum(id) {
		t.Errorf("new terminal id %s after %s", nid, id)
	}
	// 新しい serve の環境変数：古い版を指す KISUI_SHJ_DIR は外れ、頼んだ側の env が入る
	c2.Call(ctx, "term.input", map[string]any{"termId": nid, "data": b64("echo \"env:[$KISUI_TEST_MARK][$KISUI_SHJ_DIR]\"\n")}, nil)
	waitFor(t, "env of the new serve", func() bool {
		out, _ := nt2.output(t, nid)
		return bytes.Contains(out, []byte("env:[from-gui][]"))
	})
	// 新しい serve でも、もう一度引き継げる
	pid2 := handOver(t, c2, sock)
	c3, nt3 := termClient(t, sock)
	if err := c3.Call(ctx, "server.info", struct{}{}, &info); err != nil || info.PID != pid2 {
		t.Fatalf("second handover: %v %+v", err, info)
	}
	c3.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("three\n")}, nil)
	waitFor(t, "got:three", func() bool { out, _ := nt3.output(t, id); return bytes.Contains(out, []byte("got:three")) })
}

// 引き継いだシェルが終わると、新しい serve が気づいて term.exit を送る（子ではないので code は無い）。
func TestHandoverNoticesShellExit(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	_, sock := startFast(t)
	c, _ := termClient(t, sock)
	id := createTerm(t, c, nil)
	handOver(t, c, sock)
	c2, nt2 := termClient(t, sock)
	if err := c2.Call(context.Background(), "term.input", map[string]any{"termId": id, "data": b64("exit 3\n")}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "term.exit", func() bool {
		for _, m := range nt2.all("term.exit") {
			var p map[string]any
			json.Unmarshal(*m, &p)
			if p["termId"] == id {
				if _, ok := p["code"]; ok {
					t.Errorf("term.exit of an adopted shell has a code: %v", p)
				}
				return true
			}
		}
		return false
	})
	// 終わったペインは、引き継いだ serve が閉じる
	waitFor(t, "the ended pane closes", func() bool { return listTerms(t, c2)[id] == nil })
}

// 引き継ぎに失敗したら、古い serve はそのまま動き続ける（シェル・出力・ペインの中のコマンドの口を失わない）。
func TestHandoverFailureKeepsOldServe(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	wsID, first := createWS(t, c)
	id := createTerm(t, c, map[string]any{"workspaceId": wsID})
	token := termToken(t, srv, first)

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(t.TempDir(), "broken")
	if err := os.WriteFile(broken, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, exe, sock, mode, want string
		code                        int
	}{
		{"relative path", "kisui", sock, "", "absolute", rpc.CodeInvalidParams},
		{"exits at once", broken, sock, "", "did not answer", rpc.CodeInternalError},
		{"refuses", exe, sock, "refuse", "refused for the test", rpc.CodeInternalError},
		{"another socket", exe, sock + "-other", "", "socket differs", rpc.CodeInternalError},
	}
	for i, tc := range cases {
		t.Setenv(handoverChildEnv, tc.sock)
		t.Setenv(handoverModeEnv, tc.mode)
		err := c.Call(ctx, "server.handover", map[string]any{"executable": tc.exe}, nil)
		if e, ok := err.(*rpc.Error); !ok || e.Code != tc.code || !strings.Contains(e.Message, tc.want) {
			t.Fatalf("%s: %v", tc.name, err)
		}
		// 古い serve が、同じ接続で動き続ける
		var info server.InfoResult
		if err := c.Call(ctx, "server.info", struct{}{}, &info); err != nil || info.ServerID != srv.ServerID() || info.PID != os.Getpid() {
			t.Fatalf("%s: server.info: %v %+v", tc.name, err, info)
		}
		word := "alive-" + string(rune('a'+i))
		c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("echo " + word + "\n")}, nil)
		waitFor(t, tc.name+": output", func() bool { out, _ := nt.output(t, id); return bytes.Contains(out, []byte(word+"\r\n")) })
		var rq panecmd.Request
		rq.Cmd, rq.Pane, rq.Token = "list", first, token
		if r := paneCmdDo(t, sock, rq); !r.OK {
			t.Fatalf("%s: kisui pane list: %+v", tc.name, r)
		}
		// 新しい接続も受けられる
		c2 := dial(t, sock)
		if err := c2.Call(ctx, "session.ping", struct{}{}, nil); err != nil {
			t.Fatalf("%s: new connection: %v", tc.name, err)
		}
		c2.Close()
	}
	// 失敗したあとでも引き継げる
	t.Setenv(handoverModeEnv, "")
	handOver(t, c, sock)
	c3, nt3 := termClient(t, sock)
	c3.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("echo after-retry\n")}, nil)
	waitFor(t, "after retry", func() bool { out, _ := nt3.output(t, id); return bytes.Contains(out, []byte("after-retry\r\n")) })
}

// 引き継ぎの間に届いた要求は、何もせずに busy（reason: handover）で断る。ペインの中のコマンドの頼みも断る。
func TestHandedOverServeRefuses(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	_, first := createWS(t, c)
	// 引き継ぎの前につなぎ、途中で頼みを送るコマンド
	pc, err := net.Dial("unix", primaryOf(sock))
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	gate := filepath.Join(t.TempDir(), "gate")
	t.Setenv(handoverGateEnv, gate)
	wait := startHandOver(t, c, sock)
	waitFor(t, "the new serve has the state", func() bool { _, err := os.Stat(gate + ".waiting"); return err == nil })

	replied := make(chan error, 1)
	go func() { replied <- c.Call(context.Background(), "workspace.create", map[string]any{}, nil) }()
	var rq panecmd.Request
	rq.Cmd, rq.Pane, rq.Token = "list", first, termToken(t, srv, first)
	if err := json.NewEncoder(pc).Encode(rq); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-replied:
		t.Fatalf("replied before the handover ended: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	if err := os.WriteFile(gate, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	e, ok := (<-replied).(*rpc.Error)
	if !ok || e.Code != rpc.CodeBusy || !strings.Contains(string(e.Data), "handover") {
		t.Fatalf("after the handover: %v", e)
	}
	var r panecmd.Reply
	if err := json.NewDecoder(pc).Decode(&r); err != nil || r.OK || !strings.Contains(r.Error, "has handed over") {
		t.Fatalf("a command after the handover: %v %+v", err, r)
	}
	wait()
	c2, _ := termClient(t, sock)
	if n := len(listWS(t, c2).Workspaces); n != 1 {
		t.Errorf("%d workspaces after the handover, want 1", n)
	}
}

func TestHelloAdvertisesHandover(t *testing.T) {
	_, sock := start(t)
	c := dial(t, sock)
	var h server.HelloResult
	if err := c.Call(context.Background(), "session.hello", hello(server.Protocol.Major), &h); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range h.Capabilities {
		found = found || x == server.CapHandover
	}
	if !found {
		t.Errorf("capabilities: %v", h.Capabilities)
	}
}

// 新しい serve の環境変数は、古い serve のものから KISUI_SHJ_DIR を外し、頼んだ側の env を上書きしたもの。
func TestSuccessorEnv(t *testing.T) {
	t.Setenv(server.EnvShjDir, "/old/shj")
	t.Setenv("KISUI_SUCCESSOR_OLD", "old")
	t.Setenv("KISUI_SUCCESSOR_BOTH", "old")
	_, sock := start(t)
	c, _ := termClient(t, sock)
	dir := t.TempDir()
	file, exe := filepath.Join(dir, "env"), filepath.Join(dir, "kisui")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\nenv >"+file+"\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		env    map[string]string
		shjDir []string
	}{
		{map[string]string{"KISUI_SUCCESSOR_BOTH": "new", "KISUI_SUCCESSOR_NEW": "new"}, nil},
		{map[string]string{"KISUI_SUCCESSOR_BOTH": "new", "KISUI_SUCCESSOR_NEW": "new", server.EnvShjDir: "/new/shj"}, []string{server.EnvShjDir + "=/new/shj"}},
	} {
		if err := c.Call(context.Background(), "server.handover", map[string]any{"executable": exe, "env": tc.env}, nil); err == nil {
			t.Fatal("a successor that ends at once was accepted")
		}
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for l := range strings.Lines(string(b)) {
			if strings.HasPrefix(l, "KISUI_SUCCESSOR_") || strings.HasPrefix(l, server.EnvShjDir+"=") {
				got = append(got, strings.TrimSpace(l))
			}
		}
		slices.Sort(got)
		want := append(tc.shjDir, "KISUI_SUCCESSOR_BOTH=new", "KISUI_SUCCESSOR_NEW=new", "KISUI_SUCCESSOR_OLD=old")
		if !slices.Equal(got, want) {
			t.Errorf("env %v: got %v, want %v", tc.env, got, want)
		}
	}
}

// 引き継いだあとも、最後のターミナルのシェルが終わるとワークスペースが閉じ、kisui pane open のコマンドが終わったワークスペースは
// 残る（workspace.Pane.keepOnExit を引き継ぐ。#453）。
func TestHandoverKeepsExitRule(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	_, sock := startFast(t)
	c, _ := termClient(t, sock)
	ctx := context.Background()
	shellWS, shellTerm := createWS(t, c)
	hold := filepath.Join(t.TempDir(), "hold")
	if err := os.WriteFile(hold, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var cmd struct {
		ID     string `json:"id"`
		TermID string `json:"termId"`
	}
	argv := []string{"/bin/sh", "-c", `while [ -e "$0" ]; do sleep 0.05; done`, hold}
	// ペインを作ったペインの系譜（internal/commands/reach.go）も、次の serve に渡る
	ancestry := []map[string]any{{"server": "other", "pane": "t7"}}
	if err := c.Call(ctx, "workspace.create", map[string]any{"argv": argv, "name": "worker", "ancestry": ancestry}, &cmd); err != nil {
		t.Fatal(err)
	}
	handOver(t, c, sock)
	c2, nt2 := termClient(t, sock)
	var read panecmd.Reply
	if err := c2.Call(ctx, "pane.run", map[string]any{"cmd": "read", "to": "worker", "from": ancestry[0]}, &read); err != nil || !read.OK {
		t.Fatalf("the maker reads the pane after the handover: %v %+v", err, read)
	}
	if err := c2.Call(ctx, "pane.run", map[string]any{"cmd": "read", "to": "worker", "from": map[string]any{"server": "other", "pane": "t8"}}, &read); err != nil || read.OK {
		t.Fatalf("another pane reads the pane after the handover: %v %+v", err, read)
	}
	if err := os.Remove(hold); err != nil {
		t.Fatal(err)
	}
	if err := c2.Call(ctx, "term.input", map[string]any{"termId": shellTerm, "data": b64("exit\n")}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the workspace of the shell closes", func() bool { return listWS(t, c2).find(shellWS) == nil })
	waitFor(t, "the command ends", func() bool {
		for _, m := range nt2.all("term.exit") {
			var p map[string]any
			json.Unmarshal(*m, &p)
			if p["termId"] == cmd.TermID {
				return true
			}
		}
		return false
	})
	time.Sleep(100 * time.Millisecond)
	if w := listWS(t, c2).find(cmd.ID); w == nil || !slices.Contains(w.Terms, cmd.TermID) {
		t.Errorf("the workspace of the ended command: %+v", w)
	}
}

// 終わって残したペイン（kisui pane open のコマンドが終わった後のもの）も、次の serve に渡す。ワークスペースと出力が残り、始め直せる。
func TestHandoverPassesEndedKeptPane(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	_, sock := startFast(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	var cmd struct {
		ID     string `json:"id"`
		TermID string `json:"termId"`
	}
	if err := c.Call(ctx, "workspace.create", map[string]any{"argv": []string{"/bin/sh", "-c", "printf done"}}, &cmd); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the command ends", func() bool { return nt.find("term.exit") != nil })
	handOver(t, c, sock)
	c2, _ := termClient(t, sock)
	if x := listTerms(t, c2)[cmd.TermID]; x == nil || x["alive"] != false {
		t.Fatalf("the ended pane after the handover: %v", x)
	}
	if w := listWS(t, c2).find(cmd.ID); w == nil || !slices.Equal(w.Terms, []string{cmd.TermID}) {
		t.Errorf("the workspace of the ended pane after the handover: %+v", w)
	}
	if out := attachTerm(t, c2, cmd.TermID).snapshot(t); !bytes.Contains(out, []byte("done")) {
		t.Errorf("the output of the command after the handover: %q", out)
	}
	if err := c2.Call(ctx, "term.restart", map[string]any{"termId": cmd.TermID}, nil); err != nil {
		t.Errorf("restart the ended pane after the handover: %v", err)
	}
}

// 渡す版は 2 だけ（プライマリターミナルの区別が無い形。#552）。版 1 しか受け取れない serve には渡さない。
func TestHandoverVersions(t *testing.T) {
	_, sock := start(t)
	c, _ := termClient(t, sock)
	for _, tc := range []struct {
		theirs []int
		want   int // 0 なら渡さない
	}{{[]int{1}, 0}, {[]int{1, 2}, 2}, {[]int{2, 3}, 2}} {
		got, err := askSuccessor(t, c, sock, frame{Type: "hello", Versions: tc.theirs, Error: "", State: nil, Accepts: nil})
		switch {
		case tc.want == 0:
			if got.State != nil || !strings.Contains(err.Error(), "no common handover version") {
				t.Errorf("a serve that reads %v got %+v (%v)", tc.theirs, got, err)
			}
		case got.State == nil || got.State.Version != tc.want:
			t.Errorf("a serve that reads %v got %+v (%v), want version %d", tc.theirs, got, err, tc.want)
		}
	}
}

// 版 1 の状態（#552 より前の serve から）も受け取れる。引き継いだ時点ですでに終わっているペインは、残す印（keepOnExit）のある
// ものだけが残る。印の無いものは、その版の serve が分割したターミナルを閉じるのを Window に任せていたので残っていることがあり、
// 引き継いだ serve が閉じる。ペインの shj が名乗った接続は、受け取ってから閉じる。
func TestAdoptFromVersion1(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	t.Setenv("SHELL", "/bin/sh")
	shj, theirs, err := unixsock.Pair("shj")
	if err != nil {
		t.Fatal(err)
	}
	defer shj.Close()
	given, err := net.FileConn(theirs)
	theirs.Close()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	term := func(id, ws string, more map[string]any) map[string]any {
		m := map[string]any{"id": id, "workspace": ws, "cwd": dir, "cols": 80, "rows": 24, "fd": -1, "alive": false}
		maps.Copy(m, more)
		return m
	}
	sock, hello := adoptFrom(t, map[string]any{
		"version": 1, "nextTerm": 3, "nextWorkspace": 2, "nextExtra": 2,
		"terms": []any{
			term("t1", "w1", map[string]any{"primary": true, "keepOnExit": true}),
			term("t2", "w1", nil),
			term("t3", "w2", nil),
		},
		"workspaces": []any{
			map[string]any{
				"id": "w1", "seq": 1, "primary": "t1", "root": dir, "kind": "git",
				"layout": map[string]any{"dir": "right", "ratio": 0.3, "a": map[string]any{"pane": "t1"}, "b": map[string]any{"pane": "t2"}},
				"shj":    map[string]any{"socket": "/run/a.sock", "pid": 11, "panes": []string{"t2"}, "extras": []any{}},
				"extras": []any{map[string]any{"id": "x1", "kind": "pdf", "path": "/x/a.pdf"}, map[string]any{"id": "x2", "kind": "text", "path": "/x/a.go"}},
			},
			map[string]any{"id": "w2", "seq": 2, "primary": "t3", "root": dir, "kind": "cwd"},
		},
		"links": []any{map[string]any{"workspace": "w1", "pane": "t1", "fd": 1, "pending": "eA=="}},
	}, given.(*net.UnixConn))
	if !slices.Contains(hello.Versions, 1) || !slices.Contains(hello.Versions, 2) {
		t.Errorf("the versions the serve says it reads: %v", hello.Versions)
	}
	_ = shj.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := shj.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Errorf("the connection of the shj: %v", err)
	}

	c, _ := termClient(t, sock)
	waitFor(t, "the ended panes without the mark close, one with its workspace", func() bool {
		terms := listTerms(t, c)
		return terms["t2"] == nil && terms["t3"] == nil && listWS(t, c).find("w2") == nil
	})
	if x := listTerms(t, c)["t1"]; x == nil || x["alive"] != false {
		t.Errorf("the kept pane after the handover: %v", x)
	}
	// この serve の知らない種類のペイン（前の版のエディタの text）は捨てる
	if w := listWS(t, c).find("w1"); w == nil || !slices.Equal(extraIDs(w), []string{"x1"}) {
		t.Errorf("the workspace of the kept pane: %+v", w)
	}
	if err := c.Call(context.Background(), "term.restart", map[string]any{"termId": "t1"}, nil); err != nil {
		t.Errorf("restart the kept pane after the handover: %v", err)
	}
}
