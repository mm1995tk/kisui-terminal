package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/handover"
)

// 本体（core/server）のテストが使う、偽のターミナル（apphost.Terminals）。
//
// ペインで頼まれたプログラムを、端末（PTY）ではなく、ソケットの対につないで本当に動かす。画面の状態・流量・大きさは無く、
// 出力はそのまま Window に送る。本物のターミナルの動きは apps/terminal が、つないだ動きは cmd/kisui のテストが確かめる。
//
// 端末は 1 行ずつ渡すが、ここでは、シェルが次の行まで先に読むことがある。始めたプログラムに入力を送るテストは、
// プログラムが動き出してから送る。
//
// 端末が無いと分からない、今のフォルダと、前面で動いているプログラムは、打たれた行（cd と sleep）から決める。

// fakeTerminals は、差し込む偽のターミナル。
func fakeTerminals() *apphost.TerminalSpec {
	return &apphost.TerminalSpec{
		New: func(h apphost.TerminalHost) apphost.Terminals {
			return &fakeTerms{host: h, readers: sync.WaitGroup{}}
		},
		Prepare: func() {},
	}
}

type fakeTerms struct {
	host    apphost.TerminalHost
	readers sync.WaitGroup
}

// fakeTerm は、偽のターミナル 1 つ。
type fakeTerm struct {
	id string
	of *fakeTerms

	mu     sync.Mutex
	st     apphost.TerminalState
	opts   apphost.TerminalOptions // 始め方（引き継いだものなら空）
	tty    *os.File                // プログラムの入力と出力につないだソケット
	busy   bool
	keys   []string      // SendKeys で押されたキー
	screen []byte        // これまでの出力（改行は、端末が書くとおり \r\n）
	cmd    *exec.Cmd     // この serve が始めたプログラム（引き継いだものなら nil）
	ended  chan struct{} // read が終わると閉じる
	pause  handover.Pauser
}

func (f *fakeTerms) Start(id string, o apphost.TerminalOptions) (apphost.Terminal, error) {
	t := &fakeTerm{
		id: id, of: f, mu: sync.Mutex{},
		st:   apphost.TerminalState{Alive: false, PID: 0, Cwd: "", Title: "", Cols: 0, Rows: 0},
		opts: o, tty: nil, busy: false, keys: nil, screen: nil, cmd: nil, ended: nil, pause: handover.Pauser{},
	}
	if _, err := t.Restart(o); err != nil {
		return nil, err
	}
	return t, nil
}

func (f *fakeTerms) Adopt(id string, h apphost.TerminalHandover) (apphost.Terminal, error) {
	return &fakeTerm{
		id: id, of: f, mu: sync.Mutex{}, st: h.TerminalState,
		opts: apphost.TerminalOptions{Shell: "", Argv: nil, Dir: "", Env: nil, Tools: apphost.PaneTools{ShjDir: "", KisuiExe: ""}, Cols: 0, Rows: 0},
		tty:  h.PTY, busy: false, keys: nil, screen: h.Ring, cmd: nil, ended: nil, pause: handover.Pauser{},
	}, nil
}

var typedCd = regexp.MustCompile(`^cd '([^']+)'$`)

