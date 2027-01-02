package server_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/ctl"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/apps"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/commands"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// waiter は、ターミナルの場所に App を出すよう頼んで、終わるのを待つプログラム（shj）の代わり。
type waiter struct {
	t *testing.T
	c net.Conn
	r *bufio.Reader
}

func appRunRequest(term, file string) ctl.AppRequest {
	return ctl.AppRequest{
		Op: ctl.OpApp, TermID: term, App: fakeAppName, Args: []string{file}, Cwd: filepath.Dir(file),
		Env: []string{ctl.EnvGUIPrimary + "=" + term, panecmd.EnvPane + "=" + term, "FROM_SHELL=yes"},
	}
}

// askInTerm と askInNestedPTY は、テストの実行ファイル自身をターミナルの中で動かすときの、最初の引数（askFromTerm）。
const (
	askInTerm      = "ask-in-term"
	askInNestedPTY = "ask-in-nested-pty"
)

// askFromTerm は、ターミナルの中で動いて、listen につないできたテストを、そのつど serve の primary につなぐ（serve から見ると、
// ターミナルの中のこのプロセスが頼む）。askInNestedPTY なら、同じことを、ここで開いた別の PTY の中でする。
func askFromTerm(mode, listen, primary string) int {
	if mode == askInNestedPTY {
		tty, err := pty.Start(exec.Command(os.Args[0], askInTerm, listen, primary))
		if err != nil {
			return 1
		}
		_, _ = io.Copy(io.Discard, tty)
		return 0
	}
	ln, err := net.Listen("unix", listen+"~")
	if err != nil || os.Rename(listen+"~", listen) != nil { // つなげるようになってから見せる
		return 1
	}
	for {
		from, err := ln.Accept()
		if err != nil {
			return 1
		}
		to, err := net.Dial("unix", primary)
		if err != nil {
			return 1
		}
		pass := func(dst, src net.Conn) {
			_, _ = io.Copy(dst, src)
			dst.Close()
			src.Close()
		}
		go pass(to, from)
		go pass(from, to)
	}
}

func primaryOf(sock string) string { return filepath.Join(filepath.Dir(sock), ctl.ServePrimaryName) }

