package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"maps"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// notes は届いた通知を溜める。
type notes struct {
	mu  sync.Mutex
	got []*rpc.Message
}

func (n *notes) handle(_ context.Context, m *rpc.Message) (any, error) {
	if m.IsNotification() {
		n.mu.Lock()
		n.got = append(n.got, m)
		n.mu.Unlock()
	}
	return nil, nil
}

// output は term.output の中身を順に並べる。seq が連続していることも確かめる。
func (n *notes) output(t *testing.T, id string) (data []byte, last int64) {
	t.Helper()
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, m := range n.got {
		if m.Method != "term.output" {
			continue
		}
		var p struct {
			TermID string `json:"termId"`
			Seq    int64  `json:"seq"`
			Data   string `json:"data"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if p.TermID != id {
			continue
		}
		b, err := base64.StdEncoding.DecodeString(p.Data)
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, b...)
		last = p.Seq
	}
	return
}

func (n *notes) find(method string) *rpc.Message {
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, m := range n.got {
		if m.Method == method {
			return m
		}
	}
	return nil
}

func termClient(t *testing.T, sock string) (*rpc.Conn, *notes) {
	t.Helper()
	nt := &notes{mu: sync.Mutex{}, got: nil}
	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	cn := rpc.NewConn(c, rpc.JSON{MaxLine: 0}, nt.handle)
	t.Cleanup(func() { cn.Close() })
	if err := cn.Call(context.Background(), "session.hello", hello(Protocol.Major), nil); err != nil {
		t.Fatal(err)
	}
	return cn, nt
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

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// createWS は workspace.create を送り、ワークスペースとその最初のターミナルの id を返す。
func createWS(t *testing.T, c *rpc.Conn) (id, first string) {
	t.Helper()
	return createWSIn(t, c, "")
}

// createWSIn は dir つきの workspace.create を送る（dir が空なら付けない）。
func createWSIn(t *testing.T, c *rpc.Conn, dir string) (id, first string) {
	t.Helper()
	var r struct {
		ID     string `json:"id"`
		TermID string `json:"termId"`
	}
	params := map[string]any{}
	if dir != "" {
		params["dir"] = dir
	}
	if err := c.Call(context.Background(), "workspace.create", params, &r); err != nil {
		t.Fatal(err)
	}
	if r.ID == "" || r.TermID == "" {
		t.Fatalf("workspace.create: %+v", r)
	}
	return r.ID, r.TermID
}

// createTerm は足したターミナルを足して id を返す。extra に workspaceId が無ければ、ワークスペースも作る。
func createTerm(t *testing.T, c *rpc.Conn, extra map[string]any) string {
	t.Helper()
	p := map[string]any{"cols": 80, "rows": 24, "shell": "/bin/sh"}
	maps.Copy(p, extra)
	if _, ok := p["workspaceId"]; !ok {
		p["workspaceId"], _ = createWS(t, c)
	}
	var r struct {
		TermID string `json:"termId"`
		PID    int    `json:"pid"`
		Cwd    string `json:"cwd"`
	}
	if err := c.Call(context.Background(), "term.create", p, &r); err != nil {
		t.Fatal(err)
	}
	if r.TermID == "" || r.PID == 0 {
		t.Fatalf("create: %+v", r)
	}
	return r.TermID
}

func TestTermInputOutputExitTitle(t *testing.T) {
	srv, sock := start(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	id := createTerm(t, c, nil)

	if err := c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("printf 'hi-%s\\033]0;mytitle\\007' there; exit 3\n")}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "exit", func() bool { return nt.find("term.exit") != nil })
	out, _ := nt.output(t, id)
	if !bytes.Contains(out, []byte("hi-there")) {
		t.Errorf("output: %q", out)
	}
	var ex struct{ Code int }
	json.Unmarshal(nt.find("term.exit").Params, &ex)
	if ex.Code != 3 {
		t.Errorf("exit code %d", ex.Code)
	}
	var ti struct{ Title string }
	if m := nt.find("term.title"); m == nil {
		t.Error("no term.title")
	} else if json.Unmarshal(m.Params, &ti); ti.Title != "mytitle" {
		t.Errorf("title %q", ti.Title)
	}
	var l struct {
		Terms []struct {
			TermID string
			Title  string
			Alive  bool
			Cols   int
		}
	}
	if err := c.Call(ctx, "term.list", struct{}{}, &l); err != nil {
		t.Fatal(err)
	}
	// シェルが終わったペインは serve が閉じる（ほかのペインがあるので、ワークスペースは残る）
	if len(l.Terms) != 1 || l.Terms[0].TermID == id || !l.Terms[0].Alive || l.Terms[0].Cols != 80 {
		t.Errorf("list: %+v", l)
	}
	if srv.panes.count() != 1 {
		t.Errorf("count")
	}
	err := c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("x")}, nil)
	if e, ok := err.(*rpc.Error); !ok || e.Code != rpc.CodeNotFound {
		t.Errorf("input after exit: %v", err)
	}
}

func TestTermErrors(t *testing.T) {
	_, sock := start(t)
	c := dial(t, sock)
	ctx := context.Background()
	err := c.Call(ctx, "term.list", struct{}{}, nil)
	if e, ok := err.(*rpc.Error); !ok || e.Code != rpc.CodeInvalidRequest {
		t.Errorf("before hello: %v", err)
	}
	c, _ = termClient(t, sock)
	err = c.Call(ctx, "term.create", map[string]any{"workspaceId": "w1", "cols": 0, "rows": 1}, nil)
	if e, ok := err.(*rpc.Error); !ok || e.Code != rpc.CodeInvalidParams {
		t.Errorf("bad size: %v", err)
	}
	err = c.Call(ctx, "term.create", map[string]any{"workspaceId": "nope", "cols": 1, "rows": 1}, nil)
	if e, ok := err.(*rpc.Error); !ok || e.Code != rpc.CodeNotFound {
		t.Errorf("unknown workspace: %v", err)
	}
	err = c.Call(ctx, "term.attach", map[string]any{"termId": "t99"}, nil)
	if e, ok := err.(*rpc.Error); !ok || e.Code != rpc.CodeNotFound {
		t.Errorf("attach: %v", err)
	}
}

func TestTermResize(t *testing.T) {
	_, sock := start(t)
	c, nt := termClient(t, sock)
	id := createTerm(t, c, nil)
	ctx := context.Background()
	if err := c.Call(ctx, "term.resize", map[string]any{"termId": id, "cols": 100, "rows": 30}, nil); err != nil {
		t.Fatal(err)
	}
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("stty size; exit\n")}, nil)
	waitFor(t, "exit", func() bool { return nt.find("term.exit") != nil })
	out, _ := nt.output(t, id)
	if !strings.Contains(string(out), "30 100") {
		t.Errorf("stty: %q", out)
	}
}

// ack が無いと 256 KiB で送るのが止まり、その間も溜まる。attach は、溜まった出力ではなく画面の状態の書き出しを返す。
func TestTermFlowControlAndAttach(t *testing.T) {
	_, sock := start(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	id := createTerm(t, c, nil)

	// 600 KiB 出して止まる（リングには収まる量）。
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("head -c 614400 /dev/zero | tr '\\0' 'a'; printf END\n")}, nil)

	waitFor(t, "first window", func() bool { _, last := nt.output(t, id); return last >= ackWindow })
	time.Sleep(300 * time.Millisecond)
	_, last := nt.output(t, id)
	if last != ackWindow {
		t.Fatalf("sent %d before ack, want %d", last, ackWindow)
	}

	// attach は、溜めた出力の長さによらず、画面の状態（見えている画面 + scrollback）の書き出しを返す。
	var a attachResult
	waitFor(t, "buffer full", func() bool {
		if err := c.Call(ctx, "term.attach", map[string]any{"termId": id}, &a); err != nil {
			t.Fatal(err)
		}
		return a.Seq >= 614400
	})
	snap := a.snapshot(t)
	if !bytes.HasPrefix(snap, []byte("\x1bc")) || !bytes.Contains(snap, []byte("END")) {
		t.Errorf("snapshot does not start from a reset or lost the last line: %d bytes", len(snap))
	}
	if len(snap) >= 614400 { // scrollback 5000 行 × 80 桁までに収まる
		t.Errorf("snapshot is %d bytes; it should be the screen and 5000 lines of scrollback, not the output", len(snap))
	}
	if a.Cols != 80 || a.Rows != 24 {
		t.Errorf("size = %dx%d", a.Cols, a.Rows)
	}

	// attach したあとは、そこから先が流れる。ack すると続きが来る。
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("printf AFTER\n")}, nil)
	waitFor(t, "after attach", func() bool {
		out, _ := nt.output(t, id)
		return bytes.HasSuffix(out, []byte("AFTER\r\n")) || bytes.Contains(out[ackWindow:], []byte("AFTER"))
	})
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("exit\n")}, nil)
}

// Window の中なら ack の度に続きが送られる。
func TestTermAckResumes(t *testing.T) {
	_, sock := start(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	id := createTerm(t, c, nil)
	const total = 600 << 10
	// 終わりの印 DONE は printf の書式で組み立てる。打ち込んだ行のエコーに DONE がそのまま出ると、
	// 出力が届き切る前に待ちを抜けてしまう。
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("head -c 614400 /dev/zero | tr '\\0' 'b'; printf 'DO%s' NE\n")}, nil)
	acked := int64(0)
	waitFor(t, "all output", func() bool {
		out, last := nt.output(t, id)
		if last > acked {
			acked = last
			c.Notify("term.ack", map[string]any{"termId": id, "seq": last})
		}
		return bytes.Contains(out, []byte("DONE"))
	})
	out, last := nt.output(t, id)
	if n := bytes.Count(out, []byte("b")); n < total || n > total+8 { // 打ち込んだ行のエコーにも b がある
		t.Errorf("got %d b", n)
	}
	if last != int64(len(out)) {
		t.Errorf("seq %d, bytes %d", last, len(out))
	}
}

func TestTermShutdownHangsUpShells(t *testing.T) {
	srv, sock := start(t)
	c, _ := termClient(t, sock)
	id := createTerm(t, c, nil)
	tm, err := srv.prog(id)
	if err != nil {
		t.Fatal(err)
	}
	srv.Close()
	waitFor(t, "shell gone", func() bool { return !tm.State().Alive })
}

// リングが溢れたあとも、ack すれば続きが流れる（捨てられた分は seq が飛ぶ）。
func TestTermResumesAfterOverflow(t *testing.T) {
	_, sock := start(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	id := createTerm(t, c, nil)
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("head -c 2097152 /dev/zero | tr '\\0' 'a'; printf END\n")}, nil)
	waitFor(t, "first window", func() bool { _, last := nt.output(t, id); return last >= ackWindow })
	var a attachResult
	waitFor(t, "overflow", func() bool {
		if err := c.Call(ctx, "term.attach", map[string]any{"termId": id}, &a); err != nil {
			t.Fatal(err)
		}
		return a.Seq >= 2<<20
	})
	// attach は末尾まで進めてしまうので、溢れを作り直す: もう 2 MiB 出して ack 無しで待つ。
	// FIN は printf の書式で組み立てる。打ち込んだ行のエコー（printf FIN\r\n）に当たって、待たずに抜けないように。
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("head -c 2097152 /dev/zero | tr '\\0' 'c'; printf 'FI%s' N\n")}, nil)
	waitFor(t, "window", func() bool { _, last := nt.output(t, id); return last > a.Seq })
	time.Sleep(300 * time.Millisecond)
	var acked int64
	waitFor(t, "FIN after acks", func() bool {
		out, last := nt.output(t, id)
		if last > acked {
			acked = last
			c.Notify("term.ack", map[string]any{"termId": id, "seq": last})
		}
		return bytes.Contains(out, []byte("FIN"))
	})
}

// リングが溢れても、ack が無ければ 256 KiB より先は送らない（送り続けると GUI に溜まり、打ったキーや ping の返事が遅れる）。
// ack すれば、残っている先頭から（seq が飛んで）また 256 KiB だけ届き、GUI は欠けを知って取り直せる。
func TestTermFlowControlSurvivesOverflow(t *testing.T) {
	_, sock := start(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	id := createTerm(t, c, nil)
	done := filepath.Join(t.TempDir(), "done")
	c.Call(ctx, "term.input", map[string]any{"termId": id, "data": b64("head -c 16777216 /dev/zero; : > '" + done + "'\n")}, nil)
	waitFor(t, "all output read by serve", func() bool { _, err := os.Stat(done); return err == nil })
	time.Sleep(100 * time.Millisecond)
	out, last := nt.output(t, id)
	if last != ackWindow || len(out) != ackWindow {
		t.Fatalf("sent %d bytes up to %d without ack, want %d", len(out), last, ackWindow)
	}

	c.Notify("term.ack", map[string]any{"termId": id, "seq": last})
	waitFor(t, "output after the gap", func() bool { got, _ := nt.output(t, id); return len(got) >= 2*ackWindow })
	time.Sleep(100 * time.Millisecond)
	out, last = nt.output(t, id)
	if len(out) != 2*ackWindow || last <= int64(len(out)) {
		t.Errorf("sent %d bytes up to %d after one ack, want %d bytes and a gap", len(out), last, 2*ackWindow)
	}
}

// workspace.create の closeOnExit（Workspace context のメモを書くエディタ）なら、argv のコマンドが終わると、シェルと同じに
// ペインを閉じ、最後のペインならワークスペースも閉じる。
func TestTermCloseOnExitCommand(t *testing.T) {
	_, sock := start(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	var created struct {
		ID     string `json:"id"`
		TermID string `json:"termId"`
	}
	argv := []string{"/bin/sh", "-c", "printf edited"}
	if err := c.Call(ctx, "workspace.create", map[string]any{"argv": argv, "name": "", "closeOnExit": true}, &created); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "removed", func() bool {
		for _, raw := range nt.all("workspace.changed") {
			var m struct{ Removed []string }
			if json.Unmarshal(*raw, &m); slices.Contains(m.Removed, created.ID) {
				return true
			}
		}
		return false
	})
	if listWS(t, c).find(created.ID) != nil {
		t.Error("the workspace of the ended command is still there")
	}
	if err := c.Call(ctx, "term.restart", map[string]any{"termId": created.TermID}, nil); !isCode(err, rpc.CodeNotFound) {
		t.Errorf("restart after the tab closed: %v", err)
	}
}

// kisui pane open のコマンド（workspace.create の argv）が終わっても、ワークスペースは閉じず、ペインは出力と一緒に残る
// （ペインごとの印 keepOnExit）。term.restart で新しいシェルが始まり、termId はそのまま。始めたシェルが終わると、
// 今度はワークスペースが閉じる。動いているプロセスには term.restart を送れない。
func TestTermKeptPaneRestart(t *testing.T) {
	srv, sock := start(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	hold := filepath.Join(t.TempDir(), "hold")
	if err := os.WriteFile(hold, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var created struct {
		ID     string `json:"id"`
		TermID string `json:"termId"`
	}
	// hold のファイルがある間は終わらないコマンド
	argv := []string{"/bin/sh", "-c", `while [ -e "$0" ]; do sleep 0.05; done; printf cmd-done`, hold}
	if err := c.Call(ctx, "workspace.create", map[string]any{"argv": argv, "name": "worker"}, &created); err != nil {
		t.Fatal(err)
	}
	id, first := created.ID, created.TermID
	split := createTerm(t, c, map[string]any{"workspaceId": id})

	if err := c.Call(ctx, "term.restart", map[string]any{"termId": split}, nil); !isCode(err, rpc.CodeBusy) {
		t.Errorf("restart a running split: %v", err)
	}
	if err := c.Call(ctx, "term.restart", map[string]any{"termId": first}, nil); !isCode(err, rpc.CodeBusy) {
		t.Errorf("restart a running shell: %v", err)
	}
	// 残すのはコマンドのペインだけにする（ほかのペインがあっても、コマンドのペインは残る。TestTermEveryPaneCloses）
	if err := c.Call(ctx, "term.close", map[string]any{"termId": split}, nil); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(hold); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "exit", func() bool {
		for _, raw := range nt.all("term.exit") {
			var e struct {
				TermID string `json:"termId"`
			}
			json.Unmarshal(*raw, &e)
			if e.TermID == first {
				return true
			}
		}
		return false
	})
	// コマンドが終わってもワークスペースは残り、出力を読める（kisui pane read）。
	time.Sleep(100 * time.Millisecond)
	var l wsList
	if err := c.Call(ctx, "workspace.list", map[string]any{}, &l); err != nil || len(l.Workspaces) != 1 || !slices.Equal(l.Workspaces[0].Terms, []string{first}) {
		t.Fatalf("list: %+v %v", l, err)
	}
	if err := c.Call(ctx, "term.attach", map[string]any{"termId": first}, nil); err != nil {
		t.Errorf("attach to the ended command: %v", err)
	}
	if out, _ := nt.output(t, first); !bytes.Contains(out, []byte("cmd-done")) {
		t.Errorf("output of the command: %q", out)
	}
	var r struct {
		PID int    `json:"pid"`
		Cwd string `json:"cwd"`
	}
	if err := c.Call(ctx, "term.restart", map[string]any{"termId": first}, &r); err != nil || r.PID == 0 {
		t.Fatalf("restart: %+v %v", r, err)
	}
	want := "again-ok <" + srv.primarySocketPath() + "," + first + "," + termToken(t, srv, first) + ">"
	// 始め直したシェルにも、kisui のコマンド（kisui pane list など）が serve に話しかけるための環境変数を渡す
	c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64(
		"printf 'again-ok <%s,%s,%s>' \"$" + panecmd.EnvSocket + "\" \"$" + panecmd.EnvPane + "\" \"$" + panecmd.EnvToken + "\"; exit 4\n")}, nil)
	waitFor(t, "second exit", func() bool {
		n := 0
		for _, raw := range nt.all("term.exit") {
			var e struct{ Code int }
			json.Unmarshal(*raw, &e)
			if e.Code == 4 {
				n++
			}
		}
		return n == 1
	})
	if out, _ := nt.output(t, first); !bytes.Contains(out, []byte(want)) {
		t.Errorf("output after restart: %q", out)
	}
	// term.restart で始めたのはシェルなので、終わるとワークスペースが閉じる
	waitFor(t, "closed with the shell", func() bool {
		var l wsList
		return c.Call(ctx, "workspace.list", map[string]any{}, &l) == nil && len(l.Workspaces) == 0
	})
}

// term.close の keepRunning は、プログラムが動いているペインを閉じずに、busy（理由は running）で断る。何も動いていなければ閉じる。
func TestTermCloseKeepRunning(t *testing.T) {
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	ctx := context.Background()
	id, first := createWS(t, c)
	idle := createTerm(t, c, map[string]any{"workspaceId": id})
	c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64("sleep 60\n")}, nil)
	tm, _ := srv.prog(first)
	waitFor(t, "program running", tm.Busy)
	err := c.Call(ctx, "term.close", map[string]any{"termId": first, "keepRunning": true}, nil)
	if !isCode(err, rpc.CodeBusy) {
		t.Fatalf("err = %v", err)
	}
	var d struct{ Reason string }
	json.Unmarshal(err.(*rpc.Error).Data, &d)
	if d.Reason != "running" || !tm.Busy() {
		t.Errorf("reason %q, busy %v", d.Reason, tm.Busy())
	}
	other, _ := srv.prog(idle)
	waitFor(t, "the other shell is idle", func() bool { return !other.Busy() })
	if err := c.Call(ctx, "term.close", map[string]any{"termId": idle, "keepRunning": true}, nil); err != nil {
		t.Errorf("close an idle pane: %v", err)
	}
	if err := c.Call(ctx, "term.close", map[string]any{"termId": first}, nil); err != nil {
		t.Errorf("close without keepRunning: %v", err)
	}
}

// どのペインも同じ扱い（#552）：最初に作ったペインのシェルが終わっても、ほかのペインがあればワークスペースは残り、
// そのペインだけが閉じる。どのペインも term.close で閉じられ、最後のペインを閉じるとワークスペースが閉じる。
func TestTermEveryPaneCloses(t *testing.T) {
	_, sock := start(t)
	c, _ := termClient(t, sock)
	ctx := context.Background()
	id, first := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	termsOf := func() []string {
		var l wsList
		if err := c.Call(ctx, "workspace.list", map[string]any{}, &l); err != nil || len(l.Workspaces) != 1 {
			return nil
		}
		return l.Workspaces[0].Terms
	}

	c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64("exit\n")}, nil)
	waitFor(t, "the first pane closes, the workspace stays", func() bool { return slices.Equal(termsOf(), []string{split}) })
	if err := c.Call(ctx, "term.attach", map[string]any{"termId": first}, nil); !isCode(err, rpc.CodeNotFound) {
		t.Errorf("the ended pane should be closed: %v", err)
	}
	// 残ったペインから分けて、古いほうを閉じる
	other := createTerm(t, c, map[string]any{"workspaceId": id})
	if err := c.Call(ctx, "term.close", map[string]any{"termId": split}, nil); err != nil {
		t.Fatalf("close a pane: %v", err)
	}
	if got := termsOf(); !slices.Equal(got, []string{other}) {
		t.Fatalf("panes after close: %v", got)
	}
	// 最後のペインを閉じると、ワークスペースが閉じる
	if err := c.Call(ctx, "term.close", map[string]any{"termId": other}, nil); err != nil {
		t.Fatalf("close the last pane: %v", err)
	}
	var l wsList
	if err := c.Call(ctx, "workspace.list", map[string]any{}, &l); err != nil || len(l.Workspaces) != 0 {
		t.Errorf("the workspace should close with its last pane: %+v %v", l, err)
	}
	if err := c.Call(ctx, "term.attach", map[string]any{"termId": other}, nil); !isCode(err, rpc.CodeNotFound) {
		t.Errorf("the last pane should be closed: %v", err)
	}
}

// シェルのペインが終わっても、同じワークスペースの、コマンドが終わって残したペイン（keepOnExit）は残る
// （残したペインも 1 つのペインとして数えるので、ワークスペースは閉じない）。
func TestTermKeptPaneOutlivesShellPane(t *testing.T) {
	_, sock := start(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	var created struct {
		ID     string `json:"id"`
		TermID string `json:"termId"`
	}
	if err := c.Call(ctx, "workspace.create", map[string]any{"argv": []string{"/bin/sh", "-c", "printf kept-out"}, "name": "worker"}, &created); err != nil {
		t.Fatal(err)
	}
	split := createTerm(t, c, map[string]any{"workspaceId": created.ID})
	waitFor(t, "the command ends", func() bool {
		for _, raw := range nt.all("term.exit") {
			var e struct {
				TermID string `json:"termId"`
			}
			json.Unmarshal(*raw, &e)
			if e.TermID == created.TermID {
				return true
			}
		}
		return false
	})
	c.Call(ctx, "term.input", map[string]any{"termId": split, "data": b64("exit\n")}, nil)
	waitFor(t, "the shell pane closes, the kept pane stays", func() bool {
		var l wsList
		if err := c.Call(ctx, "workspace.list", map[string]any{}, &l); err != nil || len(l.Workspaces) != 1 {
			return false
		}
		return slices.Equal(l.Workspaces[0].Terms, []string{created.TermID})
	})
	if err := c.Call(ctx, "term.restart", map[string]any{"termId": created.TermID}, nil); err != nil {
		t.Errorf("restart the kept pane: %v", err)
	}
}

// term.create の split の誤りは、小さすぎるときだけ busy。ほかは not_found と invalid_params。
func TestTermSplitErrorCodes(t *testing.T) {
	_, sock := start(t)
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	call := func(split map[string]any) error {
		return c.Call(context.Background(), "term.create", map[string]any{"workspaceId": id, "cols": 80, "rows": 24, "shell": "/bin/sh", "split": split}, nil)
	}
	if err := call(map[string]any{"target": "t999", "dir": "right"}); !isCode(err, rpc.CodeNotFound) {
		t.Errorf("missing target: %v", err)
	}
	if err := call(map[string]any{"target": first, "dir": "diagonal"}); !isCode(err, rpc.CodeInvalidParams) {
		t.Errorf("bad dir: %v", err)
	}
}

// 返事を待たずに 1 文字ずつ送っても、届いた順に PTY へ書く。入力を読まないターミナルがあっても、ほかのターミナルの入力は止まらない。
func TestTermInputOrder(t *testing.T) {
	_, sock := start(t)
	c, nt := termClient(t, sock)
	stuck, id := createTerm(t, c, nil), createTerm(t, c, nil)
	ready := func(term, command string) {
		t.Helper()
		if err := c.Call(context.Background(), "term.input", map[string]any{"termId": term, "data": b64(command + "\n")}, nil); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "the command to start", func() bool {
			out, _ := nt.output(t, term)
			return bytes.Contains(out, []byte("go:"))
		})
	}
	ready(stuck, `stty -icanon -echo; printf 'go%s' :; sleep 60`)
	file := filepath.Join(t.TempDir(), "typed")
	ready(id, `stty -echo; printf 'go%s' :; head -n 1 > `+file+`; exit`)

	want := strings.Repeat("0123456789", 60)
	w := newRawClient(t, sock)
	go func() { // 返事は読んで捨てる（読まないと、serve が返事を書けずに止まる）
		for {
			if _, err := w.codec.Read(); err != nil {
				return
			}
		}
	}()
	input := func(term, data string) { w.request("term.input", map[string]any{"termId": term, "data": b64(data)}) }
	input(stuck, strings.Repeat("x", 1<<20)) // PTY に入りきらない
	for _, r := range want {
		input(id, string(r))
	}
	input(id, "\n")
	waitFor(t, "the line", func() bool {
		b, _ := os.ReadFile(file)
		return bytes.HasSuffix(b, []byte("\n"))
	})
	if b, _ := os.ReadFile(file); string(b) != want+"\n" {
		t.Errorf("typed %q", b)
	}
}

// rawClient は、返事を待たずに要求を送る Window。
type rawClient struct {
	t     *testing.T
	codec rpc.Codec
	id    int64
}

// newRawClient はつないで、session.hello を済ませる。
func newRawClient(t *testing.T, sock string) *rawClient {
	t.Helper()
	conn, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	client := rawClient{t: t, codec: rpc.JSON{MaxLine: 0}.NewCodec(conn, conn), id: 0}
	w := &client
	w.request("session.hello", hello(Protocol.Major))
	w.wait()
	return w
}

func (w *rawClient) request(method string, params any) {
	w.t.Helper()
	w.id++
	b, err := json.Marshal(params)
	if err != nil {
		w.t.Fatal(err)
	}
	if err := w.codec.Write(&rpc.Message{ID: rpc.IntID(w.id), Method: method, Params: b, Result: nil, Error: nil}); err != nil {
		w.t.Fatal(err)
	}
}

// wait は、最後に送った要求の返事まで読む。
func (w *rawClient) wait() {
	w.t.Helper()
	for {
		m, err := w.codec.Read()
		if err != nil {
			w.t.Fatal(err)
		}
		if m.IsResponse() && m.ID.String() == rpc.IntID(w.id).String() {
			if m.Error != nil {
				w.t.Fatal(m.Error)
			}
			return
		}
	}
}
