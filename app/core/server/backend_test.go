package server_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server"
)

// fakeBackend は、App "fake" の裏の処理の役。
type fakeBackend struct {
	host apphost.Host
	// busy は、fake.wait と fake-wait が始まると送り、release が閉じると終わる。
	busy, release chan struct{}

	mu   sync.Mutex
	from apphost.Client // 最後の要求の接続
	gone int            // OwnerGone が呼ばれた回数
}

func (b *fakeBackend) Request(_ context.Context, from apphost.Client, method string, params json.RawMessage) (any, error) {
	b.mu.Lock()
	b.from = from
	b.mu.Unlock()
	switch method {
	case "fake.echo":
		return params, nil
	case "fake.wait":
		b.busy <- struct{}{}
		<-b.release
		return struct{}{}, nil
	}
	return nil, apphost.Errorf(apphost.CodeMethodNotFound, "method not found: %s", method)
}

func (b *fakeBackend) Command(ctx context.Context, rq panecmd.Request) (panecmd.Reply, error) {
	switch rq.Cmd {
	case "fake-wait":
		b.busy <- struct{}{}
		<-b.release
	case "fake-denied":
		return panecmd.Reply{}, &apphost.CommandError{Code: panecmd.CodeDenied, Msg: "no"}
	case "fake-ask":
		raw, err := b.host.Ask(ctx, apphost.Question{Method: "fake.ask", Params: map[string]any{"text": rq.Text}, Wait: 300 * time.Millisecond, Withdraw: "fake.withdraw"})
		return panecmd.Reply{OK: false, Error: "", Code: "", ID: "", Update: nil, Panes: nil, Text: "", DB: raw, Result: nil}, err
	}
	return panecmd.Reply{OK: false, Error: "", Code: "", ID: "", Update: nil, Panes: nil, Text: "", DB: nil, Result: nil}, nil
}

func (b *fakeBackend) OwnerGone() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.gone++
}

func (b *fakeBackend) state() (from apphost.Client, gone int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.from, b.gone
}

func startFake(t *testing.T) (*fakeBackend, *testServer, string) {
	t.Helper()
	b := &fakeBackend{host: nil, busy: make(chan struct{}, 1), release: make(chan struct{}), mu: sync.Mutex{}, from: nil, gone: 0}
	srv, sock := startFastWith(t, func(o *server.Options) {
		o.Backends = []apphost.Spec{{Name: "fake", Capabilities: []string{"fake", "fake-2"}, Files: nil, New: func(h apphost.Host) apphost.Backend {
			b.host = h
			return b
		}}}
	})
	return b, srv, sock
}

// fakePane は、ペインの中のコマンドの役。cmd（と text）を頼む。
func fakePane(t *testing.T, srv *testServer, sock string, c *rpc.Conn) func(cmd, text string) panecmd.Reply {
	t.Helper()
	_, first := createWS(t, c)
	token := termToken(t, srv, first)
	return func(cmd, text string) panecmd.Reply {
		var rq panecmd.Request
		rq.Cmd, rq.Text, rq.Pane, rq.Token = cmd, text, first, token
		return paneCmdDo(t, sock, rq)
	}
}

// App の名前で始まる要求だけが、hello のあとに App に渡る。
func TestBackendRequest(t *testing.T) {
	_, _, sock := startFake(t)
	c := dial(t, sock)
	ctx := context.Background()
	if e, ok := c.Call(ctx, "fake.echo", struct{}{}, nil).(*rpc.Error); !ok || e.Code != rpc.CodeInvalidRequest {
		t.Errorf("before hello: %v", e)
	}
	var h server.HelloResult
	if err := c.Call(ctx, "session.hello", hello(server.Protocol.Major), &h); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(h.Capabilities, "fake") || !slices.Contains(h.Capabilities, "fake-2") || !slices.Contains(h.Capabilities, server.CapHandover) {
		t.Errorf("capabilities: %v", h.Capabilities)
	}
	var got map[string]int
	if err := c.Call(ctx, "fake.echo", map[string]int{"n": 3}, &got); err != nil || got["n"] != 3 {
		t.Errorf("echo: %v %v", got, err)
	}
	for _, method := range []string{"fake.nosuch", "fakes.echo", "db.connections"} {
		if e, ok := c.Call(ctx, method, struct{}{}, nil).(*rpc.Error); !ok || e.Code != rpc.CodeMethodNotFound {
			t.Errorf("%s: %v", method, e)
		}
	}
}

