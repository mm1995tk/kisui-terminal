package server_test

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

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/handover"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
	"github.com/mm1995tk/kisui-terminal/app/core/settings"
)

// 本体（app/core/server）のテストが使う、偽のターミナル（apphost.Terminals）。
//
// ペインで頼まれたプログラムを、端末（PTY）ではなく、ソケットの対につないで本当に動かす。画面の状態・流量・大きさは無く、
// 出力はそのまま Window に送る。本物のターミナルの動きと、つないだ動きは、ここでは確かめない。
//
// 端末は 1 行ずつ渡すが、ここでは、シェルが次の行まで先に読むことがある。始めたプログラムに入力を送るテストは、
// プログラムが動き出してから送る。
//
// 端末が無いと分からない、今のフォルダと、前面で動いているプログラムは、打たれた行（cd と sleep）から決める。

// fakeTerminals は、差し込む偽のターミナル。
func fakeTerminals() *apphost.TerminalSpec {
	return &apphost.TerminalSpec{
		New:     func(h apphost.TerminalHost) apphost.Terminals { return newFakeTerms(h) },
		Prepare: func() {},
	}
}

func newFakeTerms(h apphost.TerminalHost) *fakeTerms {
	return &fakeTerms{host: h, readers: sync.WaitGroup{}, mu: sync.Mutex{}, list: map[string]*fakeTerm{}}
}

type fakeTerms struct {
	host    apphost.TerminalHost
	readers sync.WaitGroup

	mu   sync.Mutex
	list map[string]*fakeTerm // 捨てていないもの
}