func (f *fakeTerms) Request(method string, params json.RawMessage) (any, error) {
	var p struct {
		TermID string `json:"termId"`
		Data   string `json:"data"`
		Cols   int    `json:"cols"`
		Rows   int    `json:"rows"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "%v", err)
	}
	x, err := f.host.Terminal(p.TermID)
	if err != nil {
		return nil, err
	}
	t := x.(*fakeTerm)
	switch method {
	case "term.input":
		b, err := base64.StdEncoding.DecodeString(p.Data)
		if err != nil {
			return nil, apphost.Errorf(apphost.CodeInvalidParams, "%v", err)
		}
		return struct{}{}, t.typeIn(string(b))
	case "term.resize":
		t.mu.Lock()
		defer t.mu.Unlock()
		t.st.Cols, t.st.Rows = p.Cols, p.Rows
		return struct{}{}, nil
	case "term.attach":
		t.mu.Lock()
		defer t.mu.Unlock()
		return map[string]any{
			"seq": len(t.screen), "snapshot": base64.StdEncoding.EncodeToString(t.screen), "cols": t.st.Cols, "rows": t.st.Rows,
		}, nil
	}
	return nil, apphost.Errorf(apphost.CodeMethodNotFound, "the fake terminal does not have %s", method)
}

func (f *fakeTerms) Ack(json.RawMessage) {}
func (f *fakeTerms) Wait()               { f.readers.Wait() }

func (t *fakeTerm) State() apphost.TerminalState {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.st
}

func (t *fakeTerm) ReadCwd() (cwd string, now bool) { return t.State().Cwd, true }

func (t *fakeTerm) Busy() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.busy
}

// ReadScreen は、出力の終わりの、画面の行数に lines を足した行。
func (t *fakeTerm) ReadScreen(lines int) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	all := strings.SplitAfter(strings.ReplaceAll(string(t.screen), "\r\n", "\n"), "\n")
	return strings.Join(all[max(0, len(all)-t.st.Rows-lines):], ""), nil
}

// typeIn は、text をプログラムの入力に書く。読まれるまで待つことがあるので、ロックを持たずに書く。
func (t *fakeTerm) typeIn(text string) error {
	t.mu.Lock()
	tty, alive := t.tty, t.st.Alive
	line := strings.TrimSuffix(text, "\n")
	if m := typedCd.FindStringSubmatch(line); m != nil {
		t.st.Cwd = m[1]
	}
	t.busy = t.busy || strings.HasPrefix(line, "sleep ")
	t.mu.Unlock()
	if !alive {
		return apphost.Errorf(apphost.CodeNotFound, "the program of %s has ended", t.id)
	}
	if text == ctrlD {
		return endInput(tty)
	}
	_, err := tty.WriteString(text)
	return err
}

// ctrlD は、端末では入力の終わりになる文字。
const ctrlD = "\x04"

// endInput は、tty につないだプログラムの入力を終わりにする。
func endInput(tty *os.File) error {
	rc, err := tty.SyscallConn()
	if err != nil {
		return err
	}
	var failed error
	if err := rc.Control(func(fd uintptr) { failed = syscall.Shutdown(int(fd), syscall.SHUT_WR) }); err != nil {
		return err
	}
	return failed
}

func (t *fakeTerm) SendText(text string) error { return t.typeIn(text + "\n") }

var errFakeKey = errors.New("the fake terminal does not know the key")

// SendKeys は、押されたキーを覚えるだけ（プログラムには送らない）。
func (t *fakeTerm) SendKeys(keys []string) error {
	if slices.Contains(keys, "hyper+x") {
		return errFakeKey
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.keys = append(t.keys, keys...)
	return nil
}

// pressed は、SendKeys で押されたキー。
func (t *fakeTerm) pressed() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.keys)
}

func (t *fakeTerm) End() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.st.Alive {
		_ = syscall.Kill(-t.st.PID, syscall.SIGKILL)
	}
}

func (t *fakeTerm) Discard() { t.End() }

// Restart は、プログラムを新しいセッションで始める（ペインの中のプログラムかを、本体がセッションで見分けるため）。
func (t *fakeTerm) Restart(o apphost.TerminalOptions) (apphost.TerminalState, error) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		return t.State(), err
	}
	syscall.CloseOnExec(fds[0])
	syscall.CloseOnExec(fds[1])
	_ = syscall.SetNonblock(fds[0], true)
	tty, far := os.NewFile(uintptr(fds[0]), "tty"), os.NewFile(uintptr(fds[1]), "program")
	defer far.Close()
	if o.Shell == "" {
		o.Shell = envShell()
	}
	argv := o.Argv
	if len(argv) == 0 {
		argv = []string{o.Shell}
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir, cmd.Env = o.Dir, append(os.Environ(), o.Env...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = far, far, far
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		tty.Close()
		return t.State(), err
	}
	t.mu.Lock()
	t.st = apphost.TerminalState{Alive: true, PID: cmd.Process.Pid, Cwd: normalizePath(o.Dir), Title: "", Cols: o.Cols, Rows: o.Rows}
	t.opts, t.tty, t.busy, t.cmd = o, tty, false, cmd
	t.mu.Unlock()
	st := t.State()
	t.Resume()
	return st, nil
}

// Resume は、出力を読み始める。
func (t *fakeTerm) Resume() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.tty == nil {
		return // 引き継いだときには、もう終わっていた
	}
	tty, cmd, ended := t.tty, t.cmd, make(chan struct{})
	t.ended = ended
	t.of.readers.Go(func() {
		defer close(ended)
		t.read(tty, cmd)
	})
}

// read は、プログラムが終わるまで、出力を Window に送る。
func (t *fakeTerm) read(tty *os.File, cmd *exec.Cmd) {
	buf := make([]byte, 4096)
	for {
		n, err := tty.Read(buf)
		if n > 0 {
			t.mu.Lock()
			out := bytes.ReplaceAll(buf[:n], []byte("\n"), []byte("\r\n"))
			t.screen = append(t.screen, out...)
			seq := len(t.screen)
			t.mu.Unlock()
			t.of.host.Notify("term.output", map[string]any{"termId": t.id, "seq": seq, "data": base64.StdEncoding.EncodeToString(out)})
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			t.pause.Park()
			continue
		}
		if err != nil {
			break
		}
	}
	exit := map[string]any{"termId": t.id}
	if cmd != nil {
		_ = cmd.Wait()
		exit["code"] = cmd.ProcessState.ExitCode()
	}
	tty.Close()
	t.mu.Lock()
	t.st.Alive, t.busy = false, false
	t.mu.Unlock()
	t.of.host.Exited(t.id, t, exit)
}

func (t *fakeTerm) Freeze(undo func(func())) error {
	t.mu.Lock()
	tty, ended, alive := t.tty, t.ended, t.st.Alive
	t.mu.Unlock()
	if !alive {
		return nil
	}
	parked, release := t.pause.Request(func() { _ = tty.SetReadDeadline(time.Time{}) })
	undo(release)
	if err := tty.SetReadDeadline(handover.PastDeadline); err != nil {
		return err
	}
	if !handover.WaitParked(parked, ended) {
		return errors.New("the fake terminal did not pause")
	}
	return nil
}

func (t *fakeTerm) Collect() apphost.TerminalHandover {
	t.mu.Lock()
	defer t.mu.Unlock()
	h := apphost.TerminalHandover{TerminalState: t.st, PTY: nil, RingStart: 0, Ring: t.screen, Sent: 0, Acked: 0, Screen: nil}
	if h.Alive {
		h.PTY = t.tty
	}
	return h
}

func (t *fakeTerm) Release() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.tty != nil {
		t.tty.Close()
	}
}

func (t *fakeTerm) Reap() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if cmd := t.cmd; cmd != nil && t.st.Alive {
		go func() { _ = cmd.Wait() }()
	}
}
