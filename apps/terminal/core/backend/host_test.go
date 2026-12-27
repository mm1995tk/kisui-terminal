package backend

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// host は、本体（core/server）の役。ペインの表と、Window に届いた term.output・ペインごとの term.exit を持つ。
type host struct {
	mgr *manager

	mu    sync.Mutex
	terms map[string]apphost.Terminal
	out   map[string][]byte
	exits map[string]map[string]any
}

func newHost(t *testing.T) *host {
	t.Helper()
	h := &host{
		mgr: nil, mu: sync.Mutex{},
		terms: map[string]apphost.Terminal{}, out: map[string][]byte{}, exits: map[string]map[string]any{},
	}
	h.mgr = newManager(h)
	t.Cleanup(func() {
		h.mu.Lock()
		for _, x := range h.terms {
			x.Discard()
		}
		h.mu.Unlock()
		h.mgr.Wait()
	})
	return h
}

func (h *host) Log() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func (h *host) Notify(method string, params any) bool {
	p, ok := params.(map[string]any)
	if !ok || method != "term.output" {
		return true
	}
	id, _ := p["termId"].(string)
	data, _ := p["data"].(string)
	b, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return false
	}
	h.mu.Lock()
	h.out[id] = append(h.out[id], b...)
	h.mu.Unlock()
	return true
}

func (h *host) Terminal(id string) (apphost.Terminal, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	x, ok := h.terms[id]
	if !ok {
		return nil, apphost.Errorf(apphost.CodeNotFound, "no such terminal: %s", id)
	}
	return x, nil
}

func (h *host) Exited(id string, _ apphost.Terminal, exit map[string]any) {
	h.mu.Lock()
	h.exits[id] = exit
	h.mu.Unlock()
}

// start は、/bin/sh をペイン id で始める（args があれば、その引数で）。
func (h *host) start(t *testing.T, id string, args ...string) *terminal {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	x, err := h.mgr.Start(id, apphost.TerminalOptions{Shell: "/bin/sh", Args: args, Dir: t.TempDir(), Env: nil, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	h.terms[id] = x
	return x.(*terminal)
}

func (h *host) output(id string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return string(h.out[id])
}

func (h *host) exited(id string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.exits[id] != nil
}

func (h *host) request(method string, params map[string]any) (any, error) {
	b, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	return h.mgr.Request(method, b)
}

// typeIn は、Window が term.input で s を打つ。
func (h *host) typeIn(t *testing.T, id, s string) {
	t.Helper()
	if _, err := h.request("term.input", map[string]any{"termId": id, "data": base64.StdEncoding.EncodeToString([]byte(s))}); err != nil {
		t.Fatal(err)
	}
}

func waitFor(t *testing.T, what string, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !f() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout: %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
