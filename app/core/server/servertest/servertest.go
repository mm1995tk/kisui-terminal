// Package servertest は、App の裏の処理（app/core/apphost）のテストが、本物の kisui serve に差し込んで確かめるための道具。
// Window の役（Dial・Connect）と、ペインの中のコマンドの役（Pane）をする。
package servertest

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/ctl"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server"
)

// Conn は Window の役の接続。
type Conn = rpc.Conn

// Start は、spec を差し込んだ serve を動かす。ターミナルのペインの中は空（idleTerminals。App のテストは、ほかの App の
// ターミナルを使わない）。now は serve の時計（nil なら time.Now）。テストが終わると止める。
func Start(t testing.TB, spec apphost.Spec, now func() time.Time) (srv *server.Server, sock string) {
	t.Helper()
	// Unix ソケットのパスは短くないと作れない。
	dir, err := os.MkdirTemp("", "shjsrv")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	home := filepath.Join(dir, "home")
	if err := os.Mkdir(home, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", "/bin/sh") // workspace.create の最初のターミナルのシェル（動かさないが、serve が確かめる）
	// シェルを始めると、起動ファイルの包みなどをキャッシュに書き出す。ユーザーのキャッシュに書かない。
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	sock = filepath.Join(dir, "serve.rpc")
	srv, err = server.Listen(server.Options{
		SocketPath:   sock,
		Shj:          server.Shj{Version: "v1", Commit: "abc", Channel: "stable"},
		Logger:       nil,
		IdleStop:     0,
		IdleCheck:    0,
		StartDir:     home,
		Shell:        "",
		ReadDefaults: nil,
		ReadIdleStop: nil,
		PaneReachAll: nil,
		Apps:         nil,
		StatePath:    "",
		CwdInterval:  20 * time.Millisecond,
		Now:          now,
		Terminal:     idleTerminals(),
		Backends:     []apphost.Spec{spec},
		ProxyCADir:   "",
		ProxyRootCAs: nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = srv.Serve(context.Background()); close(done) }()
	t.Cleanup(func() { srv.Close(); <-done })
	return srv, sock
}

// Hello は session.hello の引数。
func Hello() map[string]any {
	return map[string]any{
		"protocol": server.Protocol,
		"client":   server.ClientInfo{Name: "test", Version: "0", Kind: "web"},
		"encoding": []string{"json"},
	}
}

// Dial は、session.hello の前の接続。
func Dial(t testing.TB, sock string) *Conn {
	t.Helper()
	return dial(t, sock, nil)
}

func dial(t testing.TB, sock string, h rpc.Handler) *Conn {
	t.Helper()
	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	cn := rpc.NewConn(c, rpc.JSON{MaxLine: 0}, h)
	t.Cleanup(func() { cn.Close() })
	return cn
}

// Connect は、session.hello を済ませた接続（持ち主になる）と、それに届いた通知。
func Connect(t testing.TB, sock string) (*Conn, *Notes) {
	t.Helper()
	n := &Notes{mu: sync.Mutex{}, got: nil}
	c := dial(t, sock, n.handle)
	if err := c.Call(context.Background(), "session.hello", Hello(), nil); err != nil {
		t.Fatal(err)
	}
	return c, n
}

// Notes は、Window に届いた通知。
type Notes struct {
	mu  sync.Mutex
	got []*rpc.Message
}

func (n *Notes) handle(_ context.Context, m *rpc.Message) (any, error) {
	if m.IsNotification() {
		n.mu.Lock()
		n.got = append(n.got, m)
		n.mu.Unlock()
	}
	return nil, nil
}

// All は、method の通知の中身を届いた順に返す。
func (n *Notes) All(method string) []json.RawMessage {
	n.mu.Lock()
	defer n.mu.Unlock()
	var out []json.RawMessage
	for _, m := range n.got {
		if m.Method == method {
			out = append(out, m.Params)
		}
	}
	return out
}

// Pane は、ペインの中のコマンドの役。
type Pane struct {
	sock, id, token string
}

// OpenPane は、c にワークスペースを作らせ、その最初のターミナルのペインを返す。
func OpenPane(t testing.TB, srv *server.Server, sock string, c *Conn) Pane {
	t.Helper()
	var r struct {
		TermID string `json:"termId"`
	}
	if err := c.Call(context.Background(), "workspace.create", map[string]any{}, &r); err != nil {
		t.Fatal(err)
	}
	return Pane{sock: filepath.Join(filepath.Dir(sock), ctl.ServePrimaryName), id: r.TermID, token: srv.PaneTokenForTest(t, r.TermID)}
}

// Send は rq を送り、返事を待たずに接続を返す。閉じるのは呼ぶ側（コマンドが止められた役）。
func (p Pane) Send(t testing.TB, rq panecmd.Request) net.Conn {
	t.Helper()
	rq.Pane, rq.Token = p.id, p.token
	c, err := net.Dial("unix", p.sock)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(rq)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write(append(b, '\n')); err != nil {
		t.Fatal(err)
	}
	return c
}

// Do は rq を送り、返事を待つ。
func (p Pane) Do(t testing.TB, rq panecmd.Request) panecmd.Reply {
	t.Helper()
	c := p.Send(t, rq)
	defer c.Close()
	var r panecmd.Reply
	if err := json.NewDecoder(bufio.NewReader(c)).Decode(&r); err != nil {
		t.Fatal(err)
	}
	return r
}

// WaitFor は、f が true になるまで待つ。what は、ならなかったときに出す言葉。
func WaitFor(t testing.TB, what string, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !f() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout: %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
