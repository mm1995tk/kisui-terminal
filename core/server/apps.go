package server

// App（ターミナルのほかに、ペインの中で動くプログラム。種類は "app"）。設計は docs/design/gui-protocol.md の「App のペイン」。
//
// App は、この serve と同じ kisui の実行ファイルの別のプロセス（`kisui app <名前> <パス>`）で動かす。App が落ちてもターミナルは
// 残り、serve を新しい版に替えても（handover.go）App は動き続ける。serve が知るのは App の名前だけで、App と Window の間を流れる
// JSON（1 行 1 件）の中身は読まない。
//
// App 1 つにつき、標準入力と標準出力を兼ねる socketpair を 1 組使い（appproc.go の app が、こちらの端の読み書きを持つ）、
// 引き継ぎではその fd を渡す（apphandover.go）。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/internal/workspace"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// EnvAppWorkspace は、App に渡す、ペインのあるワークスペースの id の環境変数。
const EnvAppWorkspace = "KISUI_WORKSPACE"

// appManager は、動いている App を、ペインの id で持つ。
type appManager struct {
	srv *Server
	mu  sync.Mutex
	m   map[string]*app
	// fields は、ほかの App の画面に置いた欄（ペインではない。appField）の App を、Window の決めた id で持つ。欄を出した接続が切れるか、
	// Window が見るのをやめたら終わらせる。引き継ぎでも渡さず、Window が始め直す（字は Window が持っている）
	fields map[string]*app
	ending map[*app]struct{} // ペインを閉じて、終わるのを待っている App
	// leaving は、自分で終わって、まだペインの後片付け（app.finish）が済んでいない App。引き継ぎは、済むまで待つ
	leaving map[*app]struct{}
	// left は、始め直すことを頼んで終わった App（AppAgainLine）が残したもの。次にそのペインの App を始めるときに渡す。ペインの id で持つ
	left   map[string][]byte
	runs   map[string]*appRun // App のペインが無くなるのを待っているプログラム（apprun.go）。ペインの id で持つ
	closed bool               // shutdown が始まった。以後は始めない
}

func newAppManager(srv *Server) *appManager {
	return &appManager{srv: srv, mu: sync.Mutex{}, m: map[string]*app{}, fields: map[string]*app{}, ending: map[*app]struct{}{}, leaving: map[*app]struct{}{}, left: map[string][]byte{}, runs: map[string]*appRun{}, closed: false}
}

