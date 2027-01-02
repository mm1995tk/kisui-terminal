package cli_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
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

	"github.com/creack/pty"
	"golang.org/x/sys/unix"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// These tests run shj on a PTY that is a pane of kisui-terminal: the terminal is
// hidden behind the App while shj waits for it.

// asked is a shj that waits for the App: what it asked for, and the connection.
type asked struct {
	rq core.AppRequest
	c  net.Conn
}

func (a asked) end(t *testing.T, code int, reason string) {
	t.Helper()
	b, _ := json.Marshal(core.AppResult{Exit: code, Error: reason})
	if _, err := a.c.Write(append(b, '\n')); err != nil {
		t.Error(err)
	}
	a.c.Close()
}

// hidden is a terminal of kisui-terminal whose "kisui serve" says yes to every
// AppRequest.
type hidden struct {
	t         *testing.T
	ptmx, tty *os.File
	was       unix.Termios // before anything ran
	cmd       *exec.Cmd
	asks      chan asked

	mu  sync.Mutex
	out bytes.Buffer
}

// startHidden runs argv in the folder dir, with env too, on a terminal of its own.
func startHidden(t *testing.T, dir string, env []string, argv ...string) *hidden {
	t.Helper()
	run, err := os.MkdirTemp("/tmp", "shj") // the path of a socket has to be short
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(run) })
	t.Setenv("XDG_RUNTIME_DIR", run)
	path, err := core.ServePrimarySocketPath(buildinfo.Suffix())
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ptmx.Close(); tty.Close() })
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), asShj+"=1", core.EnvGUIPrimary+"=t1", "TMUX=", "STY=", "ZELLIJ=", "HERDR_ENV=")
	if dir := flag.Lookup("test.gocoverdir"); dir != nil {
		cmd.Env = append(cmd.Env, "GOCOVERDIR="+dir.Value.String()) // where go test -cover collects what ran
	}
	cmd.Env = append(cmd.Env, env...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	attr := syscall.SysProcAttr{Setsid: true, Setctty: true}
	cmd.SysProcAttr = &attr
	made := hidden{
		t: t, ptmx: ptmx, tty: tty, was: unix.Termios{}, cmd: cmd, asks: make(chan asked, 4),
		mu: sync.Mutex{}, out: bytes.Buffer{},
	}
	h := &made
	h.was = h.modes()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			b, _ := bufio.NewReader(c).ReadBytes('\n')
			var rq core.AppRequest
			_ = json.Unmarshal(b, &rq)
			_, _ = c.Write([]byte(`{"ok":true}` + "\n"))
			h.asks <- asked{rq: rq, c: c}
		}
	}()
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := ptmx.Read(buf)
			h.mu.Lock()
			h.out.Write(buf[:n])
			h.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	return h
}

// modes asks the master side: macOS takes the other one away when the session ends.
func (h *hidden) modes() unix.Termios {
	h.t.Helper()
	m, err := unix.IoctlGetTermios(int(h.ptmx.Fd()), getTermios)
	if err != nil {
		h.t.Fatal(err)
	}
	return *m
}

func (h *hidden) output() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.out.String()
}

func (h *hidden) until(what string, f func() bool) {
	h.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !f(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(deadline) {
			h.t.Fatalf("timeout: %s; the terminal has %q", what, h.output())
		}
	}
}

func (h *hidden) echoes() bool { return h.modes().Lflag&unix.ECHO != 0 }

// waiting is the shj once it waits for the App with a quiet terminal.
func (h *hidden) waiting() (a asked) {
	h.t.Helper()
	select {
	case a = <-h.asks:
		h.until("the terminal is quiet", func() bool { return !h.echoes() })
	case <-time.After(10 * time.Second):
		h.t.Fatalf("no request; the terminal has %q", h.output())
	}
	return a
}

// ended waits for the end of the program and returns its exit code. The
// terminal must be as it was.
func (h *hidden) ended() int {
	h.t.Helper()
	timer := time.AfterFunc(10*time.Second, func() { _ = h.cmd.Process.Kill() })
	defer timer.Stop()
	if err := h.cmd.Wait(); err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			h.t.Fatal(err)
		}
	}
	if now := h.modes(); now != h.was {
		h.t.Errorf("the terminal is left as %+v, was %+v", now, h.was)
	}
	return h.cmd.ProcessState.ExitCode()
}

func (h *hidden) key(s string) {
	h.t.Helper()
	if _, err := h.ptmx.WriteString(s); err != nil {
		h.t.Fatal(err)
	}
}

func testBinary(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

func TestWaitForApp(t *testing.T) {
	for _, tc := range []struct {
		what string
		end  func(asked)
		code int
		out  string
	}{
		{what: "closed", end: func(a asked) { a.end(t, 0, "") }, code: 0, out: ""},
		{what: "failed", end: func(a asked) { a.end(t, 3, "why it failed") }, code: 3, out: "why it failed"},
		{what: "killed", end: func(a asked) { a.end(t, -1, "") }, code: 1, out: ""},
		{what: "lost", end: func(a asked) { a.c.Close() }, code: 1, out: "kisui"},
	} {
		t.Run(tc.what, func(t *testing.T) {
			h := startHidden(t, t.TempDir(), nil, testBinary(t), "a.txt")
			a := h.waiting()
			if a.rq.TermID != "t1" || !slices.Equal(a.rq.Args, []string{"a.txt"}) {
				t.Errorf("the request: %+v", a.rq)
			}
			h.key("typed\n")
			h.until("the keys reach the terminal", func() bool {
				n, err := unix.IoctlGetInt(int(h.tty.Fd()), unreadInput)
				return err == nil && n > 0
			})
			tc.end(a)
			if code := h.ended(); code != tc.code {
				t.Errorf("exit code %d, want %d", code, tc.code)
			}
			h.until("the reason", func() bool { return strings.Contains(h.output(), tc.out) })
			if strings.Contains(h.output(), "typed") {
				t.Errorf("a key was echoed: %q", h.output())
			}
		})
	}
}

// A signal that ends the waiting shj leaves the terminal as it was, and ends
// the connection, which ends the App.
func TestWaitForAppSignals(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
		t.Run(sig.String(), func(t *testing.T) {
			h := startHidden(t, t.TempDir(), nil, testBinary(t), "a.txt")
			a := h.waiting()
			if err := h.cmd.Process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			if code := h.ended(); code != 128+int(sig) {
				t.Errorf("exit code %d; the terminal has %q", code, h.output())
			}
			_ = a.c.SetReadDeadline(time.Now().Add(10 * time.Second))
			if _, err := a.c.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
				t.Errorf("the connection: %v", err)
			}
		})
	}
}

