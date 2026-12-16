package web

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// local is the target that means this machine (the window's LOCAL).
const local = "@local"

// exitKisuiMissing is the exit code of the remote command when kisui is not
// there (the window's EXIT_KISUI_MISSING).
const exitKisuiMissing = 97

// request is one message of the browser: an operation of the window's
// ShellApi, answered with the same rid.
type request struct {
	RID    int    `json:"rid"`
	Op     string `json:"op"`
	ID     string `json:"id,omitempty"`
	Target string `json:"target,omitempty"`
	Text   string `json:"text,omitempty"`
}

type reply struct {
	RID    int    `json:"rid"`
	Result any    `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

// event is a message the browser did not ask for: a line of a connection, or
// its end.
type event struct {
	Ev     string `json:"ev"`
	ID     string `json:"id"`
	Line   string `json:"line,omitempty"`
	Code   *int   `json:"code,omitempty"`
	Stderr string `json:"stderr,omitempty"`
}

// session is one browser page: the connections ("kisui attach" processes) it
// opened. They end with the page.
type session struct {
	opt Options
	ws  *websocket.Conn

	wmu sync.Mutex // one writer at a time

	mu    sync.Mutex
	conns map[string]*conn
}

type conn struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
}

func newSession(opt Options, ws *websocket.Conn) *session {
	return &session{opt: opt, ws: ws, conns: map[string]*conn{}}
}

func (s *session) send(ctx context.Context, v any) {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	_ = wsjson.Write(ctx, s.ws, v)
}

func (s *session) run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer s.closeAll()
	for {
		var rq request
		if err := wsjson.Read(ctx, s.ws, &rq); err != nil {
			return err
		}
		res, err := s.handle(ctx, rq)
		rp := reply{RID: rq.RID, Result: res}
		if err != nil {
			rp.Error = err.Error()
		}
		s.send(ctx, rp)
	}
}

func (s *session) handle(ctx context.Context, rq request) (any, error) {
	switch rq.Op {
	case "listSshHosts":
		return sshHosts(), nil
	case "configGui":
		return guiConfig(s.opt.Suffix), nil
	case "connect":
		return nil, s.connect(ctx, rq.ID, rq.Target)
	case "send":
		return nil, s.write(rq.ID, rq.Text)
	case "disconnect":
		s.disconnect(rq.ID)
		return nil, nil
	}
	return nil, fmt.Errorf("not available in the browser version yet: %s", rq.Op)
}

// validHost is a target that is safe as an argument of ssh: not an option,
// no spaces or control characters (the shell's valid_host).
func validHost(h string) bool {
	if h == "" || len(h) > 255 || strings.HasPrefix(h, "-") {
		return false
	}
	for _, r := range h {
		if r <= ' ' || r == 0x7f {
			return false
		}
	}
	return true
}

// command is how to start "kisui attach" for target: this kisui for local,
// the machine's command of the settings with the remote kisui after it, or
// ssh.
func (s *session) command(ctx context.Context, target string) (*exec.Cmd, error) {
	if target == local {
		return exec.CommandContext(ctx, s.opt.Kisui, "attach"), nil
	}
	if !validHost(target) {
		return nil, fmt.Errorf("not a machine: %q", target)
	}
	remote := fmt.Sprintf("command -v kisui >/dev/null 2>&1 || exit %d; exec kisui attach", exitKisuiMissing)
	for _, m := range guiConfig(s.opt.Suffix).Machines {
		if m.SSH == target && len(m.Command) > 0 {
			args := append(append([]string{}, m.Command[1:]...), "sh", "-c", remote)
			return exec.CommandContext(ctx, m.Command[0], args...), nil
		}
	}
	// No askpass yet: a machine that asks for a password fails at once.
	return exec.CommandContext(ctx, "ssh", "-T", "-o", "BatchMode=yes", target, "--", "sh -c '"+remote+"'"), nil
}

func (s *session) connect(ctx context.Context, id, target string) error {
	if id == "" {
		return errors.New("no id")
	}
	s.mu.Lock()
	_, dup := s.conns[id]
	s.mu.Unlock()
	if dup {
		return fmt.Errorf("already connected: %s", id)
	}
	cmd, err := s.command(ctx, target)
	if err != nil {
		return err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	tail := &tailBuffer{}
	cmd.Stderr = tail
	if err := cmd.Start(); err != nil {
		return err
	}
	s.mu.Lock()
	s.conns[id] = &conn{cmd: cmd, stdin: stdin}
	s.mu.Unlock()
	go func() {
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 64<<10), 64<<20)
		for sc.Scan() {
			s.send(ctx, event{Ev: "line", ID: id, Line: sc.Text()})
		}
		werr := cmd.Wait()
		var code *int
		if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
			c := cmd.ProcessState.ExitCode()
			code = &c
		}
		_ = werr
		s.mu.Lock()
		delete(s.conns, id)
		s.mu.Unlock()
		s.send(ctx, event{Ev: "closed", ID: id, Code: code, Stderr: tail.String()})
	}()
	return nil
}

func (s *session) write(id, text string) error {
	s.mu.Lock()
	c := s.conns[id]
	s.mu.Unlock()
	if c == nil {
		return fmt.Errorf("not connected: %s", id)
	}
	_, err := io.WriteString(c.stdin, text+"\n")
	return err
}

func (s *session) disconnect(id string) {
	s.mu.Lock()
	c := s.conns[id]
	s.mu.Unlock()
	if c != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
}

func (s *session) closeAll() {
	s.mu.Lock()
	cs := make([]*conn, 0, len(s.conns))
	for _, c := range s.conns {
		cs = append(cs, c)
	}
	s.mu.Unlock()
	for _, c := range cs {
		if c.cmd.Process != nil {
			_ = c.cmd.Process.Kill()
		}
	}
}

// tailBuffer keeps the last lines of a standard error (the reason a
// connection failed).
type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > 4096 {
		t.buf = t.buf[len(t.buf)-4096:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	lines := strings.Split(strings.TrimSpace(string(t.buf)), "\n")
	if len(lines) > 8 {
		lines = lines[len(lines)-8:]
	}
	return strings.Join(lines, "\n")
}
