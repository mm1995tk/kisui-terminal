package server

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
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/install"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// fakeAppName は、テストの実行ファイル自身が動かす App（TestMain が fakeApp を呼ぶ）。
const fakeAppName = "fake"

// fakeAsk は fakeApp への頼み。1 つだけ付ける。
type fakeAsk struct {
	Echo  *int   `json:"echo,omitempty"`  // 同じ番号を返す
	Env   string `json:"env,omitempty"`   // その環境変数を返す
	Lines int    `json:"lines,omitempty"` // 1 KiB の行を、その数だけ返す
	Half  bool   `json:"half,omitempty"`  // 行の前の半分だけを書く。次の頼みで残りを書く
	Stall string `json:"stall,omitempty"` // そのファイルができるまで、次の頼みを読まない
	Exit  *int   `json:"exit,omitempty"`  // その終了コードで終わる
	Panic bool   `json:"panic,omitempty"`
	Hang  bool   `json:"hang,omitempty"`  // 標準入力が閉じても終わらない
	Last  string `json:"last,omitempty"`  // 終了コード 0 の行を書き、そのファイルができたら終わる
	Child bool   `json:"child,omitempty"` // 標準入力と標準出力を持ったまま残る子のプロセスを始め、その pid を返す
	// Unsaved は、保存していないものがある（ない）と知らせる
	Unsaved *bool `json:"unsaved,omitempty"`
	// Again は、これ（JSON）を残して終わり、始め直すことを頼む
	Again string `json:"again,omitempty"`
}

// fakeReply は fakeApp が書く 1 件。
type fakeReply struct {
	Echo int    `json:"echo"`
	Env  string `json:"env"`
	Cwd  string `json:"cwd"`
	Half string `json:"half"`
	Line string `json:"line"`
}

// fakeLeft は、前の App が残したものを入れておく、fakeApp の環境変数。
const fakeLeft = "FAKE_LEFT"

// fakeApp は `kisui app [--resume] fake <path>`（args はその app の後ろ）の代わり。標準入力が閉じたら、受けた頼みの数を
// <path>.ended に書いて終わる。
func fakeApp(args []string) int {
	in := bufio.NewReader(os.Stdin)
	if args[0] == AppResumeFlag {
		args = args[1:]
		left, _ := in.ReadString('\n')
		os.Setenv(fakeLeft, strings.TrimSpace(left))
	}
	code := runFakeApp(args[1], in)
	fmt.Print(AppExitLine(code))
	return code
}

func runFakeApp(path string, in *bufio.Reader) int {
	enc := json.NewEncoder(os.Stdout)
	half, hang := false, false
	for n := 0; ; n++ {
		line, err := in.ReadBytes('\n')
		if err != nil {
			if hang {
				select {}
			}
			if path == AppFieldFlag { // 欄。開いたファイルは無い
				return 0
			}
			_ = os.WriteFile(path+".tmp", fmt.Append(nil, n), 0o644)
			_ = os.Rename(path+".tmp", path+".ended") // 書きかけを読ませない
			return 0
		}
		var ask fakeAsk
		if err := json.Unmarshal(line, &ask); err != nil {
			fmt.Fprintf(os.Stderr, "bad line: %q\n", line)
			return 9
		}
		if ask.Stall != "" {
			waitForFile(ask.Stall)
			continue
		}
		if half {
			fmt.Print("-half\"}\n")
			half = false
		}
		r := fakeReply{Echo: 0, Env: "", Cwd: "", Half: "", Line: ""}
		switch {
		case ask.Echo != nil:
			r.Echo = *ask.Echo
			r.Cwd, _ = os.Getwd()
		case ask.Env != "":
			r.Env = ask.Env + "=" + os.Getenv(ask.Env)
		case ask.Lines > 0:
			r.Line = strings.Repeat("x", 1000)
			for range ask.Lines {
				_ = enc.Encode(r)
			}
			continue
		case ask.Half:
			fmt.Print(`{"half":"first`)
			half = true
			continue
		case ask.Exit != nil:
			fmt.Fprintln(os.Stderr, "first line\nleaving")
			return *ask.Exit
		case ask.Panic:
			panic("boom")
		case ask.Hang:
			hang = true
		case ask.Child:
			cmd := exec.Command("sleep", "60")
			cmd.Stdin, cmd.Stdout = os.Stdin, os.Stdout
			if err := cmd.Start(); err != nil {
				panic(err)
			}
			r.Echo = cmd.Process.Pid
		case ask.Last != "":
			fmt.Print(AppExitLine(0))
			waitForFile(ask.Last)
			os.Exit(0)
		case ask.Again != "":
			fmt.Print(string(AppAgainLine([]byte(ask.Again))))
			return 0
		case ask.Unsaved != nil:
			fmt.Print(string(AppUnsavedLine(*ask.Unsaved)))
		}
		_ = enc.Encode(r)
	}
}

func waitForFile(path string) {
	for _, err := os.Stat(path); err != nil; _, err = os.Stat(path) {
		time.Sleep(5 * time.Millisecond)
	}
}

func echo(n int) fakeAsk {
	return fakeAsk{Echo: &n, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""}
}

func exitWith(code int) fakeAsk {
	return fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: &code, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""}
}

func unsavedNow(on bool) fakeAsk {
	return fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: &on, Again: ""}
}

