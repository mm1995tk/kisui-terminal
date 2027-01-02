package commands_test

// kisui serve なしで確かめられること。本物の serve・ターミナル・Window とつないだ動きは app/core/server のテストが確かめる。

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/commands"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// fakeHost は、kisui serve の代わり。
type fakeHost struct {
	mu   sync.Mutex
	caps []string
	// gone は、Window がつながっていない印
	gone bool
	// handed は、もう引き継いだ印
	handed error
	told   []note
	// heard は、通知を受けた Window がすること。nil なら何もしない
	heard func(method string, params map[string]any)
}

// note は、Window への通知。
type note struct {
	method string
	params map[string]any
}

func (h *fakeHost) Notify(method string, params any) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.gone {
		return false
	}
	p := params.(map[string]any)
	h.told = append(h.told, note{method: method, params: p})
	if h.heard != nil {
		go h.heard(method, p)
	}
	return true
}

func (h *fakeHost) Capabilities() ([]string, bool) { return h.caps, !h.gone }

func (h *fakeHost) While(f func()) error {
	if h.handed == nil {
		f()
	}
	return h.handed
}

func (h *fakeHost) WaitHandover() bool { return h.handed != nil }
func (h *fakeHost) HandedOver() bool   { return h.handed != nil }

func (h *fakeHost) File(string) (workspace.Extra, error) {
	return workspace.Extra{}, errors.New("no file")
}

func (h *fakeHost) App(string, string, string) (workspace.Extra, error) {
	return workspace.Extra{}, errors.New("no app")
}