// inTerm は、ターミナル term の中に頼むプログラムを始め、askApp の from に渡すソケットを返す。シェルが始めた、別のシェルの中で動かす。
func inTerm(t *testing.T, c *rpc.Conn, sock, term, mode string) (from string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	from = filepath.Join(filepath.Dir(sock), mode[len("ask-in-"):][:1]+term)
	line := fmt.Sprintf("/bin/sh -c '\"%s\" %s \"%s\" \"%s\"; exit $?'\n", exe, mode, from, primaryOf(sock))
	if err := c.Call(context.Background(), "term.input", map[string]any{"termId": term, "data": b64(line)}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the program in the terminal", func() bool { _, err := os.Stat(from); return err == nil })
	return from
}

// otherSession は、覆うターミナルの外から頼んだプログラムを断る文。
const otherSession = "the program runs in another terminal than the one of the pane"

// askApp は、from（inTerm。テストのプロセスから直に頼むなら primaryOf）を通して rq を頼む。
func askApp(t *testing.T, from string, rq ctl.AppRequest) (*waiter, ctl.AppReply) {
	t.Helper()
	c, err := net.Dial("unix", from)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	if err := json.NewEncoder(c).Encode(rq); err != nil {
		t.Fatal(err)
	}
	w := &waiter{t: t, c: c, r: bufio.NewReader(c)}
	var r ctl.AppReply
	w.read(&r)
	return w, r
}

func (w *waiter) read(v any) {
	w.t.Helper()
	_ = w.c.SetReadDeadline(time.Now().Add(10 * time.Second))
	b, err := w.r.ReadBytes('\n')
	if err != nil {
		w.t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		w.t.Fatalf("%s: %v", b, err)
	}
}

// waits は、まだ終わりが届いていないことを確かめる。
func (w *waiter) waits() {
	w.t.Helper()
	_ = w.c.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	if b, err := w.r.ReadBytes('\n'); !errors.Is(err, os.ErrDeadlineExceeded) {
		w.t.Fatalf("the waiting program got %q, %v", b, err)
	}
}

func (w *waiter) result(code int, reason string) {
	w.t.Helper()
	var r ctl.AppResult
	w.read(&r)
	if r.Exit != code || !strings.HasPrefix(r.Error, reason) || (reason == "") != (r.Error == "") {
		w.t.Errorf("the result is %+v, want %d %q", r, code, reason)
	}
}

// overServer は、fakeApp を動かせる serve と、ターミナルの場所に App を出せる Window と、そのターミナル term と、その中のプログラム from。
func overServer(t *testing.T) (srv *testServer, sock string, w *appWindow, term, from string) {
	t.Helper()
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock = startFastWith(t, func(o *server.Options) { o.Apps = []string{fakeAppName} })
	w = newAppWindow(t, sock, "", "")
	w.ws, term = createWS(t, w.c)
	w.canCover()
	return srv, sock, w, term, inTerm(t, w.c, sock, term, askInTerm)
}

// canCover は、ターミナルの場所に App を出せることを知らせる。
func (w *appWindow) canCover() {
	w.t.Helper()
	h := hello(server.Protocol.Major)
	h["capabilities"] = []string{commands.CapAppOver}
	if err := w.c.Call(context.Background(), "session.hello", h, nil); err != nil {
		w.t.Fatal(err)
	}
}

// cover は、ターミナル term の場所に App を出させて、見る。
func cover(t *testing.T, from string, w *appWindow, term string) (p *waiter, file string) {
	t.Helper()
	file = filepath.Join(workspace.NormalizePath(t.TempDir()), "a.txt")
	p, r := askApp(t, from, appRunRequest(term, file))
	if !r.OK {
		t.Fatalf("the app was refused: %s", r.Error)
	}
	waitFor(t, "the pane of the app", func() bool { return len(w.panes()) == 1 })
	w.id = w.panes()[0]
	w.open()
	return p, file
}

func envAsk(name string) fakeAsk {
	return fakeAsk{Echo: nil, Env: name, Lines: 0, Half: false, Stall: "", Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""}
}

// ターミナルの場所に出した App：頼んだプログラムの引数・フォルダ・環境変数で始まり（名乗るための変数は抜ける）、どのターミナルを
// 覆うかが Window に届く。App が終わるまでプログラムを待たせ、終わったら終了コードを伝える。
func TestAppOverTerminal(t *testing.T) {
	_, _, w, term, from := overServer(t)
	p, file := cover(t, from, w, term)
	info := listWS(t, w.c).Workspaces[0]
	if e := info.Extras[0]; e.Over != term || e.App != fakeAppName || e.Path != filepath.Dir(file) {
		t.Errorf("the pane of the app: %+v", e)
	}
	w.send(echo(1), envAsk("FROM_SHELL"), envAsk(panecmd.EnvPane), envAsk(ctl.EnvGUIPrimary), envAsk("PWD"), envAsk(apphost.EnvAppWorkspace))
	got := w.waitReplies(6)
	if got[0].Cwd != filepath.Dir(file) {
		t.Errorf("the folder of the app: %q", got[0].Cwd)
	}
	for i, want := range []string{"FROM_SHELL=yes", panecmd.EnvPane + "=" + term, ctl.EnvGUIPrimary + "=", "PWD=" + filepath.Dir(file), apphost.EnvAppWorkspace + "=" + w.ws} {
		if got[i+1].Env != want {
			t.Errorf("the environment of the app: %q, want %q", got[i+1].Env, want)
		}
	}
	if _, r := askApp(t, from, appRunRequest(term, file)); r.OK {
		t.Error("a second app over the same terminal")
	}
	p.waits()
	w.send(exitWith(0))
	p.result(0, "")
	if got := w.panes(); len(got) != 0 {
		t.Errorf("the panes after the end: %v", got)
	}

	// 自分から 0 でない終了コードで終わった App は、理由をプログラムに伝えて、ペインを残さない
	p, _ = cover(t, from, w, term)
	w.send(exitWith(3))
	p.result(3, "first line\nleaving")
	waitFor(t, "the pane closes", func() bool { return len(w.panes()) == 0 })
}

// ペインを閉じると App が終わり、待っているプログラムに伝わる。落ちた App のペインは残り（始め直せる）、閉じたときに伝わる。
func TestAppOverTerminalClosed(t *testing.T) {
	_, _, w, term, from := overServer(t)
	closePane := func() {
		t.Helper()
		if err := w.c.Call(context.Background(), "extra.close", map[string]any{"workspaceId": w.ws, "id": w.id}, nil); err != nil {
			t.Fatal(err)
		}
	}
	p, file := cover(t, from, w, term)
	closePane()
	p.result(0, "")
	endedWith(t, file, "0")

	p, _ = cover(t, from, w, term)
	crash := fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: true, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""}
	w.send(crash)
	w.waitExit()
	p.waits()
	if r := w.open(); r.Received != 0 {
		t.Errorf("the app that starts again: %+v", r)
	}
	w.send(envAsk("FROM_SHELL"))
	if got := w.waitReplies(1); got[0].Env != "FROM_SHELL=yes" {
		t.Errorf("the environment of the app that started again: %q", got[0].Env)
	}
	w.send(crash)
	w.waitExit()
	closePane()
	p.result(2, "panic: boom")
}