// appWindow は、App のペインを 1 つ見ている Window。届いた分を app.ack で返す（noAck なら返さない）。
type appWindow struct {
	t      *testing.T
	c      *rpc.Conn
	ws, id string

	mu      sync.Mutex
	noAck   bool
	seq     int64
	replies []fakeReply
	exits   []appExit
	notes   notes
}

type appExit struct {
	Code  int    `json:"code"`
	Error string `json:"error"`
}

// newAppWindow は、sock の serve につないだ Window。ws と id は、あとで入れてもよい。
func newAppWindow(t *testing.T, sock, ws, id string) *appWindow {
	t.Helper()
	conn, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	w := &appWindow{
		t: t, c: nil, ws: ws, id: id, mu: sync.Mutex{}, noAck: false, seq: 0, replies: nil, exits: nil,
		notes: notes{mu: sync.Mutex{}, got: nil},
	}
	w.mu.Lock()
	w.c = rpc.NewConn(conn, rpc.JSON{MaxLine: 0}, w.handle)
	w.mu.Unlock()
	t.Cleanup(func() { w.c.Close() })
	if err := w.c.Call(context.Background(), "session.hello", hello(Protocol.Major), nil); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w *appWindow) handle(ctx context.Context, m *rpc.Message) (any, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	switch m.Method {
	case "app.message":
		var p struct {
			ID       string      `json:"id"`
			Seq      int64       `json:"seq"`
			Messages []fakeReply `json:"messages"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil || p.Seq <= w.seq || p.ID != w.id {
			w.t.Errorf("app.message (after seq %d): %v %s", w.seq, err, m.Params)
		}
		w.seq = p.Seq
		w.replies = append(w.replies, p.Messages...)
		if !w.noAck {
			go w.ack()
		}
	case "app.exit":
		var e appExit
		if err := json.Unmarshal(m.Params, &e); err != nil {
			w.t.Error(err)
		}
		w.exits = append(w.exits, e)
		w.seq = 0 // 次の App は、また初めから数える
	case "app.again":
		w.seq = 0
	}
	return w.notes.handle(ctx, m)
}

func (w *appWindow) ack() {
	w.mu.Lock()
	seq := w.seq
	w.mu.Unlock()
	_ = w.c.Notify("app.ack", map[string]any{"workspaceId": w.ws, "id": w.id, "seq": seq})
}

func (w *appWindow) open() appOpenResult {
	w.t.Helper()
	var r appOpenResult
	if err := w.c.Call(context.Background(), "app.open", map[string]any{"workspaceId": w.ws, "id": w.id}, &r); err != nil {
		w.t.Fatal(err)
	}
	return r
}

func (w *appWindow) trySend(asks ...fakeAsk) error {
	return w.c.Call(context.Background(), "app.send", map[string]any{"workspaceId": w.ws, "id": w.id, "messages": asks}, nil)
}

func (w *appWindow) send(asks ...fakeAsk) {
	w.t.Helper()
	if err := w.trySend(asks...); err != nil {
		w.t.Fatal(err)
	}
}

// got は届いた返事。
func (w *appWindow) got() []fakeReply {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]fakeReply{}, w.replies...)
}

// waitReplies は、返事が全部で n 件届くのを待つ。
func (w *appWindow) waitReplies(n int) []fakeReply {
	w.t.Helper()
	waitFor(w.t, fmt.Sprintf("%d replies", n), func() bool { return len(w.got()) >= n })
	r := w.got()
	if len(r) != n {
		w.t.Fatalf("%d replies, want %d", len(r), n)
	}
	return r
}

func (w *appWindow) waitExit() appExit {
	w.t.Helper()
	var e appExit
	waitFor(w.t, "app.exit", func() bool {
		w.mu.Lock()
		defer w.mu.Unlock()
		if len(w.exits) > 0 {
			e = w.exits[0]
			w.exits = w.exits[1:]
			return true
		}
		return false
	})
	return e
}

// panes は、ワークスペースの App のペインの id。
func (w *appWindow) panes() []string {
	w.t.Helper()
	var out []string
	for _, x := range listWS(w.t, w.c).Workspaces {
		for _, e := range x.Extras {
			if e.Kind == workspace.KindApp {
				out = append(out, e.ID)
			}
		}
	}
	return out
}

func appRequestOf(pane, token, name, target string) panecmd.Request {
	return panecmd.Request{
		Cmd: "open-app", Pane: pane, Token: token, Target: target, Name: name, Env: []string{"PATH=/from/the/pane:" + os.Getenv("PATH")},
		Dir: "", Argv: nil, Cwd: "", Title: "", To: "", Text: "", Keys: nil, Lines: 0, Workspace: "", New: false,
		Connection: "", Variant: "", SQL: "", MaxRows: 0, Machine: "", Command: "", Args: nil, Long: false, Probe: false, Program: "",
	}
}

// appServer は、fakeApp を動かせる serve と、ワークスペース 1 つを見ている Window。openPane は `kisui open --app fake <file>`。
func appServer(t *testing.T) (srv *Server, sock string, w *appWindow, openPane func(file string) panecmd.Reply) {
	t.Helper()
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock = startFastWith(t, func(o *Options) { o.Apps = []string{fakeAppName} })
	w = newAppWindow(t, sock, "", "")
	var first string
	w.ws, first = createWS(t, w.c)
	token := termToken(t, srv, first)
	return srv, sock, w, func(file string) panecmd.Reply {
		return paneCmdDo(t, sock, appRequestOf(first, token, fakeAppName, file))
	}
}

// startApp は、App のペインを開いて App を始め、開いたファイルを返す。
func startApp(t *testing.T, w *appWindow, openPane func(string) panecmd.Reply) string {
	t.Helper()
	file := filepath.Join(workspace.NormalizePath(t.TempDir()), "a.txt")
	r := openPane(file)
	if !r.OK {
		t.Fatalf("open: %+v", r)
	}
	w.id = r.ID
	w.open()
	return file
}

func endedWith(t *testing.T, file, want string) {
	t.Helper()
	waitFor(t, "the end of the app", func() bool { _, err := os.Stat(file + ".ended"); return err == nil })
	if b, err := os.ReadFile(file + ".ended"); err != nil || string(b) != want {
		t.Errorf("the app got %q messages, want %s (%v)", b, want, err)
	}
}

// App のペイン：app.open で始まり、メッセージが両方の向きに届く。環境変数は、ペインを名乗るものが抜け、開いたペインの PATH が入る。
// ペインを閉じると、標準入力が閉じて終わる。App のペインは、いくつでも開ける。
func TestAppPane(t *testing.T) {
	t.Setenv(panecmd.EnvPane, "t99")
	_, _, w, openPane := appServer(t)
	if r := openPane("relative.txt"); r.OK {
		t.Error("a relative path opened")
	}
	if r := openPane("/no/such/folder/a.txt"); r.OK {
		t.Error("a path in a folder that does not exist opened")
	}
	file := startApp(t, w, openPane)
	pid := w.open().PID
	if r := w.open(); r.PID != pid || r.Received != 0 {
		t.Errorf("app.open again: %+v, want pid %d", r, pid)
	}
	env := func(name string) fakeAsk {
		return fakeAsk{Echo: nil, Env: name, Lines: 0, Half: false, Stall: "", Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""}
	}
	w.send(echo(1), env(panecmd.EnvPane), env("PATH"), env(EnvAppWorkspace))
	got := w.waitReplies(4)
	if got[0].Echo != 1 || got[0].Cwd != filepath.Dir(file) {
		t.Errorf("echo: %+v", got[0])
	}
	if got[1].Env != panecmd.EnvPane+"=" {
		t.Errorf("the app thinks it is in a pane: %q", got[1].Env)
	}
	if !strings.HasPrefix(got[2].Env, "PATH=/from/the/pane:") {
		t.Errorf("PATH of the app: %q", got[2].Env)
	}
	if got[3].Env != EnvAppWorkspace+"="+w.ws {
		t.Errorf("the workspace of the app: %q, want %s", got[3].Env, w.ws)
	}
	view := w.open()
	if view.PID != pid || view.Received != 4 {
		t.Errorf("app.open after 4 messages: %+v", view)
	}

	// 見るのをやめたら届かない。前の app.open をやめても、今見ているものは変わらない
	leave := func(view int64) {
		if err := w.c.Notify("app.leave", map[string]any{"workspaceId": w.ws, "id": w.id, "view": view}); err != nil {
			t.Fatal(err)
		}
	}
	leave(view.View - 1)
	w.send(echo(4))
	w.waitReplies(5)
	leave(view.View)
	w.send(lines(1000))
	if r := w.open(); r.Received != 6 {
		t.Fatalf("app.open after app.leave: %+v", r)
	}
	w.send(echo(6))
	waitFor(t, "the reply after app.open", func() bool { got := w.got(); return got[len(got)-1].Echo == 6 })

	if r := openPane(file); !r.OK || len(w.panes()) != 2 {
		t.Errorf("a second app pane: %+v, panes %v", r, w.panes())
	}
	if err := w.c.Call(context.Background(), "extra.close", map[string]any{"workspaceId": w.ws, "id": w.id}, nil); err != nil {
		t.Fatal(err)
	}
	endedWith(t, file, "7")
	if err := w.trySend(echo(1)); !isCode(err, rpc.CodeNotFound) {
		t.Errorf("app.send to a closed pane: %v", err)
	}
}

// 知らない App と、App の無い serve（配っている版）では、ペインを開かない。
func TestAppPaneUnknown(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	_, first := createWS(t, c)
	r := paneCmdDo(t, sock, appRequestOf(first, termToken(t, srv, first), fakeAppName, t.TempDir()))
	if r.OK || !strings.Contains(r.Error, "no such app") {
		t.Errorf("open: %+v", r)
	}
}

// 自分で終わった App のペインは閉じる。落ちた App のペインは残り、理由が届き、app.open で始め直せる。
func TestAppExit(t *testing.T) {
	_, _, w, openPane := appServer(t)
	startApp(t, w, openPane)
	pid := w.open().PID
	w.send(fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: true, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""})
	if e := w.waitExit(); e.Code != 2 || !strings.HasPrefix(e.Error, "panic: boom") || len(e.Error) > appStderrTail {
		t.Errorf("app.exit of a panic: %+v", e)
	}
	if got := w.panes(); len(got) != 1 {
		t.Errorf("the pane of a failed app: %v", got)
	}
	if err := w.trySend(echo(1)); !isCode(err, rpc.CodeNotFound) {
		t.Errorf("app.send to an app that failed: %v", err)
	}
	if r := w.open(); r.PID == pid || r.Received != 0 {
		t.Errorf("app.open after a failure: %+v", r)
	}
	w.send(echo(5), exitWith(3))
	if e := w.waitExit(); e.Code != 3 || e.Error != "first line\nleaving" {
		t.Errorf("app.exit: %+v", e)
	}
	if got := w.waitReplies(1); got[0].Echo != 5 {
		t.Errorf("the message before the end: %+v", got)
	}
	w.open()
	w.send(exitWith(0))
	if e := w.waitExit(); e.Code != 0 || e.Error != "" {
		t.Errorf("app.exit of a clean end: %+v", e)
	}
	waitFor(t, "the pane of an ended app closes", func() bool { return len(w.panes()) == 0 })
}

// startChild は、App に、App の標準入力と標準出力を持ったまま残る子を始めさせる。
func startChild(t *testing.T, w *appWindow) {
	t.Helper()
	before := len(w.got())
	w.send(fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: false, Hang: false, Last: "", Child: true, Unsaved: nil, Again: ""})
	pid := w.waitReplies(before + 1)[before].Echo
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
}

// App の子が、App の標準入力か標準出力を持ったまま残っていても、App が終わったことが分かる。終わる前に書いたものは全部届く。
// 引き継いだ App でも同じ。
func TestAppExitWithAChildLeft(t *testing.T) {
	_, sock, w, openPane := appServer(t)
	startApp(t, w, openPane)
	startChild(t, w)
	const n = 2000 // ackWindow より多い
	w.send(lines(n), exitWith(3))
	if e := w.waitExit(); e.Code != 3 || e.Error != "first line\nleaving" {
		t.Errorf("app.exit: %+v", e)
	}
	if got := len(w.got()); got != 1+n {
		t.Errorf("%d replies, want %d", got, 1+n)
	}

	w.mu.Lock()
	w.seq = 0 // 始め直した App は、数え直す
	w.mu.Unlock()
	w.open()
	startChild(t, w)
	handOver(t, w.c, sock)
	w2 := newAppWindow(t, sock, w.ws, w.id)
	w2.open()
	w2.send(exitWith(0))
	if e := w2.waitExit(); e.Code != 0 || e.Error != "" {
		t.Errorf("app.exit of an adopted app: %+v", e)
	}
}

// App のプロセスは終わったが、Window が app.ack を返さないので、残りをまだ読んでいない間に引き継いでも、終わったことが分かる。
func TestHandoverOfAGoneApp(t *testing.T) {
	srv, sock, w, openPane := appServer(t)
	startApp(t, w, openPane)
	w.mu.Lock()
	w.noAck = true
	w.mu.Unlock()
	startChild(t, w)
	a := srv.apps.get(w.id)
	a.change(func() { a.acked = a.sent - ackWindow }) // 次の返事を読んだところで、app.ack を待つ
	w.send(echo(1))
	w.waitReplies(2)
	w.send(exitWith(0))
	waitFor(t, "the end of the process", func() bool { return isClosed(a.gone) })
	if srv.apps.get(w.id) == nil {
		t.Fatal("the rest was read without an ack")
	}
	handOver(t, w.c, sock)
	w2 := newAppWindow(t, sock, w.ws, w.id)
	waitFor(t, "the pane of an ended app closes", func() bool { return len(w2.panes()) == 0 })
}

// serve を止めるとき、App の子が残っていても、待ち続けない。
func TestCloseWithAChildOfAnAppLeft(t *testing.T) {
	srv, _, w, openPane := appServer(t)
	startApp(t, w, openPane)
	startChild(t, w)
	a := srv.apps.get(w.id)
	start := time.Now()
	srv.Close()
	if d := time.Since(start); d > appGrace {
		t.Errorf("the shutdown took %v", d)
	}
	if !isClosed(a.done) {
		t.Error("the app is still there after the shutdown")
	}
}

// 標準入力が閉じても終わらない App は、しばらくして止める。serve を止めるときも待ち続けない。
func TestAppThatDoesNotEnd(t *testing.T) {
	srv, _, w, openPane := appServer(t)
	startApp(t, w, openPane)
	w.send(fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: false, Hang: true, Last: "", Child: false, Unsaved: nil, Again: ""})
	w.waitReplies(1)
	a := srv.apps.get(w.id)
	start := time.Now()
	srv.Close()
	if !isClosed(a.done) {
		t.Error("the app is still there after the shutdown")
	}
	if d := time.Since(start); d > 3*appGrace {
		t.Errorf("the shutdown took %v", d)
	}
}

// app.send は、返事を待たずに続けて送っても、送った順に App に届く。App が読まない間も、ほかの要求を待たせない。
func TestAppSendOrder(t *testing.T) {
	_, sock, w, openPane := appServer(t)
	file := startApp(t, w, openPane)
	w.send(fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: file, Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""})

	raw := newRawClient(t, sock)
	pane := map[string]any{"workspaceId": w.ws, "id": w.id}
	raw.request("app.open", pane)
	raw.wait()
	const n = 2000
	pad := strings.Repeat("p", 1000) // 全部で、ソケットに溜まる量より多い
	for i := range n {
		raw.request("app.send", map[string]any{"workspaceId": w.ws, "id": w.id, "messages": []any{map[string]any{"echo": i, "pad": pad}}})
	}
	raw.wait() // App が何も読まなくても、最後の app.send まで返事が来る
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for want := 0; want < n; {
		m, err := raw.codec.Read()
		if err != nil {
			t.Fatal(err)
		}
		if m.Method != "app.message" {
			continue
		}
		var p struct {
			Seq      int64       `json:"seq"`
			Messages []fakeReply `json:"messages"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		for _, r := range p.Messages {
			if r.Echo != want {
				t.Fatalf("message %d came as number %d", r.Echo, want)
			}
			want++
		}
		b, _ := json.Marshal(map[string]any{"workspaceId": w.ws, "id": w.id, "seq": p.Seq})
		if err := raw.codec.Write(&rpc.Message{ID: nil, Method: "app.ack", Params: b, Result: nil, Error: nil}); err != nil {
			t.Fatal(err)
		}
	}
}

func lines(n int) fakeAsk {
	return fakeAsk{Echo: nil, Env: "", Lines: n, Half: false, Stall: "", Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""}
}

// Window が app.ack を返さなければ、ackWindow のあたりで止まり、返せば続きが全部届く。Window がいなくなれば、読んで捨てる。
func TestAppBackPressure(t *testing.T) {
	_, sock, w, openPane := appServer(t)
	startApp(t, w, openPane)
	w.mu.Lock()
	w.noAck = true
	w.mu.Unlock()
	const n = 2000
	w.send(lines(n))
	waitFor(t, "the window is full", func() bool { w.mu.Lock(); defer w.mu.Unlock(); return w.seq >= ackWindow })
	time.Sleep(50 * time.Millisecond)
	w.mu.Lock()
	if w.seq > 2*ackWindow {
		t.Errorf("%d bytes came without an ack", w.seq)
	}
	w.noAck = false
	w.mu.Unlock()
	w.ack()
	w.waitReplies(n)

	w.mu.Lock()
	w.noAck = true
	w.mu.Unlock()
	w.send(lines(n))
	waitFor(t, "the window is full again", func() bool { return len(w.got()) > n })
	w.c.Close()
	w2 := newAppWindow(t, sock, w.ws, w.id)
	// 見ている Window がいない間に App が書いたものは捨てられ、App は止まらない
	waitFor(t, "the app goes on", func() bool {
		r := w2.open()
		return r.Received == 2
	})
	before := len(w2.got())
	w2.send(echo(7))
	waitFor(t, "echo in the new window", func() bool {
		got := w2.got()
		return len(got) > before && got[len(got)-1].Echo == 7
	})
	if got := len(w.got()) + len(w2.got()); got > 2*n+1 {
		t.Errorf("%d replies in both windows", got)
	}
}

// 引き継ぎ：App は同じプロセスのまま動き続ける。App がまだ読んでいないメッセージも、App が半分まで書いた行も、失われない。
// 引き継いだ App の終わりも、同じように届く。
func TestHandoverKeepsApps(t *testing.T) {
	_, sock, w, openPane := appServer(t)
	file := startApp(t, w, openPane)
	pid := w.open().PID
	stall := file + ".go"
	w.send(fakeAsk{Echo: nil, Env: "", Lines: 0, Half: true, Stall: "", Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""},
		fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: stall, Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""})
	w.waitReplies(0)
	// ソケットに入りきらない量を、App が読まない間に送る
	const n = 5000
	for i := 0; i < n; i += 100 {
		var asks []fakeAsk
		for j := range 100 {
			a := echo(i + j)
			a.Env = strings.Repeat("e", 200)
			asks = append(asks, a)
		}
		w.send(asks...)
	}
	handOver(t, w.c, sock)
	w2 := newAppWindow(t, sock, w.ws, w.id)
	if r := w2.open(); r.PID != pid || r.Received != n+2 {
		t.Fatalf("app.open after the handover: %+v, want pid %d and %d", r, pid, n+2)
	}
	if err := os.WriteFile(stall, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	w2.send(unsavedNow(true))
	got := w2.waitReplies(n + 2)
	if got[0].Half != "first-half" {
		t.Errorf("the line cut by the handover: %+v", got[0])
	}
	for i, r := range got[1 : n+1] {
		if r.Echo != i {
			t.Fatalf("message %d came as number %d", r.Echo, i)
		}
	}

	// もう一度引き継いでから、落とす。終了コードは分からないが、理由は届き、始め直せる（PATH も同じ）
	handOver(t, w2.c, sock)
	w3 := newAppWindow(t, sock, w.ws, w.id)
	if r := w3.open(); r.PID != pid {
		t.Fatalf("pid after the second handover: %+v, want %d", r, pid)
	}
	if err := w3.c.Call(context.Background(), "extra.close", map[string]any{"workspaceId": w.ws, "id": w.id}, nil); !isCode(err, rpc.CodeBusy) {
		t.Errorf("closing an adopted app with unsaved changes: %v", err)
	}
	w3.send(fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: true, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""})
	if e := w3.waitExit(); e.Code != -1 || !strings.HasPrefix(e.Error, "panic: boom") {
		t.Errorf("app.exit of an adopted app that failed: %+v", e)
	}
	if r := w3.open(); r.PID == pid {
		t.Errorf("app.open after a failure: %+v", r)
	}
	w3.send(fakeAsk{Echo: nil, Env: "PATH", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: ""})
	if got := w3.waitReplies(1); !strings.HasPrefix(got[0].Env, "PATH=/from/the/pane:") {
		t.Errorf("PATH of an app started after the handover: %q", got[0].Env)
	}

	// 引き継いだ App が自分で終わったら、ペインを閉じる
	handOver(t, w3.c, sock)
	w4 := newAppWindow(t, sock, w.ws, w.id)
	w4.open()
	w4.send(exitWith(0))
	if e := w4.waitExit(); e.Code != 0 || e.Error != "" {
		t.Errorf("app.exit of an adopted app: %+v", e)
	}
	waitFor(t, "the pane of an ended app closes", func() bool { return len(w4.panes()) == 0 })
}

