package apps

// kisui serve なしで確かめられること。本物の serve とつないだ動きは core/server のテストが確かめる。

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/install"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// fakePanes は、App のペインの表の代わり。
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

func testDeps(t *testing.T, p Panes) Deps {
	t.Helper()
	return Deps{
		Log: slog.New(slog.DiscardHandler), Names: []string{"fake"}, Panes: p,
		Notify:       func(string, any) bool { return true },
		WhileServing: func(f func()) { f() },
	}
}

// 普通に終わった App のペインは閉じ、落ちた App のペインは残す。
func TestPaneOfAnEndedApp(t *testing.T) {
	for _, tc := range []struct {
		code  int
		close []string
	}{{0, []string{"x1"}}, {3, nil}} {
		exe := filepath.Join(t.TempDir(), "kisui")
		if err := os.WriteFile(exe, fmt.Appendf(nil, "#!/bin/sh\nexit %d\n", tc.code), 0o755); err != nil {
			t.Fatal(err)
		}
		install.SetExecutableForTest(t, func() (string, error) { return exe, nil })
		e := workspace.Extra{ID: "x1", Kind: workspace.KindApp, App: "fake", Path: t.TempDir(), Over: "", MIME: "", Size: 0, EnvPath: "", Ancestors: nil, Launch: nil}
		p := &fakePanes{mu: sync.Mutex{}, extras: map[string]workspace.Extra{"x1": e}, closed: nil}
		a, err := New(testDeps(t, p)).Open("w1", e)
		if err != nil {
			t.Fatal(err)
		}
		select {
		case <-a.done:
		case <-time.After(10 * time.Second):
			t.Fatal("the app did not end")
		}
		if !slices.Equal(p.closed, tc.close) {
			t.Errorf("exit %d: closed %v, want %v", tc.code, p.closed, tc.close)
		}
	}
}

// 引き継いだ状態に終了コードが無ければ（この項目を知らない serve から）、まだ分からないものとして扱う（0 と読まない）。
// プロセスがもう終わっていれば、その pid のプロセスには触らない。
func TestAdoptedAppExitCode(t *testing.T) {
	m := New(testDeps(t, &fakePanes{mu: sync.Mutex{}, extras: nil, closed: nil}))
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
		var st struct {
			Apps []Handed `json:"apps"`
		}
		if err := json.Unmarshal(fmt.Appendf(nil, `{"apps":[%s]}`, tc.in), &st); err != nil {
			t.Fatal(err)
		}
		st.Apps[0].ID, st.Apps[0].PID, st.Apps[0].Stderr = "x9", os.Getpid(), -1
		fd, err := syscall.Dup(int(theirs.Fd()))
		theirs.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Adopt(Handover{Apps: st.Apps, Runs: nil}, unixsock.NewFDTable([]int{fd})); err != nil {
			t.Fatal(err)
		}
		a := m.m["x9"]
		delete(m.m, "x9") // このプロセス自身なので、終わらせない
		a.conn.Close()
		if a.exitCode != tc.code || isClosed(a.gone) != tc.gone {
			t.Errorf("%s: exit code %d, gone %v", tc.in, a.exitCode, isClosed(a.gone))
		}
	}
}

func TestStderrTail(t *testing.T) {
	long := strings.Repeat("a line\n", 2000)
	for _, tc := range []struct{ name, in, want string }{
		{"short", "one\ntwo\n", "one\ntwo"},
		{"long", long + "the end\n", strings.Repeat("a line\n", 583) + "the end"},
		{"panic", long + "panic: bad\n\n" + long, ("panic: bad\n\n" + long)[:appStderrTail]},
		{"empty", "", ""},
	} {
		f, err := unlinkedTemp()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(f, tc.in); err != nil {
			t.Fatal(err)
		}
		if got := stderrTail(f); got != strings.TrimSpace(tc.want) {
			t.Errorf("%s: %d bytes %.40q, want %d bytes", tc.name, len(got), got, len(tc.want))
		}
		f.Close()
	}
	if got := stderrTail(nil); got != "" {
		t.Errorf("no file: %q", got)
	}
}