// add は、t を覚えて、本体に見せる形にする。
func (f *fakeTerms) add(t *fakeTerm) *apphost.Program {
	t.prog = &apphost.Program{
		State: t.State, ReadFolder: t.ReadCwd, End: t.End, Discard: t.discard,
		Screen:   &apphost.Screen{Read: t.ReadScreen, Size: t.size},
		Input:    &apphost.Input{Text: t.SendText, Keys: t.SendKeys},
		Restart:  &apphost.Restart{Start: t.Restart},
		Handover: &apphost.Handover{Freeze: t.Freeze, Collect: t.Collect, Resume: t.Resume, Release: t.Release, Reap: t.Reap},
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.list[t.id] = t
	return t.prog
}

func (f *fakeTerms) get(id string) *fakeTerm {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.list[id]
}

// fake は、ペイン id の中の偽のターミナル。ペインが無い（閉じて、中のものを捨てた）なら nil。
func (s *testServer) fake(id string) *fakeTerm { return s.terms.get(id) }

type fakeState struct {
	Alive      bool
	PID        int
	Cwd        string
	Cols, Rows int
}

// fakeTerm は、偽のターミナル 1 つ。
type fakeTerm struct {
	id string
	of *fakeTerms

	mu     sync.Mutex
	prog   *apphost.Program
	st     fakeState
	opts   apphost.TerminalOptions // 始め方（引き継いだものなら空）
	tty    *os.File                // プログラムの入力と出力につないだソケット
	busy   bool
	hidden bool          // 今のフォルダを読めない（hideCwd）
	keys   []string      // SendKeys で押されたキー
	screen []byte        // これまでの出力（改行は、端末が書くとおり \r\n）
	cmd    *exec.Cmd     // この serve が始めたプログラム（引き継いだものなら nil）
	ended  chan struct{} // read が終わると閉じる
	pause  handover.Pauser
}

func (f *fakeTerms) Start(id string, o apphost.TerminalOptions) (*apphost.Program, error) {
	t := &fakeTerm{
		id: id, of: f, mu: sync.Mutex{},
		prog: nil, st: fakeState{Alive: false, PID: 0, Cwd: "", Cols: 0, Rows: 0},
		opts: o, tty: nil, busy: false, hidden: false, keys: nil, screen: nil, cmd: nil, ended: nil, pause: handover.Pauser{},
	}
	p := f.add(t)
	if _, err := t.Restart(o); err != nil {
		return nil, err
	}
	return p, nil
}

func (f *fakeTerms) Adopt(id string, h apphost.TerminalHandover) (*apphost.Program, error) {
	return f.add(&fakeTerm{
		id: id, of: f, mu: sync.Mutex{}, prog: nil, st: fakeState{Alive: h.Alive, PID: h.PID, Cwd: h.Cwd, Cols: h.Cols, Rows: h.Rows},
		opts: apphost.TerminalOptions{Shell: "", Argv: nil, Dir: "", Env: nil, Tools: apphost.PaneTools{ShjDir: "", KisuiExe: ""}, Cols: 0, Rows: 0},
		tty:  h.PTY, busy: false, hidden: false, keys: nil, screen: h.Ring, cmd: nil, ended: nil, pause: handover.Pauser{},
	}), nil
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
	t := f.get(p.TermID)
	if t == nil {
		return nil, apphost.Errorf(apphost.CodeNotFound, "no such terminal: %s", p.TermID)
	}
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

// AskedShell は、無いファイルを断る。
func (f *fakeTerms) AskedShell(asked string) (string, error) {
	path, err := settings.ShellPath(asked)
	if asked != "" && err != nil {
		e := apphost.Errorf(apphost.CodeInvalidParams, "%s: %v", path, err)
		e.Data = json.RawMessage(`{"reason":"shell"}`)
		return "", e
	}
	return f.RememberedShell(asked), nil
}

// RememberedShell は、使えるファイルなら v、無ければ、設定のシェル（それも無ければ /bin/sh）。
func (f *fakeTerms) RememberedShell(v string) string {
	for _, sh := range []string{v, f.host.ConfiguredShell()} {
		if path, err := settings.ShellPath(sh); err == nil {
			return path
		}
	}
	return "/bin/sh"
}

func (f *fakeTerms) Ack(json.RawMessage) {}
func (f *fakeTerms) Wait()               { f.readers.Wait() }

func (t *fakeTerm) State() apphost.State {
	t.mu.Lock()
	defer t.mu.Unlock()
	loses := apphost.LosesNothing
	if t.busy {
		loses = apphost.LosesRunning
	}
	return apphost.State{Alive: t.st.Alive, PID: t.st.PID, Title: "", Folder: t.st.Cwd, Loses: loses}
}

func (t *fakeTerm) size() (cols, rows int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.st.Cols, t.st.Rows
}

func (t *fakeTerm) ReadCwd() (cwd string, now bool) {
	cwd = t.State().Folder
	t.mu.Lock()
	defer t.mu.Unlock()
	return cwd, !t.hidden
}

// hideCwd は、これから先、今のフォルダを読めないことにする。
func (t *fakeTerm) hideCwd() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.hidden = true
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

func (t *fakeTerm) discard() {
	t.of.mu.Lock()
	if t.of.list[t.id] == t {
		delete(t.of.list, t.id)
	}
	t.of.mu.Unlock()
	t.End()
}

// Restart は、プログラムを新しいセッションで始める（ペインの中のプログラムかを、本体がセッションで見分けるため）。
func (t *fakeTerm) Restart(o apphost.TerminalOptions) (apphost.State, error) {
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
		o.Shell = "/bin/sh"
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
	t.st = fakeState{Alive: true, PID: cmd.Process.Pid, Cwd: workspace.NormalizePath(o.Dir), Cols: o.Cols, Rows: o.Rows}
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
	t.of.host.Exited(t.id, t.prog, exit)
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
	h := apphost.TerminalHandover{Alive: t.st.Alive, PID: t.st.PID, Cwd: t.st.Cwd, Title: "", Cols: t.st.Cols, Rows: t.st.Rows, PTY: nil, RingStart: 0, Ring: t.screen, Sent: 0, Acked: 0, Screen: nil}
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

// running は、t の中で、プログラムが動いているか。
func running(t *fakeTerm) bool { return t.State().Loses == apphost.LosesRunning }