// 終わりかけの App：終了コードの行は読んだが、標準出力の終わりはまだ読んでいない間に引き継ぐ。終了コードは次の serve にも伝わり、
// 普通に終わった App として扱う。
func TestHandoverOfAnEndingApp(t *testing.T) {
	srv, sock, w, openPane := appServer(t)
	file := startApp(t, w, openPane)
	a := srv.apps.get(w.id)
	last := file + ".go"
	w.send(fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: false, Hang: false, Last: last, Child: false, Unsaved: nil, Again: ""})
	waitFor(t, "the exit code", func() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.exitCode == 0 })
	handOver(t, w.c, sock)
	w2 := newAppWindow(t, sock, w.ws, w.id)
	w2.open()
	if err := os.WriteFile(last, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if e := w2.waitExit(); e.Code != 0 || e.Error != "" {
		t.Errorf("app.exit: %+v", e)
	}
	waitFor(t, "the pane of an ended app closes", func() bool { return len(w2.panes()) == 0 })
}

// 終わった App のペインを閉じている途中なら、引き継ぎは、閉じ終えるまで待つ。
func TestHandoverWaitsForThePaneOfAnEndedApp(t *testing.T) {
	srv, _, w, openPane := appServer(t)
	startApp(t, w, openPane)
	release := srv.ws.HoldForTest(t) // ペインを閉じる所（closeExtra）で止める
	a := srv.apps.get(w.id)
	if err := a.send([]json.RawMessage{json.RawMessage(`{"exit":0}`)}); err != nil {
		t.Error(err)
	}
	waitFor(t, "the app ends", func() bool { return srv.apps.get(w.id) == nil })
	var undo undoList
	paused := make(chan error, 1)
	go func() { paused <- srv.apps.pauseApps(&undo) }()
	select {
	case err := <-paused:
		t.Errorf("the handover did not wait for the pane: %v", err)
		paused <- err
	case <-time.After(100 * time.Millisecond):
	}
	release()
	if err := <-paused; err != nil {
		t.Error(err)
	}
	undo.run()
	waitFor(t, "the pane closes", func() bool { return len(w.panes()) == 0 })
}

