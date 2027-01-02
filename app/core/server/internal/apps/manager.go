// Package apps は、App（ターミナルのほかに、ペインの中で動くプログラム。種類は "app"）のプロセスを動かす。設計は
// docs/design/gui-protocol.md の「App のペイン」。
//
// App は、この serve と同じ kisui の実行ファイルの別のプロセス（`kisui app <名前> <パス>`）で動かす。App が落ちてもターミナルは
// 残り、serve を新しい版に替えても App は動き続ける。serve が知るのは App の名前だけで、App と Window の間を流れる
// JSON（1 行 1 件）の中身は読まない。
//
// App 1 つにつき、標準入力と標準出力を兼ねる socketpair を 1 組使い（app.go の App が、こちらの端の読み書きを持つ）、
// 引き継ぎではその fd を渡す（handover.go）。
//
// kisui serve の状態（app/core/server）は知らない。要るものは Deps で受け取る。
package apps

import (
	"bytes"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/ctl"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/install"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// Deps は、Manager が使うものの全部。
type Deps struct {
	Log *slog.Logger
	// Names は、始めてよい App の名前（server.Options.Apps）
	Names []string
	Panes Panes
	// Notify は、いまの Window に通知を送る。送れたら true
	Notify func(method string, params any) bool
	// WhileServing は、次の serve に引き継いでいなければ、引き継ぎを待たせて f を動かす。引き継ぎの途中なら、終わるまで待つ
	WhileServing func(f func())
}

// Panes は、App のペインの表（workspace.Manager）。
type Panes interface {
	ExtraOf(wsID, id string) (workspace.Extra, bool)
	CloseExtra(wsID, id string)
	Relaunch(wsID, id string, launch workspace.AppLaunch)
	Snapshot() ([]*workspace.Info, string)
}

// Viewer は、App を見ている Window の接続。同じ接続かは == で比べる。
type Viewer interface {
	Notify(method string, params any) error
}

// Manager は、動いている App を、ペインの id で持つ。
type Manager struct {
	deps Deps
	mu   sync.Mutex
	m    map[string]*App
	// fields は、ほかの App の画面に置いた欄（ペインではない。Field）の App を、Window の決めた id で持つ。欄を出した接続が切れるか、
	// Window が見るのをやめたら終わらせる。引き継ぎでも渡さず、Window が始め直す（字は Window が持っている）
	fields map[string]*App
	ending map[*App]struct{} // ペインを閉じて、終わるのを待っている App
	// leaving は、自分で終わって、まだペインの後片付け（app.finish）が済んでいない App。引き継ぎは、済むまで待つ
	leaving map[*App]struct{}
	// left は、始め直すことを頼んで終わった App（apphost.AppAgainLine）が残したもの。次にそのペインの App を始めるときに渡す。ペインの id で持つ
	left   map[string][]byte
	runs   map[string]*Run // App のペインが無くなるのを待っているプログラム（run.go）。ペインの id で持つ
	closed bool            // shutdown が始まった。以後は始めない
}

// New は Manager を作る。まだ何も始めない。
func New(deps Deps) *Manager {
	return &Manager{deps: deps, mu: sync.Mutex{}, m: map[string]*App{}, fields: map[string]*App{}, ending: map[*App]struct{}{}, leaving: map[*App]struct{}{}, left: map[string][]byte{}, runs: map[string]*Run{}, closed: false}
}

// Open は、ペイン e の App を（動いていなければ始めて）返す。
func (m *Manager) Open(wsID string, e workspace.Extra) (*App, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, rpc.Errorf(rpc.CodeBusy, "server is shutting down")
	}
	if a := m.m[e.ID]; a != nil {
		return a, nil
	}
	if !slices.Contains(m.deps.Names, e.App) {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such app: %s", e.App)
	}
	a, err := m.start(wsID, e)
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "start %s: %v", e.App, err)
	}
	m.m[e.ID] = a
	a.run()
	return a, nil
}

// Get は、ペインか欄 id の動いている App。無ければ nil。
func (m *Manager) Get(id string) *App {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a := m.m[id]; a != nil {
		return a
	}
	return m.fields[id]
}

// Field は app.open の field：ペインではなく、ほかの App の画面の中に置く、字を書く欄。
type Field struct {
	App string `json:"app"`
	// Name は、欄の字の種類を決めるファイル名（"query.sql" など。その名前のファイルは読み書きしない）
	Name string `json:"name"`
}