// open は、ペイン e の App を（動いていなければ始めて）返す。
func (m *appManager) open(wsID string, e workspace.Extra) (*app, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, rpc.Errorf(rpc.CodeBusy, "server is shutting down")
	}
	if a := m.m[e.ID]; a != nil {
		return a, nil
	}
	if !slices.Contains(m.srv.opts.Apps, e.App) {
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

// get は、ペインか欄 id の動いている App。無ければ nil。
func (m *appManager) get(id string) *app {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a := m.m[id]; a != nil {
		return a
	}
	return m.fields[id]
}

// appField は app.open の field：ペインではなく、ほかの App の画面の中に置く、字を書く欄。
type appField struct {
	App string `json:"app"`
	// Name は、欄の字の種類を決めるファイル名（"query.sql" など。その名前のファイルは読み書きしない）
	Name string `json:"name"`
}

// openField は、欄 id の App を（動いていなければ始めて）返す。
func (m *appManager) openField(id string, f appField) (*app, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, rpc.Errorf(rpc.CodeBusy, "server is shutting down")
	}
	if a := m.fields[id]; a != nil {
		return a, nil
	}
	if !slices.Contains(m.srv.opts.Apps, f.App) {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such app: %s", f.App)
	}
	if id == "" || m.m[id] != nil || f.Name == "" || f.Name != filepath.Base(f.Name) || strings.HasPrefix(f.Name, "-") {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid field: %q %q", id, f.Name)
	}
	e := workspace.Extra{
		ID: id, Kind: workspace.KindApp, App: f.App, Path: "", Over: "", MIME: "", Size: 0, EnvPath: "", Ancestors: nil,
		Launch: &workspace.AppLaunch{Args: []string{AppFieldFlag, f.Name}, Dir: string(filepath.Separator), Env: appEnv(os.Environ())},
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
func (m *appManager) closeFieldLocked(a *app) {
	if m.fields[a.id] != a {
		return
	}
	delete(m.fields, a.id)
	m.ending[a] = struct{}{}
	a.close()
}

// leave は app.leave。欄の App は、見なくなったら終わらせる。
func (m *appManager) leave(a *app, ss *session, view int64) {
	a.leave(ss, view)
	m.mu.Lock()
	defer m.mu.Unlock()
	if !a.viewed() {
		m.closeFieldLocked(a)
	}
}

// unsaved は、ペイン id の App に、保存していないものがあるか。
func (m *appManager) unsaved(id string) bool {
	a := m.get(id)
	if a == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.unsaved && !a.ended
}

// state は、ペイン e の App の様子（apphost.Program.State）。
func (m *appManager) state(e workspace.Extra) apphost.State {
	st := apphost.State{Alive: false, PID: 0, Title: filepath.Base(e.Path), Folder: appDir(e.Path), Loses: apphost.LosesNothing}
	if a := m.get(e.ID); a != nil {
		st.Alive, st.PID = true, a.process.Pid
	}
	if m.unsaved(e.ID) {
		st.Loses = apphost.LosesUnsaved
	}
	return st
}

// startAgain は、始め直すことを頼んで終わった a（AppAgainLine）のペインで、App を始め、Window に知らせる。ペインがもう無ければ、
// 何もしない。
func (m *appManager) startAgain(a *app) error {
	e, ok := m.srv.ws.ExtraOf(a.wsID, a.id)
	if !ok {
		return nil
	}
	n, err := m.open(a.wsID, e)
	if err != nil {
		return err
	}
	m.srv.notifyOwner("app.again", map[string]any{"workspaceId": a.wsID, "id": a.id, "pid": n.process.Pid})
	return nil
}

// start は、ペイン e の App のプロセスを始める。まだ読み書きはしない（app.run で始める）。
func (m *appManager) start(wsID string, e workspace.Extra) (*app, error) {
	exe, err := executable()
	if err != nil {
		return nil, err
	}
	mine, theirs, err := socketpair("app")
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
		l = &workspace.AppLaunch{Args: []string{e.Path}, Dir: appDir(e.Path), Env: appEnv(os.Environ())}
		if e.EnvPath != "" {
			l.Env = append(l.Env, "PATH="+e.EnvPath)
		}
	}
	args := append([]string{e.App}, l.Args...)
	left, resumes := m.left[e.ID]
	if resumes {
		args = append([]string{AppResumeFlag}, args...)
	}
	cmd := exec.Command(exe, append([]string{"app"}, args...)...)
	cmd.Dir = l.Dir
	cmd.Env = append(slices.Clone(l.Env), "PWD="+l.Dir, EnvAppWorkspace+"="+wsID)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = theirs, theirs, stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // serve に届く合図（端末の Ctrl+C など）を受けない
	if err := cmd.Start(); err != nil {
		mine.Close()
		stderr.Close()
		return nil, err
	}
	m.srv.log.Info("app started", "app", e.App, "id", e.ID, "pid", cmd.Process.Pid, "workspace", wsID)
	a := newApp(m, wsID, e.ID, mine, stderr, cmd, cmd.Process)
	if resumes {
		delete(m.left, e.ID) // 渡すのは 1 度だけ。読めずに落ちる App も、もう一度始めれば動く
		a.queue = append(bytes.Clone(left), '\n')
	}
	return a, nil
}

// close は、ペイン id の App を終わらせる（待たない）。ペインが無くなるのを待っているプログラムには、App が終わったら（app.finish）、
// もう終わっていれば（落ちたあとで閉じた）すぐに伝える。
func (m *appManager) close(id string) {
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
func (m *appManager) closeLocked(a *app) {
	delete(m.m, a.id)
	m.ending[a] = struct{}{}
	a.close()
}

// closeAll は全部の App を終わらせ、以後は始めない（待たない）。
func (m *appManager) closeAll() {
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

// waitEnding は、終わらせた App が全部終わるのを待つ（終わらない App は appGrace で止めるので、必ず戻る）。
func (m *appManager) waitEnding() {
	m.mu.Lock()
	var all []*app
	for a := range m.ending {
		all = append(all, a)
	}
	m.mu.Unlock()
	for _, a := range all {
		<-a.done
	}
}

// ended は、App a が code で終わった。ペインを閉じて終わらせたもので（close のあとで）なければ true で、ペインの後片付けが済んだら settled を呼ぶ。
func (m *appManager) ended(a *app, code int) bool {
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
func (m *appManager) settled(a *app) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.leaving, a)
}

// viewerGone は、接続 ss が閉じた。ss に出していた App は、次の app.open まで、出すものを捨てる。欄の App は終わらせる。
func (m *appManager) viewerGone(ss *session) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.m {
		a.unview(ss)
	}
	for _, a := range m.fields {
		if a.unview(ss); !a.viewed() {
			m.closeFieldLocked(a)
		}
	}
}

// socketpair は Unix ソケットの組。mine はこちらで使う端、theirs は子のプロセスに渡す端（渡したら閉じる）。
func socketpair(name string) (mine *net.UnixConn, theirs *os.File, err error) {
	syscall.ForkLock.RLock()
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err == nil {
		syscall.CloseOnExec(pair[0])
		syscall.CloseOnExec(pair[1])
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return nil, nil, err
	}
	f, theirs := os.NewFile(uintptr(pair[0]), name), os.NewFile(uintptr(pair[1]), name)
	defer f.Close()
	c, err := net.FileConn(f)
	if err != nil {
		theirs.Close()
		return nil, nil, err
	}
	return c.(*net.UnixConn), theirs, nil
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

// appDir は、path を開く App を始めるフォルダ：path がフォルダならそこ、そうでなければ path のあるフォルダ。
func appDir(path string) string {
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
		case panecmd.EnvSocket, panecmd.EnvPane, panecmd.EnvToken, ctl.EnvGUIPrimary, ctl.EnvGUIWorkspace, EnvAppWorkspace:
			return true
		}
		return false
	})
}