// wait は、method の通知を待つ。
func (h *fakeHost) wait(t *testing.T, method string) map[string]any {
	t.Helper()
	for range 2000 {
		h.mu.Lock()
		i := slices.IndexFunc(h.told, func(n note) bool { return n.method == method })
		if i >= 0 {
			defer h.mu.Unlock()
			return h.told[i].params
		}
		h.mu.Unlock()
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("no %s", method)
	return nil
}

// testToken は、fakePane の秘密。
const testToken = "secret"

// fakePane は、生きているターミナルのペイン。from は、作った側のペインの系譜。
func fakePane(id, name string, from ...workspace.Origin) *workspace.Pane {
	return workspace.NewPane(id, "w1", testToken, name, from, false, &apphost.Program{
		State: func() apphost.State {
			return apphost.State{Alive: true, PID: 0, Title: "", Folder: "/", Loses: apphost.LosesNothing}
		},
		ReadFolder: func() (string, bool) { return "/", true },
		End:        func() {},
		Discard:    func() {},
		Screen: &apphost.Screen{
			Read: func(int) (string, error) { return "the screen of " + id, nil },
			Size: func() (int, int) { return 80, 24 },
		},
		Input: nil, Restart: nil, Handover: nil,
	})
}

// served は、頼みを受けている Manager と、その口。
type served struct {
	*commands.Manager
	sock string
}

// start は、panes のある Manager で、頼みを受け始める。
func start(t *testing.T, h *fakeHost, panes ...*workspace.Pane) served {
	t.Helper()
	return startWith(t, h, nil, panes...)
}

// startWith は start に、Deps を変える関数を足したもの。
func startWith(t *testing.T, h *fakeHost, mod func(*commands.Deps), panes ...*workspace.Pane) served {
	t.Helper()
	dir, err := os.MkdirTemp("", "kcmd") // Unix ソケットのパスは短くないと作れない
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	table := workspace.NewPanes()
	table.Adopt(len(panes), panes)
	log := slog.New(slog.DiscardHandler)
	sock := filepath.Join(dir, "p.rpc")
	d := commands.Deps{
		Log: log, SocketPath: sock, ServerID: func() string { return "here" }, ReachAll: nil, Panes: table,
		Workspaces: workspace.New(workspace.Deps{
			Log: log, Panes: table, Shells: nil, Contents: nil, Window: nil, Serving: nil,
			DefaultDir: func() string { return "/" }, StatePath: "", CwdInterval: 0,
		}),
		Apps: nil, AppNames: nil, ProgramOf: nil, Targets: h,
		AppCommand: func(panecmd.Request) func(context.Context) (panecmd.Reply, error) { return nil },
		Window:     h, PersonWait: time.Minute, Serving: h,
	}
	if mod != nil {
		mod(&d)
	}
	m := commands.New(d)
	m.Start()
	t.Cleanup(m.Stop)
	return served{Manager: m, sock: sock}
}

// ask は、1 行を頼んで、返事の 1 行と、そのあとの接続を返す。
func ask(t *testing.T, m served, line string) (map[string]any, net.Conn) {
	t.Helper()
	c, err := net.Dial("unix", m.sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	_, _ = c.Write([]byte(line + "\n"))
	b, err := bufio.NewReader(c).ReadBytes('\n')
	if err != nil {
		t.Fatalf("no reply to %.60s: %v", line, err)
	}
	var got map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	return got, c
}

// command は、ペイン pane の中のコマンドの頼み。more は足す項目。
func command(t *testing.T, pane, cmd string, more map[string]any) string {
	t.Helper()
	rq := map[string]any{"cmd": cmd, "pane": pane, "token": testToken}
	maps.Copy(rq, more)
	b, err := json.Marshal(rq)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func newHost(caps ...string) *fakeHost {
	return &fakeHost{mu: sync.Mutex{}, caps: caps, gone: false, handed: nil, told: nil, heard: nil}
}

// maxPrimaryLine は、頼みの 1 行の長さの上限（listen.go と同じ値）。
const maxPrimaryLine = 4 << 20

// 名乗り・知らない op・読めない行は、理由を付けて断る。版の違いとは言わない（code を付けない）ので、名乗った shj は、
// kisui の外と同じに動く。
func TestRefusesUnknownRequests(t *testing.T) {
	m := start(t, newHost())
	for _, line := range []string{
		`{"termId":"t1","socket":"/run/a.sock","pid":11,"protocol":1,"root":"/x"}`,
		`{"termId":"t1","socket":"/run/a.sock","pid":11,"protocol":99}`,
		`{"op":"split","termId":"t1","pid":11}`,
		`not json`,
		strings.Repeat("x", maxPrimaryLine+1),
	} {
		got, c := ask(t, m, line)
		if got["ok"] != false || got["error"] == "" || got["code"] != nil {
			t.Errorf("the reply to %.60s: %v", line, got)
		}
		_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
		if _, err := c.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("the connection stays open after %.60s", line)
		}
	}
}

// 秘密の合わない頼みと、引き継いだあとの頼みは断る。
func TestRefusesOutsidersAndAfterHandover(t *testing.T) {
	h := newHost()
	m := start(t, h, fakePane("t1", ""))
	if got, _ := ask(t, m, `{"cmd":"list","pane":"t1","token":"wrong"}`); got["code"] != panecmd.CodeNotInPane {
		t.Errorf("a wrong secret: %v", got)
	}
	h = newHost()
	h.handed = errors.New("handed over")
	m = start(t, h, fakePane("t1", ""))
	for _, cmd := range []string{"list", "mic"} {
		if got, _ := ask(t, m, command(t, "t1", cmd, nil)); got["error"] != "handed over" {
			t.Errorf("%s after the handover: %v", cmd, got)
		}
	}
}

// 名前か id で 1 つに決まるペインだけを指せる。引き継ぎで受け取った名前は重なっていることがあり、そのときは決めない。
func TestFindPane(t *testing.T) {
	nobody := workspace.Origin{Server: "", Pane: ""}
	all := func(d *commands.Deps) { d.ReachAll = func() bool { return true } }
	m := startWith(t, newHost(), all, fakePane("t1", ""), fakePane("t2", "foo"), fakePane("t3", "bar"))
	for target, want := range map[string]string{"foo": "t2", "bar": "t3", "t1": "t1"} {
		if got := readPane(t, m, nobody, target); !got.OK || got.ID != want || got.Text != "the screen of "+want {
			t.Errorf("read %q = %+v, want %s", target, got, want)
		}
	}
	if got := readPane(t, m, nobody, "nope"); got.OK || !strings.Contains(got.Error, "no pane has this name or id") {
		t.Errorf("read of no pane: %+v", got)
	}
	for _, name := range []string{"bar", "t3"} { // t3 は、古い版が付けた、別のペインの id の形の名前
		m := startWith(t, newHost(), all, fakePane("t1", name), fakePane("t3", "bar"))
		if got := readPane(t, m, nobody, name); got.OK || !strings.Contains(got.Error, "more than one pane has this name") {
			t.Errorf("read of %q, which two panes have: %+v", name, got)
		}
	}
}

// readPane は、ペイン from から中継された kisui pane read <target> の答え。
func readPane(t *testing.T, m served, from workspace.Origin, target string) panecmd.Reply {
	t.Helper()
	b, err := json.Marshal(map[string]any{"cmd": "read", "to": target, "from": from})
	if err != nil {
		t.Fatal(err)
	}
	r, err := m.RunRelayed(b)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// 届くのは、自分と、自分が作ったペインの先だけ。別の serve の同じ id のペインとは見分ける。
func TestReach(t *testing.T) {
	made := workspace.Origin{Server: "", Pane: "t1"}
	m := start(t, newHost(), fakePane("t1", ""), fakePane("t2", "", made), fakePane("t3", ""))
	for _, tc := range []struct {
		from   workspace.Origin
		target string
		ok     bool
	}{
		{made, "t1", true},
		{made, "t2", true},
		{made, "t3", false},
		{workspace.Origin{Server: "", Pane: "t2"}, "t1", false},
		{workspace.Origin{Server: "here", Pane: "t1"}, "t2", true},
		{workspace.Origin{Server: "there", Pane: "t1"}, "t2", false},
		{workspace.Origin{Server: "", Pane: ""}, "t2", false},
	} {
		if got := readPane(t, m, tc.from, tc.target); got.OK != tc.ok {
			t.Errorf("from %+v to %s: %+v", tc.from, tc.target, got)
		}
	}
}

// Window が答えなければ、時間切れを理由と一緒に返し、取り下げを知らせる。
func TestWithdrawsWithoutAnswer(t *testing.T) {
	for _, tc := range []struct {
		line           string
		asked, dropped string
	}{
		{command(t, "t1", "window", map[string]any{"command": "clipboard.history", "long": true}), "window.run", "window.runCancel"},
		{command(t, "t1", "open-tab", map[string]any{"machine": "local", "workspace": "w", "name": "x"}), "pane.relay", "pane.relayCancel"},
	} {
		h := newHost(commands.CapWindowRun)
		m := startWith(t, h, func(d *commands.Deps) { d.PersonWait = 300 * time.Millisecond }, fakePane("t1", ""))
		began := time.Now()
		got, _ := ask(t, m, tc.line)
		if e, _ := got["error"].(string); got["ok"] != false || !strings.Contains(e, "did not answer in time") {
			t.Fatalf("%s: no answer: %v", tc.asked, got)
		}
		if d := time.Since(began); d < 250*time.Millisecond {
			t.Errorf("%s: gave up after %v, before the wait", tc.asked, d)
		}
		q := h.wait(t, tc.asked)
		if id := h.wait(t, tc.dropped)["id"]; id != q["id"] || q["pane"] != "t1" {
			t.Errorf("%s %v, withdraws %v", tc.asked, q, id)
		}
		// 作るタブに持たせる系譜（自分の serverId 付き）も渡す
		want := []workspace.Origin{{Server: "here", Pane: "t1"}}
		if a, ok := q["ancestry"].([]workspace.Origin); tc.asked == "pane.relay" && (!ok || !slices.Equal(a, want)) {
			t.Errorf("ancestry %v, want %v", q["ancestry"], want)
		}
	}
}

// Window の答えは、頼んだコマンドにだけ届く。知らない通知は受けない。
func TestAnswer(t *testing.T) {
	h := newHost(commands.CapWindowRun)
	m := start(t, h, fakePane("t1", ""))
	h.heard = func(_ string, params map[string]any) {
		m.Answer("window.ran", json.RawMessage(`{"id":"x99","result":{"n":0}}`))
		m.Answer("window.ran", json.RawMessage(`{"id":"`+params["id"].(string)+`","result":{"n":1}}`))
	}
	got, _ := ask(t, m, command(t, "t1", "window", map[string]any{"command": "tab.list"}))
	if r, _ := got["result"].(map[string]any); got["ok"] != true || r["n"] != 1.0 {
		t.Errorf("the reply: %v", got)
	}
	if m.Answer("db.answer", nil) {
		t.Error("takes the answer to an app")
	}
}