// OpenField は、欄 id の App を（動いていなければ始めて）返す。
func (m *Manager) OpenField(id string, f Field) (*App, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, rpc.Errorf(rpc.CodeBusy, "server is shutting down")
	}
	if a := m.fields[id]; a != nil {
		return a, nil
	}
	if !slices.Contains(m.deps.Names, f.App) {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such app: %s", f.App)
	}
	if id == "" || m.m[id] != nil || f.Name == "" || f.Name != filepath.Base(f.Name) || strings.HasPrefix(f.Name, "-") {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid field: %q %q", id, f.Name)
	}
	e := workspace.Extra{
		ID: id, Kind: workspace.KindApp, App: f.App, Path: "", Over: "", MIME: "", Size: 0, EnvPath: "", Ancestors: nil,
		Launch: &workspace.AppLaunch{Args: []string{apphost.AppFieldFlag, f.Name}, Dir: string(filepath.Separator), Env: appEnv(os.Environ())},
	}
	a, err := m.start("", e)
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "start %s: %v", f.App, err)
	}
	m.fields[id] = a
	a.run()
	return a, nil
}

// closeFieldLocked は、a が欄の App なら終わらせる。m.mu を持って呼ぶ。
func (m *Manager) closeFieldLocked(a *App) {
	if m.fields[a.id] != a {
		return
	}
	delete(m.fields, a.id)
	m.ending[a] = struct{}{}
	a.close()
}

// leave は app.leave。欄の App は、見なくなったら終わらせる。
func (m *Manager) Leave(a *App, v Viewer, view int64) {
	a.leave(v, view)
	m.mu.Lock()
	defer m.mu.Unlock()
	if !a.viewed() {
		m.closeFieldLocked(a)
	}
}

// unsaved は、ペイン id の App に、保存していないものがあるか。
func (m *Manager) unsaved(id string) bool {
	a := m.Get(id)
	if a == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.unsaved && !a.ended
}

// State は、ペイン e の App の様子（apphost.Program.State）。
func (m *Manager) State(e workspace.Extra) apphost.State {
	st := apphost.State{Alive: false, PID: 0, Title: filepath.Base(e.Path), Folder: Dir(e.Path), Loses: apphost.LosesNothing}
	if a := m.Get(e.ID); a != nil {
		st.Alive, st.PID = true, a.process.Pid
	}
	if m.unsaved(e.ID) {
		st.Loses = apphost.LosesUnsaved
	}
	return st
}

// startAgain は、始め直すことを頼んで終わった a（apphost.AppAgainLine）のペインで、App を始め、Window に知らせる。ペインがもう無ければ、
// 何もしない。
func (m *Manager) startAgain(a *App) error {
	e, ok := m.deps.Panes.ExtraOf(a.wsID, a.id)
	if !ok {
		return nil
	}
	n, err := m.Open(a.wsID, e)
	if err != nil {
		return err
	}
	m.deps.Notify("app.again", map[string]any{"workspaceId": a.wsID, "id": a.id, "pid": n.process.Pid})
	return nil
}

// start は、ペイン e の App のプロセスを始める。まだ読み書きはしない（app.run で始める）。
func (m *Manager) start(wsID string, e workspace.Extra) (*App, error) {
	exe, err := install.Executable()
	if err != nil {
		return nil, err
	}
	mine, theirs, err := unixsock.Pair("app")
	if err != nil {
		return nil, err
	}
	defer theirs.Close()
	stderr, err := unlinkedTemp()
	if err != nil {
		mine.Close()
		return nil, err
	}
	l := e.Launch
	if l == nil {
		l = &workspace.AppLaunch{Args: []string{e.Path}, Dir: Dir(e.Path), Env: appEnv(os.Environ())}
		if e.EnvPath != "" {
			l.Env = append(l.Env, "PATH="+e.EnvPath)
		}
	}
	args := append([]string{e.App}, l.Args...)
	left, resumes := m.left[e.ID]
	if resumes {
		args = append([]string{apphost.AppResumeFlag}, args...)
	}
	cmd := exec.Command(exe, append([]string{"app"}, args...)...)
	cmd.Dir = l.Dir
	cmd.Env = append(slices.Clone(l.Env), "PWD="+l.Dir, apphost.EnvAppWorkspace+"="+wsID)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = theirs, theirs, stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // serve に届く合図（端末の Ctrl+C など）を受けない
	if err := cmd.Start(); err != nil {
		mine.Close()
		stderr.Close()
		return nil, err
	}
	m.deps.Log.Info("app started", "app", e.App, "id", e.ID, "pid", cmd.Process.Pid, "workspace", wsID)
	a := newApp(m, wsID, e.ID, mine, stderr, cmd, cmd.Process)
	if resumes {
		delete(m.left, e.ID) // 渡すのは 1 度だけ。読めずに落ちる App も、もう一度始めれば動く
		a.queue = append(bytes.Clone(left), '\n')
	}
	return a, nil
}