// envPath は、env（"NAME=値"）の PATH。無ければ空。
func envPath(env []string) string {
	for _, kv := range env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			return p
		}
	}
	return ""
}

// appTarget は `kisui open --app <name> <パス>` から、App のペインを作る（ID は付けない）。target は、あるファイルかフォルダか、
// あるフォルダの中のまだ無いファイルの絶対パス。開けるかは App が決める。path は、App に渡す PATH。
func (s *Server) appTarget(name, target, path string) (workspace.Extra, error) {
	if !slices.Contains(s.opts.Apps, name) {
		return workspace.Extra{}, fmt.Errorf("no such app: %q", name)
	}
	if !filepath.IsAbs(target) {
		return workspace.Extra{}, fmt.Errorf("not an absolute path: %s", target)
	}
	if _, err := os.Stat(appDir(target)); err != nil {
		return workspace.Extra{}, err
	}
	return workspace.Extra{ID: "", Kind: workspace.KindApp, App: name, Path: target, Over: "", MIME: "", Size: 0, EnvPath: path, Ancestors: nil, Launch: nil}, nil
}

// appRequest は app.open・app.send。扱わないメソッドは handled == false。
func (ss *session) appRequest(req *rpc.Message) (res any, err error, handled bool) {
	switch req.Method {
	case "app.open", "app.send":
	default:
		return nil, nil, false
	}
	if err := ss.needHello(); err != nil {
		return nil, err, true
	}
	var p struct {
		extraParams
		Messages []json.RawMessage `json:"messages"` // app.send
		Field    *appField         `json:"field"`    // app.open
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, invalidParams(err), true
	}
	field := p.WorkspaceID == "" // 欄は、どのワークスペースのものでもない
	var e workspace.Extra
	if !field {
		var ok bool
		if e, ok = ss.srv.ws.ExtraOf(p.WorkspaceID, p.ID); !ok || e.Kind != workspace.KindApp {
			return nil, rpc.Errorf(rpc.CodeNotFound, "no such app pane: %s", p.ID), true
		}
	}
	if req.Method == "app.open" {
		var a *app
		var err error
		switch {
		case !field:
			a, err = ss.srv.apps.open(p.WorkspaceID, e)
		case p.Field == nil:
			err = rpc.Errorf(rpc.CodeInvalidParams, "no workspace and no field")
		default:
			a, err = ss.srv.apps.openField(p.ID, *p.Field)
		}
		if err != nil {
			return nil, err, true
		}
		return a.view(ss), nil, true
	}
	a := ss.srv.apps.get(p.ID)
	if a == nil {
		return nil, rpc.Errorf(rpc.CodeNotFound, "the app is not running: %s", p.ID), true
	}
	if err := a.send(p.Messages); err != nil {
		return nil, err, true
	}
	return struct{}{}, nil, true
}

// appNotify は app.ack・app.leave。
func (ss *session) appNotify(req *rpc.Message) {
	var p struct {
		extraParams
		Seq  int64 `json:"seq"`  // app.ack
		View int64 `json:"view"` // app.leave
	}
	if json.Unmarshal(req.Params, &p) != nil {
		return
	}
	a := ss.srv.apps.get(p.ID)
	switch {
	case a == nil:
	case req.Method == "app.ack":
		a.ack(ss, p.Seq)
	case req.Method == "app.leave":
		ss.srv.apps.leave(a, ss, p.View)
	}
}