// 保存していないものがあれば、確かめずには閉じない（ターミナルを名前で閉じるときも）。
func TestAppOverTerminalUnsaved(t *testing.T) {
	srv, _, w, term, from := overServer(t)
	p, file := cover(t, from, w, term)
	closePane := func(force bool) error {
		return w.c.Call(context.Background(), "extra.close", map[string]any{"workspaceId": w.ws, "id": w.id, "force": force}, nil)
	}
	w.send(unsavedNow(true))
	w.waitReplies(1)
	if e, ok := errors.AsType[*rpc.Error](closePane(false)); !ok || string(e.Data) != `{"reason":"unsaved"}` {
		t.Errorf("closing the pane: %v", e)
	}
	var closed panecmd.Reply
	if err := w.c.Call(context.Background(), "pane.run", map[string]any{"cmd": "close", "to": term, "from": map[string]any{"server": srv.ServerID(), "pane": term}}, &closed); err != nil {
		t.Fatal(err)
	}
	if closed.OK || !strings.Contains(closed.Error, workspace.ErrPaneUnsaved.Error()) || len(w.panes()) != 1 {
		t.Errorf("closing the terminal: %+v, panes %v", closed, w.panes())
	}
	p.waits()
	if err := closePane(true); err != nil {
		t.Fatal(err)
	}
	p.result(0, "")
	endedWith(t, file, "1")
}

// 待っているプログラムが終わる・ターミナルを閉じると、App も終わる。
func TestAppOverTerminalWaiterGone(t *testing.T) {
	_, sock, w, term, from := overServer(t)
	p, file := cover(t, from, w, term)
	p.c.Close()
	endedWith(t, file, "0")
	waitFor(t, "the pane closes", func() bool { return len(w.panes()) == 0 })

	var other struct {
		TermID string `json:"termId"`
	}
	if err := w.c.Call(context.Background(), "term.create", map[string]any{"workspaceId": w.ws, "cols": 80, "rows": 24}, &other); err != nil {
		t.Fatal(err)
	}
	_, file = cover(t, inTerm(t, w.c, sock, other.TermID, askInTerm), w, other.TermID)
	if err := w.c.Call(context.Background(), "term.close", map[string]any{"termId": other.TermID}, nil); err != nil {
		t.Fatal(err)
	}
	if got := w.panes(); len(got) != 0 {
		t.Errorf("the panes after the terminal closed: %v", got)
	}
	endedWith(t, file, "0")
}

// ターミナルの場所に App を出せないときは、断る（頼んだプログラムは、ターミナルの中で動く）。
func TestAppOverTerminalRefused(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	_, sock := startFastWith(t, func(o *server.Options) { o.Apps = []string{fakeAppName} })
	w := newAppWindow(t, sock, "", "")
	_, term := createWS(t, w.c)
	from := inTerm(t, w.c, sock, term, askInTerm)
	file := filepath.Join(t.TempDir(), "a.txt")
	refused := func(what, want string, change func(*ctl.AppRequest)) {
		t.Helper()
		rq := appRunRequest(term, file)
		change(&rq)
		if _, r := askApp(t, from, rq); r.OK || !strings.Contains(r.Error, want) {
			t.Errorf("%s: %+v", what, r)
		}
	}
	same := func(*ctl.AppRequest) {}
	refused("a window that cannot do it", "older", same)
	w.canCover()
	refused("an unknown app", "no such app", func(rq *ctl.AppRequest) { rq.App = "other" })
	refused("an unknown terminal", "", func(rq *ctl.AppRequest) { rq.TermID = "t99" })
	refused("a relative folder", "folder", func(rq *ctl.AppRequest) { rq.Cwd = "." })
	refused("a missing folder", "folder", func(rq *ctl.AppRequest) { rq.Cwd = file })
	w.c.Close()
	waitFor(t, "no window", func() bool {
		_, r := askApp(t, from, appRunRequest(term, file))
		return !r.OK && r.Error == apphost.ErrNoWindow.Error()
	})
}

