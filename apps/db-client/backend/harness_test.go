package backend

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/driver/dbtest"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/server"
	"github.com/mm1995tk/kisui-terminal/core/server/servertest"
)

func TestMain(m *testing.M) {
	code := m.Run()
	dbtest.Stop() // bothDB などが立てた DB のサーバー
	os.Exit(code)
}

// dbHarness は、DB の裏の処理を差し込んだ serve。
type dbHarness struct {
	*server.Server
	m *manager

	mu sync.Mutex
	// client は、最後に要求を送った Window の接続。
	client apphost.Client
}

// lastClient は、最後に要求を送った Window の接続。
func (h *dbHarness) lastClient() apphost.Client {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.client
}

// watched は、要求を送った接続を h に控える manager。
type watched struct {
	*manager
	h *dbHarness
}

func (w watched) Request(ctx context.Context, from apphost.Client, method string, params json.RawMessage) (any, error) {
	w.h.mu.Lock()
	w.h.client = from
	w.h.mu.Unlock()
	return w.manager.Request(ctx, from, method, params)
}

// startDB は、opts の DB の裏の処理を差し込んだ serve を動かす。
func startDB(t *testing.T, opts options) (*dbHarness, string) {
	t.Helper()
	return startDBAt(t, opts, nil)
}

// startDBAt は startDB に、serve の時計（nil なら time.Now）を足したもの。
func startDBAt(t *testing.T, opts options, now func() time.Time) (*dbHarness, string) {
	t.Helper()
	h := &dbHarness{Server: nil, m: nil, mu: sync.Mutex{}, client: nil}
	spec := newSpec(opts)
	spec.New = func(host apphost.Host) apphost.Backend {
		h.m = newManager(host, opts)
		return watched{manager: h.m, h: h}
	}
	srv, sock := servertest.Start(t, spec, now)
	h.Server = srv
	return h, sock
}

// helloed は、session.hello を済ませた接続（持ち主になる）。
func helloed(t *testing.T, sock string) *servertest.Conn {
	t.Helper()
	c, _ := servertest.Connect(t, sock)
	return c
}
