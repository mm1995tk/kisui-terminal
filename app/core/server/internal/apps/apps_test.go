package apps_test

// kisui serve なしで確かめられること。本物の serve とつないだ動きは app/core/server のテストが確かめる。

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/apps"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/install"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// appStderrTail は、app.exit に入れる標準エラー出力の長さの上限（app.go と同じ値）。
const appStderrTail = 4 << 10

// fakePanes は、App のペインの表の代わり。mu を持つと、App のペインの後片付けと始め直しを待たせる。
type fakePanes struct {
	mu     sync.Mutex
	extras map[string]workspace.Extra
	closed []string
}

func (p *fakePanes) ExtraOf(_, id string) (workspace.Extra, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.extras[id]
	return e, ok
}

func (p *fakePanes) CloseExtra(_, id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.extras, id)
	p.closed = append(p.closed, id)
}

func (p *fakePanes) Relaunch(string, string, workspace.AppLaunch) {}

func (p *fakePanes) Snapshot() ([]*workspace.Info, string) { return nil, "" }

func (p *fakePanes) closedOnes() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.closed)
}

// window は、届いた通知を覚える Window（apps.Viewer と Deps.Notify）。
type window struct {
	mu  sync.Mutex
	got map[string][]map[string]any
}

func (w *window) Notify(method string, params any) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.got[method] = append(w.got[method], params.(map[string]any))
	return nil
}

func (w *window) all(method string) []map[string]any {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.got[method])
}

// waitExit は、最初の app.exit を待つ。
func (w *window) waitExit(t *testing.T) (code int, reason string) {
	t.Helper()
	waitFor(t, "app.exit", func() bool { return len(w.all("app.exit")) > 0 })
	e := w.all("app.exit")[0]
	return e["code"].(int), e["error"].(string)
}

// serve は、ペイン x1 の App を持つ Manager と、そのまわりの代わり。
type serve struct {
	*apps.Manager
	panes *fakePanes
	win   *window
	e     workspace.Extra
	given bool // 次の serve に渡した。止めたままにする
}

func newServe(t *testing.T) *serve {
	t.Helper()
	e := workspace.Extra{ID: "x1", Kind: workspace.KindApp, App: "fake", Path: t.TempDir(), Over: "", MIME: "", Size: 0, EnvPath: "", Ancestors: nil, Launch: nil}
	p := &fakePanes{mu: sync.Mutex{}, extras: map[string]workspace.Extra{"x1": e}, closed: nil}
	w := &window{mu: sync.Mutex{}, got: map[string][]map[string]any{}}
	s := &serve{
		Manager: apps.New(apps.Deps{
			Log: slog.New(slog.DiscardHandler), Names: []string{"fake"}, Panes: p,
			Notify:       func(method string, params any) bool { return w.Notify(method, params) == nil },
			WhileServing: func(f func()) { f() },
		}),
		panes: p, win: w, e: e, given: false,
	}
	t.Cleanup(func() {
		if !s.given {
			s.CloseAll()
			s.WaitEnding()
		}
	})
	return s
}

// startScript は、シェルスクリプト script を App として、ペイン x1 で始めた serve。
func startScript(t *testing.T, script string) *serve {
	t.Helper()
	useScript(t, script)
	s := newServe(t)
	if _, err := s.Open("w1", s.e); err != nil {
		t.Fatal(err)
	}
	return s
}

// useScript は、これから始める App を script にする。
func useScript(t *testing.T, script string) {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "kisui")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	install.SetExecutableForTest(t, func() (string, error) { return exe, nil })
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

// pause は、引き継ぎのために止める。resume は、止めたのと逆の順に戻す。
func (s *serve) pause(t *testing.T) (resume func()) {
	t.Helper()
	var undo []func()
	if err := s.Pause(func(f func()) { undo = append(undo, f) }); err != nil {
		t.Fatal(err)
	}
	return func() {
		for _, f := range slices.Backward(undo) {
			f()
		}
	}
}

// collect は、止めてある App の、次の serve に渡す形。
func (s *serve) collect(t *testing.T) (h apps.Handover, fds []int) {
	t.Helper()
	var l unixsock.FDList
	h, err := s.Collect(&l, []string{apps.AcceptsApps, apps.AcceptsRuns})
	if err != nil {
		t.Fatal(err)
	}
	return h, l
}

// handOver は、次の serve に引き継ぐ。渡すものは change で変えられる（nil ならそのまま）。
func (s *serve) handOver(t *testing.T, change func(*apps.Handed)) *serve {
	t.Helper()
	s.pause(t)
	h, fds := s.collect(t)
	if change != nil {
		change(&h.Apps[0])
	}
	next := newServe(t)
	next.adopt(t, h, fds)
	s.give()
	next.Resume()
	return next
}