// 頼めるのは、そのターミナルのシェルのセッションにいるプログラムだけ。ターミナルの中で開いた別の端末・ほかのペイン・ターミナルの
// 外のプログラムは、断る（ペイン全体を覆わずに、自分の端末の中で動く）。
func TestAppOverTerminalOtherSession(t *testing.T) {
	_, sock, w, term, from := overServer(t)
	_, other := createWSIn(t, w.c, t.TempDir())
	file := filepath.Join(workspace.NormalizePath(t.TempDir()), "a.txt")
	for what, from := range map[string]string{
		"another terminal inside of it":      inTerm(t, w.c, sock, other, askInNestedPTY),
		"a program outside of the terminals": primaryOf(sock),
	} {
		if _, r := askApp(t, from, appRunRequest(other, file)); r.OK || r.Error != otherSession {
			t.Errorf("%s: %+v", what, r)
		}
	}
	if _, r := askApp(t, from, appRunRequest(other, file)); r.OK || r.Error != otherSession {
		t.Errorf("another pane: %+v", r)
	}
	if got := w.panes(); len(got) != 0 {
		t.Errorf("the panes: %v", got)
	}
	p, _ := cover(t, from, w, term)
	w.send(exitWith(0))
	p.result(0, "")
}

// 引き継ぎ：App も、待っているプログラムとの接続も続く。落ちた App は、同じ引数と環境変数で始め直せる。待っているプログラムを
// 受け取れない serve には、引き継がない。
func TestHandoverKeepsAppRuns(t *testing.T) {
	_, sock, w, term, from := overServer(t)
	p, _ := cover(t, from, w, term)
	pid := w.open().PID
	noRuns := frame{Type: "hello", Versions: []int{2}, Error: "", State: nil, Accepts: []string{apps.AcceptsApps}}
	if got, err := askSuccessor(t, w.c, sock, noRuns); got.State != nil || !strings.Contains(err.Error(), apps.ErrSuccessorNoApps.Error()) {
		t.Errorf("a successor that does not know waiting programs: %+v %v", got, err)
	}
	handOver(t, w.c, sock)
	p.waits()
	w2 := newAppWindow(t, sock, w.ws, w.id)
	if r := w2.open(); r.PID != pid {
		t.Fatalf("pid after the handover: %+v, want %d", r, pid)
	}
	info := listWS(t, w2.c).Workspaces[0]
	if !slices.ContainsFunc(info.Extras, func(e workspace.Extra) bool { return e.ID == w.id && e.Over == term }) {
		t.Errorf("the panes after the handover: %+v", info.Extras)
	}
	w2.send(fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: true, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""})
	w2.waitExit()

	handOver(t, w2.c, sock)
	w3 := newAppWindow(t, sock, w.ws, w.id)
	w3.open()
	w3.send(envAsk("FROM_SHELL"))
	if got := w3.waitReplies(1); got[0].Env != "FROM_SHELL=yes" {
		t.Errorf("the environment of the app that started again: %q", got[0].Env)
	}
	p.waits()
	w3.send(exitWith(0))
	p.result(0, "")

	// 待っているプログラムが、引き継いだあとに終わる
	w3.canCover()
	p, file := cover(t, from, w3, term)
	handOver(t, w3.c, sock)
	p.c.Close()
	endedWith(t, file, "0")
}

// ターミナルの場所に出した App が始め直しても、頼んだプログラムは待ち続け、新しい App が終わったら終了コードを受け取る。
func TestAppOverTerminalAgain(t *testing.T) {
	_, _, w, term, from := overServer(t)
	p, _ := cover(t, from, w, term)
	w.send(again(`{"n":1}`))
	w.waitAgain(1)
	p.waits()
	w.open()
	w.send(envAsk("FROM_SHELL"))
	if got := w.waitReplies(1); got[0].Env != "FROM_SHELL=yes" {
		t.Errorf("the environment of the app that started again: %q", got[0].Env)
	}
	if got := w.left(); got != `{"n":1}` {
		t.Errorf("the new app got %q", got)
	}
	w.send(exitWith(0))
	p.result(0, "")
}