// 引き継いだ状態に終了コードが無ければ（この項目を知らない serve から）、まだ分からないものとして扱う（0 と読まない）。
// プロセスがもう終わっていれば、その pid のプロセスには触らない。
func TestAdoptedAppExitCode(t *testing.T) {
	srv, _ := startFast(t)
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
		var st handoverState
		if err := json.Unmarshal(fmt.Appendf(nil, `{"apps":[%s]}`, tc.in), &st); err != nil {
			t.Fatal(err)
		}
		st.Apps[0].ID, st.Apps[0].PID, st.Apps[0].Stderr = "x9", os.Getpid(), -1
		fd, err := syscall.Dup(int(theirs.Fd()))
		theirs.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := srv.apps.adoptApps(&st, unixsock.NewFDTable([]int{fd})); err != nil {
			t.Fatal(err)
		}
		a := srv.apps.m["x9"]
		delete(srv.apps.m, "x9") // このプロセス自身なので、終わらせない
		a.conn.Close()
		if a.exitCode != tc.code || isClosed(a.gone) != tc.gone {
			t.Errorf("%s: exit code %d, gone %v", tc.in, a.exitCode, isClosed(a.gone))
		}
	}
}

// App を受け取れない（App を知らない版の）serve には、App が動いている間だけ、引き継がない。
func TestHandoverRefusedForApps(t *testing.T) {
	srv, _, w, openPane := appServer(t)
	file := filepath.Join(t.TempDir(), "a.txt")
	r := openPane(file)
	if !r.OK {
		t.Fatalf("open: %+v", r)
	}
	w.id = r.ID
	if _, _, err := srv.collect(handoverWriteVersion, nil); err != nil {
		t.Errorf("no app is running, but: %v", err)
	}
	w.open()
	if _, _, err := srv.collect(handoverWriteVersion, nil); !errors.Is(err, errSuccessorNoApps) {
		t.Errorf("an app is running: %v", err)
	}
	w.send(echo(1))
	w.waitReplies(1)
}

