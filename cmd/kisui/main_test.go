package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/server/servertest"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// These tests run "kisui serve" with the real Apps in it. This is the only
// package that may know both sides: core/server tests itself with a fake
// terminal, and apps/terminal tests itself without the server.

// TestMain makes the test binary the kisui command when it is started as one.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-test.") {
		main()
		return
	}
	os.Exit(m.Run())
}

// startServe runs "kisui serve" in folders of its own and returns its socket.
func startServe(t *testing.T) (sock string, serve *exec.Cmd) {
	t.Helper()
	// The path of a Unix socket has to be short.
	dir, err := os.MkdirTemp("", "kisui")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	for name, sub := range map[string]string{
		"HOME": "home", "XDG_RUNTIME_DIR": "run", "XDG_CONFIG_HOME": "config", "XDG_CACHE_HOME": "cache", "XDG_STATE_HOME": "state",
	} {
		path := filepath.Join(dir, sub)
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv(name, path)
	}
	t.Setenv("SHELL", "/bin/sh")
	if sock, err = ctl.ServeSocketPath(buildinfo.Suffix()); err != nil {
		t.Fatal(err)
	}
	serve = exec.Command(executable(t), "serve")
	serve.Stderr = os.Stderr
	if err := serve.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { _ = serve.Wait(); close(ended) }()
	t.Cleanup(func() { _ = serve.Process.Signal(syscall.SIGTERM); <-ended })
	// The file of the socket is there a moment before the serve listens on it.
	servertest.WaitFor(t, "the serve to listen", func() bool {
		c, err := net.Dial("unix", sock)
		if err == nil {
			_ = c.Close()
		}
		return err == nil
	})
	return sock, serve
}

func executable(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

// window is the Window: a connection and the terminal it looks at.
type window struct {
	conn  *servertest.Conn
	notes *servertest.Notes
	term  string
}

func (w window) call(t *testing.T, method string, params map[string]any, result any) {
	t.Helper()
	if err := w.conn.Call(context.Background(), method, params, result); err != nil {
		t.Fatalf("%s: %v", method, err)
	}
}

func (w window) typeIn(t *testing.T, text string) {
	t.Helper()
	w.call(t, "term.input", map[string]any{"termId": w.term, "data": base64.StdEncoding.EncodeToString([]byte(text))}, nil)
}

// output is what the terminal has written since the window connected.
func (w window) output(t *testing.T) string {
	t.Helper()
	var out strings.Builder
	for _, raw := range w.notes.All("term.output") {
		var p struct {
			TermID string `json:"termId"`
			Data   []byte `json:"data"`
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			t.Fatal(err)
		}
		if p.TermID == w.term {
			out.Write(p.Data)
		}
	}
	return out.String()
}

func (w window) waitOutput(t *testing.T, want string) {
	t.Helper()
	servertest.WaitFor(t, want, func() bool { return strings.Contains(w.output(t), want) })
}

// attached is the reply of term.attach.
type attached struct {
	Seq      int64  `json:"seq"`
	Snapshot []byte `json:"snapshot"`
	Cols     int    `json:"cols"`
	Rows     int    `json:"rows"`
}

func (w window) attach(t *testing.T) (a attached) {
	t.Helper()
	w.call(t, "term.attach", map[string]any{"termId": w.term}, &a)
	return a
}

func open(t *testing.T, sock string) window {
	t.Helper()
	w := window{conn: nil, notes: nil, term: ""}
	w.conn, w.notes = servertest.Connect(t, sock)
	var r struct {
		TermID string `json:"termId"`
	}
	w.call(t, "workspace.create", map[string]any{}, &r)
	w.term = r.TermID
	return w
}

// The Window drives a shell on a real PTY through the serve.
func TestServeRunsRealTerminal(t *testing.T) {
	sock, _ := startServe(t)
	w := open(t, sock)
	w.call(t, "term.resize", map[string]any{"termId": w.term, "cols": 100, "rows": 30}, nil)
	w.typeIn(t, "echo \"size $(stty size)\"\n")
	w.waitOutput(t, "size 30 100")
	dir := t.TempDir()
	w.call(t, "term.cd", map[string]any{"termId": w.term, "path": dir}, nil)
	w.typeIn(t, "echo \"in $(pwd)\"\n")
	w.waitOutput(t, "in "+dir)
	if a := w.attach(t); a.Cols != 100 || a.Rows != 30 || !bytes.Contains(a.Snapshot, []byte("size 30 100")) {
		t.Errorf("attach: %dx%d %q", a.Cols, a.Rows, a.Snapshot)
	}
}

// After a handover to the next serve, the program of the pane still runs, its
// input and output go through the new serve, and its screen is the same.
func TestHandoverKeepsRealTerminal(t *testing.T) {
	sock, _ := startServe(t)
	w := open(t, sock)
	w.typeIn(t, `stty -echo; printf '\033[?2004h\033[31mRED\033[0m\n'; echo re""ady; while read x; do echo "got:$x"; done`+"\n")
	w.waitOutput(t, "ready\r\n")
	before := w.attach(t)

	var next struct {
		PID int `json:"pid"`
	}
	w.call(t, "server.handover", map[string]any{"executable": executable(t)}, &next)
	t.Cleanup(func() {
		_ = syscall.Kill(next.PID, syscall.SIGTERM)
		// Not by its PID: it is a child of nobody here, and stays a zombie
		// where the init of the container reaps nothing.
		servertest.WaitFor(t, "the end of the new serve", func() bool {
			c, err := net.Dial("unix", sock)
			if err == nil {
				_ = c.Close()
			}
			return err != nil
		})
	})

	w2 := window{conn: nil, notes: nil, term: w.term}
	w2.conn, w2.notes = servertest.Connect(t, sock)
	after := w2.attach(t)
	if before.Seq != after.Seq || !bytes.Equal(before.Snapshot, after.Snapshot) {
		t.Errorf("the screen changed across the handover:\nbefore %d %q\nafter  %d %q", before.Seq, before.Snapshot, after.Seq, after.Snapshot)
	}
	w2.typeIn(t, "two\n")
	w2.waitOutput(t, "got:two")
}