// close は、ペイン id の App を終わらせる（待たない）。ペインが無くなるのを待っているプログラムには、App が終わったら（app.finish）、
// もう終わっていれば（落ちたあとで閉じた）すぐに伝える。
func (m *Manager) Close(id string) {
	m.mu.Lock()
	a, r := m.m[id], m.runs[id]
	delete(m.left, id)
	if a != nil {
		m.closeLocked(a)
	}
	for x := range m.ending {
		if x.id == id {
			r = nil
		}
	}
	var code int
	var reason string
	if r != nil {
		code, reason = r.code, r.reason
	}
	m.mu.Unlock()
	if r != nil {
		m.endRun(id, code, reason)
	}
}

// closeLocked は m.mu を持って呼ぶ。
func (m *Manager) closeLocked(a *App) {
	delete(m.m, a.id)
	m.ending[a] = struct{}{}
	a.close()
}

// CloseAll は全部の App を終わらせ、以後は始めない（待たない）。
func (m *Manager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	for _, a := range m.m {
		m.closeLocked(a)
	}
	for _, a := range m.fields {
		m.closeFieldLocked(a)
	}
}

// WaitEnding は、終わらせた App が全部終わるのを待つ（終わらない App は appGrace で止めるので、必ず戻る）。
func (m *Manager) WaitEnding() {
	m.mu.Lock()
	var all []*App
	for a := range m.ending {
		all = append(all, a)
	}
	m.mu.Unlock()
	for _, a := range all {
		<-a.done
	}
}

// ended は、App a が code で終わった。ペインを閉じて終わらせたもので（close のあとで）なければ true で、ペインの後片付けが済んだら settled を呼ぶ。
func (m *Manager) ended(a *App, code int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.ending, a)
	if m.fields[a.id] == a {
		delete(m.fields, a.id)
		return true
	}
	if m.m[a.id] != a {
		return false
	}
	delete(m.m, a.id)
	m.leaving[a] = struct{}{}
	if a.again != nil && code == 0 {
		m.left[a.id] = a.again
	}
	return true
}

// settled は、終わった App a のペインの後片付けが済んだ。
func (m *Manager) settled(a *App) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.leaving, a)
}

// ViewerGone は、接続 v が閉じた。v に出していた App は、次の app.open まで、出すものを捨てる。欄の App は終わらせる。
func (m *Manager) ViewerGone(v Viewer) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.m {
		a.unview(v)
	}
	for _, a := range m.fields {
		if a.unview(v); !a.viewed() {
			m.closeFieldLocked(a)
		}
	}
}

// unlinkedTemp は、名前を消した一時的なファイル（App の標準エラー出力。持っているプロセスがいなくなれば消える）。
func unlinkedTemp() (*os.File, error) {
	f, err := os.CreateTemp("", "kisui-app-*")
	if err != nil {
		return nil, err
	}
	_ = os.Remove(f.Name())
	return f, nil
}

// Dir は、path を開く App を始めるフォルダ：path がフォルダならそこ、そうでなければ path のあるフォルダ。
func Dir(path string) string {
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		return path
	}
	return filepath.Dir(path)
}

// appEnv は、App に渡す serve の環境変数。serve がどこかのペインの中で始まっていても、App とその子が、そのペインの中にいると
// 思わないように、ペインを名乗るためのもの（panecmd・ctl）を外す。
func appEnv(environ []string) []string {
	return slices.DeleteFunc(slices.Clone(environ), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case panecmd.EnvSocket, panecmd.EnvPane, panecmd.EnvToken, ctl.EnvGUIPrimary, ctl.EnvGUIWorkspace, apphost.EnvAppWorkspace:
			return true
		}
		return false
	})
}
