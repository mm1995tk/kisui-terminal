package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server"
)

// testServer は、テストの serve と、それに差し込んだもの。
type testServer struct {
	*server.Server
	terms *fakeTerms
	watch *windowWatch
	done  chan struct{} // Serve が戻ると閉じる
}

func start(t *testing.T) (*testServer, string) {
	t.Helper()
	return startWith(t, nil)
}

// startWith は start に、Options を変える関数を足したもの。
func startWith(t *testing.T, mod func(*server.Options)) (*testServer, string) {
	t.Helper()
	t.Setenv("SHELL", "/bin/sh") // workspace.create の最初のターミナルのシェル
	// Unix ソケットのパスは短くないと作れない。
	dir, err := os.MkdirTemp("", "shjsrv")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock := filepath.Join(dir, "serve.rpc")
	srv := &testServer{Server: nil, terms: nil, watch: &windowWatch{host: nil, gone: atomic.Int64{}, hold: atomic.Pointer[windowHold]{}}, done: make(chan struct{})}
	opts := server.Options{
		SocketPath:   sock,
		Shj:          server.Shj{Version: "v1", Commit: "abc", Channel: "stable"},
		Logger:       nil,
		IdleStop:     0,
		IdleCheck:    0,
		StartDir:     "",
		Shell:        "",
		ReadDefaults: nil,
		ReadIdleStop: nil,
		PaneReachAll: nil,
		Apps:         nil,
		StatePath:    "",
		CwdInterval:  0,
		Now:          nil,
		Terminal: &apphost.TerminalSpec{
			New: func(h apphost.TerminalHost) apphost.Terminals {
				srv.terms = newFakeTerms(h)
				return srv.terms
			},
			Prepare: func() {},
		},
		Backends:     filesApps(),
		ProxyCADir:   "",
		ProxyRootCAs: nil,
	}
	if mod != nil {
		mod(&opts)
	}
	opts.Backends = append(opts.Backends, apphost.Spec{
		Name: "watch", Capabilities: nil, Files: nil,
		New: func(h apphost.Host) apphost.Backend { srv.watch.host = h; return srv.watch },
	})
	if srv.Server, err = server.Listen(opts); err != nil {
		t.Fatal(err)
	}
	go func() { srv.Serve(context.Background()); close(srv.done) }()
	t.Cleanup(func() { srv.Close(); <-srv.done })
	return srv, sock
}

// windowWatch は、Window がいなくなった・替わったことを数える App の裏の処理。
type windowWatch struct {
	host apphost.Host
	gone atomic.Int64
	hold atomic.Pointer[windowHold]
}

// windowHold は、Window が替わる所で serve を待たせるもの。
type windowHold struct {
	entered chan struct{} // 替わる所に来たら閉じる
	release chan struct{} // テストが閉じると進む
}

// holdNext は、次に Window が替わるときに、release を閉じるまで serve を待たせる。
func (w *windowWatch) holdNext() *windowHold {
	h := &windowHold{entered: make(chan struct{}), release: make(chan struct{})}
	w.hold.Store(h)
	return h
}

func (w *windowWatch) OwnerGone() {
	w.gone.Add(1)
	if h := w.hold.Swap(nil); h != nil {
		close(h.entered)
		<-h.release
	}
}

func (*windowWatch) Request(context.Context, apphost.Client, string, json.RawMessage) (any, error) {
	return nil, errors.New("no request")
}

func (*windowWatch) Command(context.Context, panecmd.Request) (panecmd.Reply, error) {
	return panecmd.Reply{}, errors.New("no command")
}

// closeWindow は、今の Window の接続 c を閉じ、serve が、Window がいなくなったことを知って、その片付けを終えるのを待つ。
func (s *testServer) closeWindow(t *testing.T, c *rpc.Conn) {
	t.Helper()
	before := s.watch.gone.Load()
	c.Close()
	waitFor(t, "the window is gone", func() bool { return s.watch.gone.Load() > before })
	// gone は片付けの途中で増える。WhileOwner は、片付けと同時には進まない
	s.watch.host.WhileOwner(nil, func() {})
}

func dial(t *testing.T, sock string) *rpc.Conn {
	t.Helper()
	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	cn := rpc.NewConn(c, rpc.JSON{MaxLine: 0}, nil)
	t.Cleanup(func() { cn.Close() })
	return cn
}

func hello(major int) map[string]any {
	return map[string]any{
		"protocol": map[string]int{"major": major, "minor": 0},
		"client":   map[string]string{"name": "test", "version": "0", "kind": "web"},
		"encoding": []string{"json"},
	}
}