// 引き継げずに戻ったときは、App の読み書きが続く。
func TestHandoverFailureKeepsApps(t *testing.T) {
	_, sock, w, openPane := appServer(t)
	startApp(t, w, openPane)
	t.Setenv(handoverChildEnv, sock+".other") // 状態を受け取ってから、ソケットの場所が違うので断る
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.c.Call(context.Background(), "server.handover", map[string]any{"executable": exe}, nil); err == nil {
		t.Fatal("the handover did not fail")
	}
	w.send(echo(1))
	w.waitReplies(1)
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

// 保存していないもののある App は、確かめずには閉じない。
func TestUnsavedApp(t *testing.T) {
	_, _, w, openPane := appServer(t)
	call := func(method string, params map[string]any) error {
		return w.c.Call(context.Background(), method, params, nil)
	}
	refused := func(what string, err error) {
		t.Helper()
		e, ok := errors.AsType[*rpc.Error](err)
		if !ok || e.Code != rpc.CodeBusy || string(e.Data) != `{"reason":"unsaved"}` || len(w.panes()) != 1 {
			t.Fatalf("%s with unsaved changes: %v, panes %v", what, err, w.panes())
		}
	}
	closeWS := func(force bool) error { return call("workspace.close", map[string]any{"id": w.ws, "force": force}) }
	closePane := func(force bool) error {
		return call("extra.close", map[string]any{"workspaceId": w.ws, "id": w.id, "force": force})
	}

	startApp(t, w, openPane)
	w.send(unsavedNow(true))
	w.waitReplies(1)
	refused("workspace.close", closeWS(false))
	if got := closeCheck(t, w.c, w.ws); got != "unsaved" {
		t.Errorf("closeCheck = %q", got)
	}
	refused("extra.close", closePane(false))

	// 最後のターミナルが終わっても、App の横に新しいシェルが始まる
	first := listWS(t, w.c).find(w.ws).Terms[0]
	if err := call("term.close", map[string]any{"termId": first}); err != nil {
		t.Fatal(err)
	}
	ws := listWS(t, w.c).find(w.ws)
	if ws == nil || len(ws.Terms) != 1 || ws.Terms[0] == first || ws.Places[ws.Terms[0]].Replaces != first {
		t.Fatalf("after closing the last terminal: %+v", ws)
	}

	w.send(unsavedNow(false), unsavedNow(true))
	w.waitReplies(3)
	refused("workspace.close with force and keepUnsaved", call("workspace.close", map[string]any{"id": w.ws, "force": true, "keepUnsaved": true}))
	if err := closeWS(true); err != nil || listWS(t, w.c).find(w.ws) != nil {
		t.Fatalf("workspace.close with force: %v", err)
	}
}

// 保存していないもののある App の横で、代わりのシェルがすぐに終わる・始められないときは、始め直し続けず、ワークスペースも閉じずに、
// 終わったペインを残す。シェルが直れば、そのペインで始められる。
func TestUnsavedAppBesideBrokenShell(t *testing.T) {
	_, _, w, openPane := appServer(t)
	call := func(method string, params map[string]any) error {
		return w.c.Call(context.Background(), method, params, nil)
	}
	dir := t.TempDir()
	shell, starts := filepath.Join(dir, "shell"), filepath.Join(dir, "starts")
	setShell := func(script string) {
		t.Helper()
		// 動いているシェルのファイルは書き換えられないことがあるので、置き換える
		if err := errors.Join(os.WriteFile(shell+".new", []byte(script), 0o700), os.Rename(shell+".new", shell)); err != nil {
			t.Fatal(err)
		}
	}
	const works = "#!/bin/sh\nexec /bin/sh\n"
	setShell(works)
	first := listWS(t, w.c).find(w.ws).Terms[0]
	last := createTerm(t, w.c, map[string]any{"workspaceId": w.ws, "shell": shell})
	startApp(t, w, openPane)
	w.send(unsavedNow(true))
	w.waitReplies(1)
	if err := call("term.close", map[string]any{"termId": first}); err != nil {
		t.Fatal(err)
	}
	// ended は、終わって残っている、ただ 1 つのターミナル
	ended := func() (id string) {
		t.Helper()
		waitFor(t, "an ended terminal that stays", func() bool {
			all := listTerms(t, w.c)
			for id = range all {
			}
			return len(all) == 1 && all[id]["alive"] == false
		})
		return id
	}

	// 始められない
	setShell("#!/no/such/interpreter\n")
	if err := call("term.close", map[string]any{"termId": last}); err != nil {
		t.Fatal(err)
	}
	if id := ended(); id != last {
		t.Errorf("the terminal that stays is %s, want %s", id, last)
	}

	// 始まるとすぐに終わる
	setShell("#!/bin/sh\necho >>" + starts + "\nexit 3\n")
	if err := call("term.close", map[string]any{"termId": last}); err != nil {
		t.Fatal(err)
	}
	id := ended()
	time.Sleep(200 * time.Millisecond) // 始め直し続けるなら、この間に何度も始まる
	if b, err := os.ReadFile(starts); err != nil || len(b) != 1 {
		t.Errorf("the shell started %d times, want once (%v)", len(b), err)
	}
	if x := listWS(t, w.c).find(w.ws); x == nil || !slices.Equal(x.Terms, []string{id}) || id == last || len(w.panes()) != 1 {
		t.Fatalf("after the shell ended at once: %+v, the ended terminal %s", x, id)
	}

	setShell(works)
	if err := call("term.restart", map[string]any{"termId": id}); err != nil {
		t.Errorf("restart with a shell that works: %v", err)
	}
}

// again は、left を残して始め直すことを頼む。
func again(left string) fakeAsk {
	return fakeAsk{Echo: nil, Env: "", Lines: 0, Half: false, Stall: "", Exit: nil, Panic: false, Hang: false, Last: "", Child: false, Unsaved: nil, Again: left}
}

// waitAgain は、app.again が全部で n 件届くのを待ち、最後の pid を返す。
func (w *appWindow) waitAgain(n int) int {
	w.t.Helper()
	pid := 0
	waitFor(w.t, "app.again", func() bool {
		var all []json.RawMessage
		w.notes.mu.Lock()
		for _, m := range w.notes.got {
			if m.Method == "app.again" {
				all = append(all, m.Params)
			}
		}
		w.notes.mu.Unlock()
		if len(all) < n {
			return false
		}
		var p struct {
			ID  string `json:"id"`
			PID int    `json:"pid"`
		}
		if err := json.Unmarshal(all[n-1], &p); err != nil || p.ID != w.id {
			w.t.Errorf("app.again: %v %s", err, all[n-1])
		}
		pid = p.PID
		return true
	})
	return pid
}

// left は、動いている App が、前の App から受け取ったもの。
func (w *appWindow) left() string {
	w.t.Helper()
	n := len(w.got())
	w.send(envAsk(fakeLeft))
	return strings.TrimPrefix(w.waitReplies(n + 1)[n].Env, fakeLeft+"=")
}

// 始め直すことを頼んで終わった App：ペインは残り、前の App の残したものを受け取った新しい App になる。普通に終わったことは知らせない。
// 残したものを渡すのは 1 度だけで、落ちたあとに始めるときは渡さない。
func TestAppAgain(t *testing.T) {
	_, _, w, openPane := appServer(t)
	startApp(t, w, openPane)
	pid := w.open().PID
	w.send(again(`{"n":1}`))
	next := w.waitAgain(1)
	if r := w.open(); r.PID != next || next == pid || r.Received != 0 {
		t.Fatalf("app.open after the app started again: %+v, want pid %d and not %d", r, next, pid)
	}
	if got := w.left(); got != `{"n":1}` {
		t.Errorf("the new app got %q", got)
	}
	w.send(again(`{"n":2}`))
	w.waitAgain(2)
	w.open()
	if got := w.left(); got != `{"n":2}` {
		t.Errorf("the third app got %q", got)
	}
	if len(w.exits) != 0 || len(w.panes()) != 1 {
		t.Errorf("app.exit %+v, panes %v", w.exits, w.panes())
	}
	w.send(exitWith(3))
	w.waitExit()
	w.open()
	if got := w.left(); got != "" {
		t.Errorf("an app started after a failure got %q", got)
	}
}

// 始め直せなければ、理由を知らせてペインを残す。人が始め直したときに、残したものを渡す。
func TestAppAgainFails(t *testing.T) {
	_, _, w, openPane := appServer(t)
	startApp(t, w, openPane)
	w.open()
	missing := true
	install.SetExecutableForTest(t, func() (string, error) {
		if missing {
			return "", errors.New("no executable")
		}
		return os.Executable()
	})
	w.send(again(`{"n":1}`))
	if e := w.waitExit(); e.Code != -1 || !strings.Contains(e.Error, "no executable") {
		t.Errorf("app.exit: %+v", e)
	}
	missing = false
	w.open()
	if got := w.left(); got != `{"n":1}` {
		t.Errorf("the app that a person started again got %q", got)
	}
}

// 引き継いだ App が始め直すと、新しい serve の実行ファイルの App になる。
func TestAdoptedAppAgain(t *testing.T) {
	_, sock, w, openPane := appServer(t)
	startApp(t, w, openPane)
	pid := w.open().PID
	serve := handOver(t, w.c, sock)
	w2 := newAppWindow(t, sock, w.ws, w.id)
	if r := w2.open(); r.PID != pid {
		t.Fatalf("pid after the handover: %d, want %d", r.PID, pid)
	}
	w2.send(again(`{"n":1}`))
	w2.waitAgain(1)
	w2.open()
	if got := w2.left(); got != `{"n":1}` {
		t.Errorf("the new app got %q", got)
	}
	w2.send(envAsk("KISUI_TEST_MARK")) // 新しい serve だけが持つ
	if got := w2.waitReplies(2)[1].Env; got != "KISUI_TEST_MARK=from-gui" {
		t.Errorf("the app was not started by the new serve (pid %d): %q", serve, got)
	}
}

// 始め直している途中の App は、引き継ぎが始め直し終えるまで待ち、新しい App を渡す。
func TestHandoverWaitsForAnAppStartingAgain(t *testing.T) {
	srv, _, w, openPane := appServer(t)
	startApp(t, w, openPane)
	w.open()
	release := srv.ws.HoldForTest(t) // 始め直す所（extraOf）で止める
	if err := srv.apps.get(w.id).send([]json.RawMessage{json.RawMessage(`{"again":"{}"}`)}); err != nil {
		t.Error(err)
	}
	waitFor(t, "the app ends", func() bool { return srv.apps.get(w.id) == nil })
	var undo undoList
	paused := make(chan error, 1)
	go func() { paused <- srv.apps.pauseApps(&undo) }()
	time.Sleep(50 * time.Millisecond)
	release()
	if err := <-paused; err != nil {
		t.Error(err)
	}
	a := srv.apps.get(w.id)
	if a == nil {
		t.Fatal("no app after the pause")
	}
	a.mu.Lock()
	frozen := a.frozen
	a.mu.Unlock()
	if !frozen {
		t.Error("the app that started again is not paused")
	}
	undo.run()
	w.open()
	if got := w.left(); got != "{}" {
		t.Errorf("the new app got %q", got)
	}
}
