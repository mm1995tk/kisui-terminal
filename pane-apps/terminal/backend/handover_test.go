package backend_test

import (
	"os"
	"syscall"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/pty"
)

// 引き継いだシェル（子でない）が終わると、終了コードの無い term.exit を出して、終わったターミナルになる。
func TestAdoptedShellExits(t *testing.T) {
	h := newHost(t)
	sess, err := pty.Start(pty.Options{Shell: "/bin/sh", Args: []string{"-c", "read x"}, Dir: "", Env: nil, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	go sess.Cmd().Wait() // 刈り取るのは前の serve（ここではテスト）
	x := h.adopt(t, "t99", handedOver(sess.File(), sess.Pid()))
	if st := x.State(); !st.Alive || st.PID != sess.Pid() {
		t.Fatalf("the adopted shell: %+v", st)
	}
	h.typeIn(t, "t99", "\n")
	waitFor(t, "exit", func() bool { return h.exited("t99") })
	if x.State().Alive {
		t.Error("the ended shell is alive")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if code, ok := h.exits["t99"]["code"]; ok {
		t.Errorf("exit code %v of a shell that is not a child", code)
	}
}

func handedOver(ptmx *os.File, pid int) apphost.TerminalHandover {
	return apphost.TerminalHandover{
		Alive: true, PID: pid, Cwd: "/", Title: "", Cols: 80, Rows: 24,
		PTY:       ptmx,
		RingStart: 0,
		Ring:      nil,
		Sent:      0,
		Acked:     0,
		Screen:    nil,
	}
}

// 使えない状態を渡されたら断り、受け取った PTY は閉じる。
func TestAdoptRefusesBadState(t *testing.T) {
	h := newHost(t)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	bad := handedOver(r, 1)
	bad.Cols = 0
	if x, err := h.mgr.Adopt("t1", bad); err == nil || x != nil {
		t.Errorf("Adopt = %v, %v", x, err)
	}
	if err := r.Close(); err == nil {
		t.Error("the PTY is still open")
	}
	noPTY := handedOver(nil, syscall.Getpid())
	if _, err := h.mgr.Adopt("t1", noPTY); err == nil {
		t.Error("a running terminal without its PTY was taken")
	}
}
