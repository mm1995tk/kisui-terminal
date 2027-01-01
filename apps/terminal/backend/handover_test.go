package backend

import (
	"os"
	"syscall"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/terminal/backend/pty"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// 引き継いだシェル（子でない）が終わったら、もう合図を送らない（pid が使い回されても別のプロセスに届かない）。
func TestAdoptedShellExitForgetsProcess(t *testing.T) {
	h := newHost(t)
	sess, err := pty.Start(pty.Options{Shell: "/bin/sh", Args: []string{"-c", "read x"}, Dir: "", Env: nil, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	go sess.Cmd().Wait() // 刈り取るのは前の serve（ここではテスト）
	x, err := h.mgr.Adopt("t99", handedOver(sess.File(), sess.Pid()))
	if err != nil {
		t.Fatal(err)
	}
	h.mu.Lock()
	h.terms["t99"] = x
	x.Handover.Resume()
	h.mu.Unlock()
	tm, err := h.mgr.get("t99")
	if err != nil {
		t.Fatal(err)
	}
	if _, p := tm.proc(); p == nil {
		t.Fatal("the adopted shell has no process")
	}
	h.typeIn(t, "t99", "\n")
	waitFor(t, "exit", func() bool {
		_, proc := tm.proc()
		return !tm.isAlive() && proc == nil && h.exited("t99")
	})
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