// App の仕事が続いている間も、serve の引き継ぎは待たない。
func TestHandoverDoesNotWaitForBackends(t *testing.T) {
	b, srv, sock := startFake(t)
	c, _ := termClient(t, sock)
	do := fakePane(t, srv, sock, c)
	var wg sync.WaitGroup
	free := func(what string) {
		t.Helper()
		<-b.busy
		// 引き継ぎは、状態を変える仕事が全部止まってから、状態を渡す
		given := make(chan bool, 1)
		go func() {
			got, _ := askSuccessor(t, c, sock, frame{Type: "hello", Versions: []int{2}, Error: "", State: nil, Accepts: nil})
			given <- got.State != nil
		}()
		select {
		case ok := <-given:
			if !ok {
				t.Errorf("no state was handed over during the %s", what)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("the handover waits for the %s", what)
		}
	}
	wg.Go(func() { _ = c.Call(context.Background(), "fake.wait", struct{}{}, nil) })
	free("request")
	wg.Go(func() { do("fake-wait", "") })
	free("command")
	close(b.release)
	wg.Wait()
}

// 持ち主の接続が切れたとき・替わったときに App に知らせ、持ち主でなくなった接続のために覚えさせない。
func TestBackendOwner(t *testing.T) {
	b, _, sock := startFake(t)
	ask := func(c *rpc.Conn) apphost.Client {
		t.Helper()
		if err := c.Call(context.Background(), "fake.echo", struct{}{}, nil); err != nil {
			t.Fatal(err)
		}
		from, _ := b.state()
		return from
	}
	owner := func(from apphost.Client) bool {
		ran := false
		ok := b.host.WhileOwner(from, func() { ran = true })
		if ok != ran {
			t.Errorf("WhileOwner: %v, but f ran: %v", ok, ran)
		}
		return ok
	}
	c1, _ := termClient(t, sock)
	first := ask(c1)
	if !owner(first) || owner(nil) {
		t.Error("only the first connection is the owner")
	}
	c2, _ := termClient(t, sock)
	if _, gone := b.state(); gone != 1 {
		t.Errorf("told %d times that the owner changed, want 1", gone)
	}
	second := ask(c2)
	if owner(first) || !owner(second) {
		t.Error("only the second connection is the owner")
	}
	c2.Close()
	waitFor(t, "the owner is gone", func() bool { _, gone := b.state(); return gone == 2 })
	if owner(second) {
		t.Error("a closed connection is the owner")
	}
}

// ペインの中のコマンドの頼み：断りの Code が届き、Window への頼みは、答え・時間切れ・Window が無いことのどれかで終わる。
func TestBackendCommand(t *testing.T) {
	_, srv, sock := startFake(t)
	c, nt := termClient(t, sock)
	do := fakePane(t, srv, sock, c)
	if r := do("fake-denied", ""); r.OK || r.Error != "no" || r.Code != panecmd.CodeDenied {
		t.Errorf("refused: %+v", r)
	}

	asked := func(n int) (id string) {
		t.Helper()
		var p struct{ ID, Text string }
		waitFor(t, "fake.ask", func() bool {
			all := nt.all("fake.ask")
			return len(all) == n && json.Unmarshal(*all[n-1], &p) == nil
		})
		if p.ID == "" || p.Text != "hi" {
			t.Fatalf("fake.ask: %+v", p)
		}
		return p.ID
	}
	done := make(chan panecmd.Reply, 1)
	go func() { done <- do("fake-ask", "hi") }()
	if err := c.Notify("fake.answer", map[string]any{"id": asked(1), "yes": true}); err != nil {
		t.Fatal(err)
	}
	if r := <-done; !r.OK || !strings.Contains(string(r.DB), `"yes":true`) {
		t.Errorf("answered: %+v", r)
	}

	go func() { done <- do("fake-ask", "hi") }()
	id := asked(2)
	if r := <-done; r.OK || r.Error != apphost.ErrNoAnswer.Error() {
		t.Errorf("not answered: %+v", r)
	}
	waitFor(t, "fake.withdraw", func() bool {
		all := nt.all("fake.withdraw")
		var p struct{ ID string }
		return len(all) == 1 && json.Unmarshal(*all[0], &p) == nil && p.ID == id
	})

	c.Close()
	waitFor(t, "the window is gone", func() bool { return do("fake-ask", "hi").Error == apphost.ErrNoWindow.Error() })
}