// Ctrl+C under a program that ends by itself after it: no shell puts the
// terminal back then. A parent that ignores Ctrl+C has it ignored in shj too.
func TestWaitForAppInterruptedUnderProgram(t *testing.T) {
	h := startHidden(t, t.TempDir(), nil, "/bin/sh", "-c", `trap : INT; "$0" a.txt; echo "code $?"; exit 1`, testBinary(t))
	h.waiting()
	h.key("\x03")
	if code := h.ended(); code != 1 {
		t.Errorf("exit code %d", code)
	}
	h.until("the exit code of shj", func() bool { return strings.Contains(h.output(), "code 130") })

	h = startHidden(t, t.TempDir(), nil, "/bin/sh", "-c", `trap '' INT; "$0" a.txt; exit $?`, testBinary(t))
	a := h.waiting()
	h.key("\x03")
	time.Sleep(50 * time.Millisecond)
	a.end(t, 4, "")
	if code := h.ended(); code != 4 {
		t.Errorf("exit code with Ctrl+C ignored: %d", code)
	}
}

// Ctrl+Z does not bring the shell back behind the App.
func TestWaitForAppCtrlZ(t *testing.T) {
	h := startHidden(t, t.TempDir(), nil, "/bin/sh", "-c", `set -m; "$0" a.txt; echo "code $?"`, testBinary(t))
	a := h.waiting()
	h.key("\x1a")
	time.Sleep(50 * time.Millisecond)
	a.end(t, 5, "")
	h.until("the exit code of shj", func() bool { return strings.Contains(h.output(), "code ") })
	if !strings.Contains(h.output(), "code 5") {
		t.Errorf("the terminal has %q", h.output())
	}
	h.ended()
}

// When shj was stopped by other means, and the shell has put the terminal back,
// the terminal is quiet again once shj goes on.
func TestWaitForAppStopped(t *testing.T) {
	h := startHidden(t, t.TempDir(), nil, testBinary(t), "a.txt")
	a := h.waiting()
	var ws syscall.WaitStatus
	if err := h.cmd.Process.Signal(syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	if _, err := syscall.Wait4(h.cmd.Process.Pid, &ws, syscall.WUNTRACED, nil); err != nil || !ws.Stopped() {
		t.Fatalf("SIGSTOP: %v, %v", ws, err)
	}
	if err := unix.IoctlSetTermios(int(h.tty.Fd()), setTermiosFlush, &h.was); err != nil {
		t.Fatal(err)
	}
	if err := h.cmd.Process.Signal(syscall.SIGCONT); err != nil {
		t.Fatal(err)
	}
	h.until("the terminal is quiet again", func() bool { return !h.echoes() })
	a.end(t, 0, "")
	if code := h.ended(); code != 0 {
		t.Errorf("exit code %d", code)
	}
}

// EDITOR=shj git commit: git takes the message when the editor ends with 0, and
// gives up when it fails or Ctrl+C is pressed.
func TestWaitForAppAsGitEditor(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	for _, tc := range []struct {
		what    string
		end     func(h *hidden, a asked)
		commits bool
	}{
		{what: "closed", end: func(h *hidden, a asked) { a.end(t, 0, "") }, commits: true},
		{what: "failed", end: func(h *hidden, a asked) { a.end(t, 3, "") }, commits: false},
		{what: "interrupted", end: func(h *hidden, a asked) { h.key("\x03") }, commits: false},
	} {
		t.Run(tc.what, func(t *testing.T) {
			dir := t.TempDir()
			env := []string{
				"GIT_EDITOR=" + testBinary(t), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
				"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com",
			}
			run := func(args ...string) (string, error) {
				cmd := exec.Command(git, args...)
				cmd.Dir, cmd.Env = dir, append(os.Environ(), env...)
				b, err := cmd.CombinedOutput()
				return string(b), err
			}
			if out, err := run("init", "-q"); err != nil {
				t.Fatal(out)
			}
			h := startHidden(t, dir, env, git, "commit", "--allow-empty")
			a := h.waiting()
			file := a.rq.Args[0]
			if !filepath.IsAbs(file) {
				file = filepath.Join(a.rq.Cwd, file)
			}
			if err := os.WriteFile(file, []byte("the message\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			tc.end(h, a)
			code := h.ended()
			log, err := run("log", "--format=%s")
			if committed := err == nil && log == "the message\n"; committed != tc.commits || (code == 0) != tc.commits {
				t.Errorf("exit code %d, log %q; the terminal has %q", code, log, h.output())
			}
		})
	}
}
