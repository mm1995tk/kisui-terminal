package backend_test

import (
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend"
)

// シェルを始めると、起動ファイルの包みと pbcopy・pbpaste をキャッシュに書き出す（shellinit.Command）。
// ユーザーのキャッシュに書かないよう、テストの間だけのフォルダに向ける（Linux。macOS は ~/Library/Caches のまま）。
func TestMain(m *testing.M) {
	cache, err := os.MkdirTemp("", "kisui-terminal-test-cache-*")
	if err == nil {
		os.Setenv("XDG_CACHE_HOME", cache)
	}
	code := m.Run()
	if cache != "" {
		os.RemoveAll(cache)
	}
	os.Exit(code)
}

// host は、本体（app/core/server）の役。ペインの表と、Window に届いた term.output・term.title、ペインごとの term.exit を持つ。
type host struct {
	mgr apphost.Terminals

	mu    sync.Mutex
	terms map[string]*apphost.Program
	out   map[string][]byte
	last  map[string]int64 // 最後に届いた term.output の seq
	title map[string]string
	exits map[string]map[string]any

	log        *slog.Logger
	onOutput   func(seq int64, data []byte) // あれば、term.output が届くたびに呼ぶ（image_test.go の window）
	configured string                       // 今の設定ファイルの [server] shell
}

func newHost(t *testing.T) *host {
	t.Helper()
	return serve(t, slog.New(slog.DiscardHandler), backend.Spec())
}

// newHostAck は、Window の ack を ack だけ待つ newHost。
func newHostAck(t *testing.T, ack time.Duration) *host {
	t.Helper()
	return serve(t, slog.New(slog.DiscardHandler), backend.SpecWith(backend.Waits{Ack: ack, SendWrite: 5 * time.Second, ReadScreen: 5 * time.Second}))
}

// serve は、spec のターミナルを動かす本体の役を作る。
func serve(t *testing.T, log *slog.Logger, spec apphost.TerminalSpec) *host {
	t.Helper()
	h := &host{
		mgr: nil, mu: sync.Mutex{},
		terms: map[string]*apphost.Program{}, out: map[string][]byte{}, last: map[string]int64{}, title: map[string]string{}, exits: map[string]map[string]any{},
		log: log, onOutput: nil, configured: "",
	}
	h.mgr = spec.New(h)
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

func (h *host) Log() *slog.Logger { return h.log }

func (h *host) ConfiguredShell() string { return h.configured }

func (h *host) Notify(method string, params any) bool {
	p, ok := params.(map[string]any)
	if !ok {
		return true
	}
	id, _ := p["termId"].(string)
	if title, ok := p["title"].(string); ok && method == "term.title" {
		h.mu.Lock()
		h.title[id] = title
		h.mu.Unlock()
	}
	if method != "term.output" {
		return true
	}
	seq, _ := p["seq"].(int64)
	data, _ := p["data"].(string)
	b, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return false
	}
	h.mu.Lock()
	h.out[id] = append(h.out[id], b...)
	h.last[id] = seq
	onOutput := h.onOutput
	h.mu.Unlock()
	if onOutput != nil {
		onOutput(seq, b)
	}
	return true
}

func (h *host) Exited(id string, _ *apphost.Program, exit map[string]any) {
	h.mu.Lock()
	h.exits[id] = exit
	h.mu.Unlock()
}

// start は、/bin/sh をペイン id で始める（args があれば、その引数の sh のコマンド）。
func (h *host) start(t *testing.T, id string, args ...string) *apphost.Program {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	var argv []string
	if len(args) > 0 {
		argv = append([]string{"/bin/sh"}, args...)
	}
	x, err := h.mgr.Start(id, apphost.TerminalOptions{
		Shell: "/bin/sh", Argv: argv, Dir: t.TempDir(), Env: nil, Tools: apphost.PaneTools{ShjDir: "", KisuiExe: ""}, Cols: 80, Rows: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	h.terms[id] = x
	return x
}

// adopt は、前の serve から受け取った st を、ペイン id として動かし始める。
func (h *host) adopt(t *testing.T, id string, st apphost.TerminalHandover) *apphost.Program {
	t.Helper()
	x, err := h.mgr.Adopt(id, st)
	if err != nil {
		t.Fatal(err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.terms[id] = x
	x.Handover.Resume()
	return x
}

// busy は、シェルのほかにプログラムが前面で動いているか。
func busy(x *apphost.Program) bool { return x.State().Loses == apphost.LosesRunning }

func (h *host) output(id string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return string(h.out[id])
}

// sent は、Window に届いた出力の長さと、最後の seq。
func (h *host) sent(id string) (n int, last int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.out[id]), h.last[id]
}

// ack は、Window が seq まで処理したと言う（term.ack）。
func (h *host) ack(id string, seq int64) {
	b, _ := json.Marshal(map[string]any{"termId": id, "seq": seq})
	h.mgr.Ack(b)
}

// ackUntil は、届いた分を ack しながら、出力に want が入るまで待つ。
func (h *host) ackUntil(t *testing.T, id, want string) {
	t.Helper()
	waitFor(t, want, func() bool {
		_, last := h.sent(id)
		h.ack(id, last)
		return strings.Contains(h.output(id), want)
	})
}

// snapshot は、Window が term.attach で受け取るもの。
type snapshot struct {
	seq        int64
	screen     []byte
	cols, rows int
}

func (h *host) attach(t *testing.T, id string) snapshot {
	t.Helper()
	r, err := h.request("term.attach", map[string]any{"termId": id})
	if err != nil {
		t.Fatal(err)
	}
	m := r.(map[string]any)
	screen, err := base64.StdEncoding.DecodeString(m["snapshot"].(string))
	if err != nil {
		t.Fatal(err)
	}
	return snapshot{seq: m["seq"].(int64), screen: screen, cols: m["cols"].(int), rows: m["rows"].(int)}
}

func isCode(err error, code int) bool {
	e, ok := err.(*apphost.Error)
	return ok && e.Code == code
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