// give は、渡し終えた（か、動かさない）こちらの fd を閉じる。
func (s *serve) give() {
	s.given = true
	s.Release()
}

// adopt は、h と、fds の写しを受け取る。
func (s *serve) adopt(t *testing.T, h apps.Handover, fds []int) {
	t.Helper()
	b, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	var got apps.Handover
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	copies := make([]int, len(fds))
	for i, fd := range fds {
		if copies[i], err = syscall.Dup(fd); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Adopt(got, unixsock.NewFDTable(copies)); err != nil {
		t.Fatal(err)
	}
}

// 普通に終わった App のペインは閉じ、落ちた App のペインは残す。
func TestPaneOfAnEndedApp(t *testing.T) {
	for _, tc := range []struct {
		code  int
		close []string
	}{{0, []string{"x1"}}, {3, nil}} {
		s := startScript(t, fmt.Sprintf("exit %d\n", tc.code))
		if code, _ := s.win.waitExit(t); code != tc.code {
			t.Errorf("the exit code %d, want %d", code, tc.code)
		}
		s.pause(t)() // ペインの後片付けが済むまで待つ
		if got := s.panes.closedOnes(); !slices.Equal(got, tc.close) {
			t.Errorf("exit %d: closed %v, want %v", tc.code, got, tc.close)
		}
	}
}

// 引き継いだ状態に終了コードが無ければ（この項目を知らない serve から）、まだ分からないものとして扱う（0 と読まない）。
// プロセスがもう終わっていることも、次の serve に伝わる。
func TestAdoptedAppExitCode(t *testing.T) {
	for _, tc := range []struct {
		in   string
		code int
		gone bool
	}{
		{`{}`, -1, false},
		{`{"exitCode":-1}`, -1, false},
		{`{"exitCode":0}`, 0, false},
		{`{"exitCode":2,"gone":true}`, 2, true},
	} {
		mine, theirs, err := unixsock.Pair("app")
		if err != nil {
			t.Fatal(err)
		}
		mine.Close()
		var h apps.Handed
		if err := json.Unmarshal([]byte(tc.in), &h); err != nil {
			t.Fatal(err)
		}
		h.ID, h.PID, h.Stderr = "x9", os.Getpid(), -1
		s := newServe(t) // このプロセス自身を App として渡すので、動かし始めない
		s.adopt(t, apps.Handover{Apps: []apps.Handed{h}, Runs: nil}, []int{int(theirs.Fd())})
		theirs.Close()
		got, _ := s.collect(t)
		s.give()
		if len(got.Apps) != 1 || *got.Apps[0].ExitCode != tc.code || got.Apps[0].Gone != tc.gone {
			t.Errorf("%s: %+v", tc.in, got.Apps)
		}
	}
}

// 落ちた App の app.exit の理由は、標準エラー出力の終わりの行。Go のプログラムの panic なら、そこから。
func TestExitReason(t *testing.T) {
	long := strings.Repeat("a line\n", 2000)
	for _, tc := range []struct{ name, in, want string }{
		{"short", "one\ntwo\n", "one\ntwo"},
		{"long", long + "the end\n", strings.Repeat("a line\n", 583) + "the end"},
		{"panic", long + "panic: bad\n\n" + long, ("panic: bad\n\n" + long)[:appStderrTail]},
		{"empty", "", ""},
	} {
		file := filepath.Join(t.TempDir(), "stderr")
		if err := os.WriteFile(file, []byte(tc.in), 0o600); err != nil {
			t.Fatal(err)
		}
		s := startScript(t, "cat "+file+" >&2\nexit 3\n")
		if _, got := s.win.waitExit(t); got != strings.TrimSpace(tc.want) {
			t.Errorf("%s: %d bytes %.40q, want %d bytes", tc.name, len(got), got, len(tc.want))
		}
	}
}

// 標準エラー出力のファイルを受け取れなかった App が落ちたら、理由は空。
func TestExitReasonWithoutStderr(t *testing.T) {
	s := startScript(t, "read line\nexit 3\n")
	next := s.handOver(t, func(h *apps.Handed) { h.Stderr = -1 })
	if err := next.Get("x1").Send([]json.RawMessage{json.RawMessage(`{}`)}); err != nil {
		t.Fatal(err)
	}
	if code, reason := next.win.waitExit(t); code != -1 || reason != "" {
		t.Errorf("app.exit: %d %q", code, reason)
	}
}

// 欄の App は、次の serve に渡さない（Window が始め直す）。
func TestFieldIsNotHandedOver(t *testing.T) {
	s := startScript(t, "while read line; do :; done\n")
	if _, err := s.OpenField("field-1", apps.Field{App: "fake", Name: "query.sql"}); err != nil {
		t.Fatal(err)
	}
	resume := s.pause(t)
	defer resume()
	if h, _ := s.collect(t); len(h.Apps) != 1 || h.Apps[0].ID != "x1" {
		t.Errorf("handed over: %+v", h.Apps)
	}
}

// 終わりかけの App：終了コードの行は読んだが、標準出力の終わりはまだ読んでいない間に引き継ぐ。終了コードは次の serve にも伝わり、
// 普通に終わった App として扱う。
func TestHandoverOfAnEndingApp(t *testing.T) {
	last := filepath.Join(t.TempDir(), "go")
	s := startScript(t, "echo 'exit 0'\nwhile [ ! -e "+last+" ]; do sleep 0.01; done\n")
	waitFor(t, "the exit code", func() bool {
		defer s.pause(t)()
		h, _ := s.collect(t)
		return len(h.Apps) == 1 && *h.Apps[0].ExitCode == 0
	})
	next := s.handOver(t, nil)
	if err := os.WriteFile(last, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, reason := next.win.waitExit(t); code != 0 || reason != "" {
		t.Errorf("app.exit: %d %q", code, reason)
	}
	waitFor(t, "the pane of an ended app closes", func() bool { return slices.Equal(next.panes.closedOnes(), []string{"x1"}) })
}

// pausing は、引き継ぎのために止め始める。止まると、戻す関数が届く。
func (s *serve) pausing(t *testing.T) <-chan func() {
	t.Helper()
	paused := make(chan func(), 1)
	go func() {
		var undo []func()
		if err := s.Pause(func(f func()) { undo = append(undo, f) }); err != nil {
			t.Error(err)
		}
		paused <- func() {
			for _, f := range slices.Backward(undo) {
				f()
			}
		}
	}()
	select {
	case <-paused:
		t.Fatal("the handover did not wait for the pane")
	case <-time.After(100 * time.Millisecond):
	}
	return paused
}

// 終わった App のペインを閉じている途中なら、引き継ぎは、閉じ終えるまで待つ。
func TestPauseWaitsForThePaneOfAnEndedApp(t *testing.T) {
	s := startScript(t, "read line\nexit 0\n")
	a := s.Get("x1")
	s.panes.mu.Lock() // ペインを閉じる所（CloseExtra）で止める
	if err := a.Send([]json.RawMessage{json.RawMessage(`{}`)}); err != nil {
		t.Error(err)
	}
	waitFor(t, "the app ends", func() bool { return s.Get("x1") == nil })
	paused := s.pausing(t)
	s.panes.mu.Unlock()
	resume := <-paused
	if got := s.panes.closedOnes(); !slices.Equal(got, []string{"x1"}) {
		t.Errorf("closed %v after the pause", got)
	}
	resume()
}

// 始め直している途中の App は、引き継ぎが始め直し終えるまで待ち、新しい App も止めて渡す。
func TestPauseWaitsForAnAppStartingAgain(t *testing.T) {
	s := startScript(t, `if [ "$2" = --resume ]; then
	read left
	echo "{\"left\":$left}"
	while read line; do echo "$line"; done
	exit 0
fi
read line
echo 'again {"n":1}'
`)
	s.panes.mu.Lock() // 始め直す所（ExtraOf）で止める
	if err := s.Get("x1").Send([]json.RawMessage{json.RawMessage(`{}`)}); err != nil {
		t.Error(err)
	}
	waitFor(t, "the app ends", func() bool { return s.Get("x1") == nil })
	paused := s.pausing(t)
	s.panes.mu.Unlock()
	resume := <-paused
	a := s.Get("x1")
	if a == nil {
		t.Fatal("no app after the pause")
	}
	if err := a.Send([]json.RawMessage{json.RawMessage(`{"echo":7}`)}); err != nil {
		t.Error(err)
	}
	time.Sleep(50 * time.Millisecond)
	if h, _ := s.collect(t); len(h.Apps) != 1 || !strings.HasSuffix(string(h.Apps[0].Queue), "{\"echo\":7}\n") { // 止めている間は、App に書かない
		t.Errorf("the app that started again is not paused: %+v", h.Apps)
	}
	a.View(s.win)
	resume()
	replies := func() (out []string) {
		for _, m := range s.win.all("app.message") {
			for _, x := range m["messages"].([]json.RawMessage) {
				out = append(out, string(x))
			}
		}
		return out
	}
	waitFor(t, "the replies", func() bool { return len(replies()) >= 2 })
	if got := replies(); !slices.Equal(got, []string{`{"left":{"n":1}}`, `{"echo":7}`}) {
		t.Errorf("replies: %v", got)
	}
}