func TestHelloInfoBye(t *testing.T) {
	srv, sock := start(t)
	c := dial(t, sock)
	ctx := context.Background()

	var info server.InfoResult
	err := c.Call(ctx, "server.info", struct{}{}, &info)
	if e, ok := err.(*rpc.Error); !ok || e.Code != rpc.CodeInvalidRequest {
		t.Fatalf("server.info before hello: %v", err)
	}

	var h server.HelloResult
	if err := c.Call(ctx, "session.hello", hello(server.Protocol.Major), &h); err != nil {
		t.Fatal(err)
	}
	if h.Protocol != server.Protocol || h.Encoding != "json" || h.ServerID != srv.ServerID() || h.Shj.Version != "v1" {
		t.Errorf("hello result: %+v", h)
	}
	if h.Capabilities == nil || h.Workspaces == nil {
		t.Errorf("capabilities and workspaces must be arrays")
	}
	if err := c.Call(ctx, "session.ping", struct{}{}, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Call(ctx, "server.info", struct{}{}, &info); err != nil {
		t.Fatal(err)
	}
	if info.ServerID != h.ServerID || info.PID != os.Getpid() || info.LastClientAt == nil || info.IdleStopAt != nil {
		t.Errorf("info: %+v", info)
	}
	if err := c.Call(ctx, "session.bye", struct{}{}, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Call(ctx, "no.such", struct{}{}, nil); err == nil || err.(*rpc.Error).Code != rpc.CodeMethodNotFound {
		t.Errorf("unknown method: %v", err)
	}
	// 知らない通知は無視され、接続は生きている。
	if err := c.Notify("no.such", nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Call(ctx, "session.ping", struct{}{}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestIncompatibleProtocol(t *testing.T) {
	_, sock := start(t)
	c := dial(t, sock)
	err := c.Call(context.Background(), "session.hello", hello(server.Protocol.Major+1), nil)
	e, ok := err.(*rpc.Error)
	if !ok || e.Code != rpc.CodeIncompatibleProtocol {
		t.Fatalf("got %v", err)
	}
	// 新しい minor は互換。
	p := hello(server.Protocol.Major)
	p["protocol"] = map[string]int{"major": server.Protocol.Major, "minor": 99}
	if err := c.Call(context.Background(), "session.hello", p, nil); err != nil {
		t.Fatal(err)
	}
}

func TestStateSurvivesDisconnect(t *testing.T) {
	srv, sock := start(t)
	c := dial(t, sock)
	if err := c.Call(context.Background(), "session.hello", hello(server.Protocol.Major), nil); err != nil {
		t.Fatal(err)
	}
	srv.closeWindow(t, c)
	// サーバーは生きていて、つなぎ直せる。
	c2 := dial(t, sock)
	var h server.HelloResult
	if err := c2.Call(context.Background(), "session.hello", hello(server.Protocol.Major), &h); err != nil || h.ServerID != srv.ServerID() {
		t.Fatalf("reconnect: %v %+v", err, h)
	}
}

func TestAlreadyRunning(t *testing.T) {
	_, sock := start(t)
	if _, err := server.Listen(server.Options{
		SocketPath:   sock,
		Shj:          server.Shj{Version: "", Commit: "", Channel: ""},
		Logger:       nil,
		IdleStop:     0,
		IdleCheck:    0,
		StartDir:     "",
		Shell:        "",
		ReadDefaults: nil,
		ReadIdleStop: nil,
		PaneReachAll: nil,
		Apps:         nil,
		StatePath:    "",
		CwdInterval:  0,
		Now:          nil,
		Terminal:     fakeTerminals(),
		Backends:     filesApps(),
		ProxyCADir:   "",
		ProxyRootCAs: nil,
	}); err != server.ErrRunning {
		t.Errorf("got %v", err)
	}
}

func TestStaleSocketIsReplaced(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "s")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false)
	ln.Close() // ファイルだけ残る
	srv, err := server.Listen(server.Options{
		SocketPath:   sock,
		Shj:          server.Shj{Version: "", Commit: "", Channel: ""},
		Logger:       nil,
		IdleStop:     0,
		IdleCheck:    0,
		StartDir:     "",
		Shell:        "",
		ReadDefaults: nil,
		ReadIdleStop: nil,
		PaneReachAll: nil,
		Apps:         nil,
		StatePath:    "",
		CwdInterval:  0,
		Now:          nil,
		Terminal:     fakeTerminals(),
		Backends:     filesApps(),
		ProxyCADir:   "",
		ProxyRootCAs: nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	srv.Close()
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Errorf("socket must be removed on close: %v", err)
	}
}

func TestLogTrimsHead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d", "serve.log")
	w, err := server.OpenLog(path, 1000)
	if err != nil {
		t.Fatal(err)
	}
	for range 100 {
		line := strings.Repeat("x", 30) + "\n"
		if _, err := w.Write([]byte(line)); err != nil {
			t.Fatal(err)
		}
	}
	w.Close()
	b, _ := os.ReadFile(path)
	if len(b) > 1000 || len(b) == 0 {
		t.Errorf("size %d", len(b))
	}
	if !strings.HasPrefix(string(b), "xxx") || !strings.HasSuffix(string(b), "\n") {
		t.Errorf("must keep whole lines")
	}
	// 開くときに上限を超えていれば捨てる。
	os.WriteFile(path, []byte(strings.Repeat("y\n", 2000)), 0o600)
	w, err = server.OpenLog(path, 1000)
	if err != nil {
		t.Fatal(err)
	}
	w.Close()
	if st, _ := os.Stat(path); st.Size() > 1000 {
		t.Errorf("size after open %d", st.Size())
	}
}

func TestLogPath(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/s")
	if p, _ := server.LogPath(); p != "/s/shijimi-editor/serve.log" {
		t.Error(p)
	}
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "/h")
	if p, _ := server.LogPath(); p != "/h/.local/state/shijimi-editor/serve.log" {
		t.Error(p)
	}
}

func TestSupersede(t *testing.T) {
	_, sock := start(t)
	ctx := context.Background()

	got := make(chan *rpc.Message, 4)
	raw, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	first := rpc.NewConn(raw, rpc.JSON{MaxLine: 0}, func(_ context.Context, m *rpc.Message) (any, error) {
		got <- m
		return nil, nil
	})
	defer first.Close()
	var h1 server.HelloResult
	if err := first.Call(ctx, "session.hello", hello(server.Protocol.Major), &h1); err != nil {
		t.Fatal(err)
	}
	if h1.Supersedes != nil {
		t.Errorf("first hello must not supersede: %+v", h1.Supersedes)
	}

	second := dial(t, sock)
	p := hello(server.Protocol.Major)
	p["client"] = map[string]string{"name": "second", "version": "1", "kind": "native"}
	var h2 server.HelloResult
	if err := second.Call(ctx, "session.hello", p, &h2); err != nil {
		t.Fatal(err)
	}
	if h2.Supersedes == nil || h2.Supersedes.Client.Name != "test" || h2.Supersedes.ConnectedAt.IsZero() {
		t.Fatalf("supersedes: %+v", h2.Supersedes)
	}

	select {
	case m := <-got:
		if m.Method != "session.superseded" || !strings.Contains(string(m.Params), `"second"`) {
			t.Errorf("notification: %s %s", m.Method, m.Params)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("session.superseded not received")
	}
	select {
	case <-first.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("first connection not closed")
	}
	if err := first.Call(ctx, "session.ping", struct{}{}, nil); err == nil {
		t.Error("request on closed connection must fail")
	}
	// 新しい持ち主は普通に使える。
	if err := second.Call(ctx, "session.ping", struct{}{}, nil); err != nil {
		t.Fatal(err)
	}
	var h3 server.HelloResult
	if err := dial(t, sock).Call(ctx, "session.hello", hello(server.Protocol.Major), &h3); err != nil {
		t.Fatal(err)
	}
	if h3.Supersedes == nil || h3.Supersedes.Client.Name != "second" {
		t.Errorf("the third window supersedes %+v, want the second", h3.Supersedes)
	}
}

// 後からつないだ Window に引き継がれた接続の要求は、接続が閉じる前に届いても、行わずに not_owner で断る。
func TestNotOwnerAfterSupersede(t *testing.T) {
	srv, sock := start(t)
	ctx := context.Background()
	for _, m := range []string{"session.ping", "server.info", "session.hello"} {
		// 断る返事よりも先に、接続が閉じることがある。返事が届くまで繰り返す
		waitFor(t, "the reply to "+m, func() bool {
			first, second := dial(t, sock), dial(t, sock)
			if err := first.Call(ctx, "session.hello", hello(server.Protocol.Major), nil); err != nil {
				t.Fatal(err)
			}
			h := srv.watch.holdNext()
			helloed := make(chan error, 1)
			go func() { helloed <- second.Call(ctx, "session.hello", hello(server.Protocol.Major), nil) }()
			<-h.entered
			replied := make(chan error, 1)
			go func() { replied <- first.Call(ctx, m, hello(server.Protocol.Major), nil) }()
			time.Sleep(5 * time.Millisecond) // 要求が serve に届くまで
			close(h.release)
			if err := <-helloed; err != nil {
				t.Fatal(err)
			}
			err := <-replied
			if err == nil {
				t.Fatalf("%s of a superseded window was accepted", m)
			}
			e, ok := err.(*rpc.Error)
			if ok && e.Code != rpc.CodeNotOwner {
				t.Fatalf("%s: %v", m, err)
			}
			return ok
		})
	}
}

func isCode(err error, code int) bool {
	e, ok := err.(*rpc.Error)
	return ok && e.Code == code
}
