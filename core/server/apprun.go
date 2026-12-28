package server

// ターミナルの中のプログラムが、そのターミナルの場所に App を出させる頼み（ctl.AppRequest）。設計は docs/design/gui-protocol.md の
// 「ターミナルの場所に出す App」。
//
//   - App のペインは、ほかの App と同じ extraPane で、どのターミナルを覆うか（Over）を持つ。並びには足さない（Window は、Over の
//     ターミナルの場所に App を出し、ターミナルは隠す）。
//   - 頼んだプログラムは、App のペインが無くなるまで、接続を開いたまま待つ。無くなったら、終わり方（ctl.AppResult）を書いて閉じる。
//   - 待っているプログラムが先に終わったら（ターミナルを閉じた・止められた）、接続が切れるので、App を終わらせる。

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/handover"
)

// CapAppOver は、Window が session.hello の capabilities に入れる、ターミナルの場所に App を出せる（ExtraPane.over を知っている）印。
const CapAppOver = "app.over"

// acceptsAppRuns は、handoverMsg.Accepts に入れる、待っているプログラム（handoverState.AppRuns）を受け取れる印。
const acceptsAppRuns = "appRuns"

// errOtherSession は、頼んだプログラムの端末が、覆うターミナルではないとき。そのターミナルの中で別の端末（PTY）を開いた
// プログラム（script・Neovim の中のターミナル・コーディングエージェント）の中か、ほかのペインで動いている。
var errOtherSession = errors.New("the program runs in another terminal than the one of the pane")

// appLaunch は、App の始め方。ターミナルの場所に出す App では、頼んだプログラムのもの。
type appLaunch struct {
	Args []string `json:"args,omitempty"`
	Dir  string   `json:"dir"`
	Env  []string `json:"env,omitempty"`
}

// appRun は、App のペイン id が無くなるのを待っているプログラムとの接続。
type appRun struct {
	wsID, id string
	conn     net.Conn

	// App の最後の終わり方。落ちた App のペインは、閉じるか始め直すまで残る。appManager.mu で守る
	code   int
	reason string

	writeMu sync.Mutex // 頼みへの返事を書くまで、終わり方を書かせない

	mu    sync.Mutex
	ended bool // 読みが終わった（プログラムが終わったか、こちらが閉じた）。mu の中で pause.End を呼ぶ
	pause handover.Pauser
}

func newAppRun(wsID, id string, conn net.Conn) *appRun {
	return &appRun{
		wsID: wsID, id: id, conn: conn, code: 0, reason: "", writeMu: sync.Mutex{},
		mu: sync.Mutex{}, ended: false, pause: handover.Pauser{},
	}
}

// finish は、App のペインが無くなったことを、待っているプログラムに伝えて、接続を閉じる。
func (r *appRun) finish(code int, reason string) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	_ = r.conn.SetWriteDeadline(time.Now().Add(time.Second))
	writeLine(r.conn, ctl.AppResult{Exit: code, Error: reason})
	r.conn.Close()
}

func writeLine(c net.Conn, v any) {
	b, _ := json.Marshal(v)
	_, _ = c.Write(append(b, '\n'))
}

// appConn は ctl.AppRequest 1 つを受けて、App のペインが無くなるか、頼んだプログラムが終わるまで、接続 c を受け持つ。
func (s *Server) appConn(c net.Conn, line []byte) {
	var rq ctl.AppRequest
	if err := json.Unmarshal(line, &rq); err != nil {
		writeLine(c, ctl.AppReply{OK: false, Error: err.Error()})
		return
	}
	s.opMu.RLock() // 引き継ぎ（handover.go）の間は待つ
	r, err := s.startAppRun(c, rq)
	s.opMu.RUnlock()
	if err != nil {
		writeLine(c, ctl.AppReply{OK: false, Error: err.Error()})
		return
	}
	s.followAppRun(r)
}

// startAppRun は、rq の App を始めて Window に出させ、OK の返事を書く。opMu の読みロックを持って呼ぶ。
func (s *Server) startAppRun(c net.Conn, rq ctl.AppRequest) (*appRun, error) {
	if s.isHandedOver() {
		return nil, errHandedOver
	}
	if !slices.Contains(s.opts.Apps, rq.App) {
		return nil, fmt.Errorf("no such app: %q", rq.App)
	}
	if fi, err := os.Stat(rq.Cwd); err != nil || !fi.IsDir() || !filepath.IsAbs(rq.Cwd) {
		return nil, fmt.Errorf("not an absolute path of a folder: %q", rq.Cwd)
	}
	caps, ok := s.ownerCapabilities()
	if !ok {
		return nil, errNoWindow
	}
	if !slices.Contains(caps, CapAppOver) {
		return nil, errWindowTooOld
	}
	e := extraPane{
		ID: "", Kind: kindApp, App: rq.App, Path: rq.Cwd, Over: rq.TermID, MIME: "", Size: 0, EnvPath: "", Ancestors: nil,
		Launch: &appLaunch{Args: rq.Args, Dir: rq.Cwd, Env: launchEnv(rq.Env)},
	}
	return s.ws.runOver(c, e)
}

// launchEnv は、頼んだプログラムの環境変数 env のうち、App に渡すもの。そのターミナルで名乗るためのもの（ctl.EnvGUIPrimary）は、
// App が始めたプログラムが使えないように外す。
func launchEnv(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		k, _, ok := strings.Cut(kv, "=")
		return !ok || k == "" || k == ctl.EnvGUIPrimary || strings.ContainsRune(kv, 0)
	})
}

// runOver は、ターミナル e.Over の場所に出す App のペイン e を足して、App を始める。始められなければ、ペインを外す。
// c は頼んだプログラムとの接続で、プログラムは、そのターミナルのシェルのセッションにいなければならない（peerSession）。
// App は Window の app.open を待たずに始める（始められない理由を、頼んだプログラムに返すため）。
func (w *wsManager) runOver(c net.Conn, e extraPane) (*appRun, error) {
	p, err := w.srv.panes.get(e.Over)
	if err != nil {
		return nil, err
	}
	wsID, over := p.wsID, p.prog.State()
	if !over.Alive {
		return nil, errNotAPane
	}
	if sid, err := peerSession(c); err != nil {
		return nil, fmt.Errorf("the session of the asking program: %w", err)
	} else if sid != over.PID {
		return nil, errOtherSession
	}
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	st := w.reg[wsID]
	if st == nil {
		w.mu.Unlock()
		return nil, fmt.Errorf("%w: %s", errNoWorkspace, wsID)
	}
	if slices.ContainsFunc(st.extras, func(x extraPane) bool { return x.Over == e.Over }) {
		w.mu.Unlock()
		return nil, errors.New("the terminal already shows an app")
	}
	w.nextExtra++
	e.ID = fmt.Sprintf("x%d", w.nextExtra)
	st.extras = append(slices.Clone(st.extras), e)
	w.mu.Unlock()

	r := newAppRun(wsID, e.ID, c)
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	_ = c.SetDeadline(time.Time{}) // 頼みの 1 行を待つための期限（primaryConn）を外す
	w.srv.apps.addRun(r)
	if _, err := w.srv.apps.open(wsID, e); err != nil {
		w.srv.apps.dropRun(r)
		w.mu.Lock()
		st.extras = slices.DeleteFunc(slices.Clone(st.extras), func(x extraPane) bool { return x.ID == e.ID })
		w.mu.Unlock()
		return nil, err
	}
	writeLine(c, ctl.AppReply{OK: true, Error: ""})
	w.recomputeLocked()
	return r, nil
}

// followAppRun は、頼んだプログラムが終わるか、こちらが接続を閉じるまで待つ。プログラムが終わったら、App のペインを閉じる。
func (s *Server) followAppRun(r *appRun) {
	buf := make([]byte, 256)
	for {
		_, err := r.conn.Read(buf) // プログラムは何も送らない。読めたものは捨てる
		if errors.Is(err, os.ErrDeadlineExceeded) {
			if !r.pause.Park() {
				_ = r.conn.SetReadDeadline(time.Time{}) // 止めるのをやめたあとに残った期限
			}
			continue
		}
		if err != nil {
			break
		}
	}
	r.mu.Lock()
	r.ended = true
	r.pause.End()
	r.mu.Unlock()
	// 引き継ぎの最中に切れたら、結果を待つ。渡したあとは、次の serve が片付ける。
	s.opMu.RLock()
	defer s.opMu.RUnlock()
	if !s.isHandedOver() {
		s.apps.dropRun(r)
		s.ws.closeExtra(r.wsID, r.id)
	}
}

// coverUnsaved は、ターミナル term の場所に出している App に、保存していないものがあるか。
func (w *wsManager) coverUnsaved(term string) bool {
	var over []extraPane
	w.mu.Lock()
	for _, st := range w.reg {
		for _, e := range st.extras {
			if e.Over == term {
				over = append(over, e)
			}
		}
	}
	w.mu.Unlock()
	return slices.ContainsFunc(over, func(e extraPane) bool { return w.srv.programOf(e).State().Loses == apphost.LosesUnsaved })
}

// closeOver は、閉じたターミナル term の場所に出していた App のペインを閉じる。recomputeMu を持って呼ぶ（一覧は作り直さない）。
func (w *wsManager) closeOver(term string) {
	var closed []string
	w.mu.Lock()
	for _, st := range w.reg {
		st.extras = slices.DeleteFunc(slices.Clone(st.extras), func(e extraPane) bool {
			if e.Over != term {
				return false
			}
			closed = append(closed, e.ID)
			return true
		})
	}
	w.mu.Unlock()
	for _, id := range closed {
		w.srv.apps.close(id)
	}
}

func (m *appManager) addRun(r *appRun) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.runs[r.id] = r
}

func (m *appManager) dropRun(r *appRun) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.runs[r.id] == r {
		delete(m.runs, r.id)
	}
}

// ranOut は、ペイン id の App が code で終わったことを、待っているプログラムのために覚える。待っているプログラムがいて、App が
// 自分で終わったのなら（byItself）、終了コードが 0 でなくても、ペインを閉じてプログラムに伝えるので、true を返す。
func (m *appManager) ranOut(id string, code int, reason string, byItself bool) (closes bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.runs[id]
	if r == nil {
		return false
	}
	r.code, r.reason = code, reason
	return byItself
}

// endRun は、ペイン id が無くなるのを待っているプログラムがいれば、終わり方を伝える。
func (m *appManager) endRun(id string, code int, reason string) {
	m.mu.Lock()
	r := m.runs[id]
	delete(m.runs, id)
	m.mu.Unlock()
	if r != nil {
		r.finish(code, reason)
	}
}

// allRuns は、待っているプログラムとの接続（ペインの id の順）。
func (m *appManager) allRuns() []*appRun {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*appRun, 0, len(m.runs))
	for _, r := range m.runs {
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b *appRun) int { return extraIDNum(a.id) - extraIDNum(b.id) })
	return out
}

// handoverAppRun は、待っているプログラムとの接続と、そのペインの App の始め方・最後の終わり方。
type handoverAppRun struct {
	Workspace string    `json:"workspace"`
	ID        string    `json:"id"` // ペインの id
	FD        int       `json:"fd"`
	Launch    appLaunch `json:"launch"`
	Code      int       `json:"code"`
	Reason    string    `json:"reason,omitempty"`
}

// pauseAppRuns は、待っているプログラムとの接続の読みを止める。
func (s *Server) pauseAppRuns(undo *undoList) error {
	for _, r := range s.apps.allRuns() {
		r.mu.Lock()
		if r.ended {
			r.mu.Unlock()
			continue
		}
		parked, release := r.pause.Request(func() { _ = r.conn.SetReadDeadline(time.Time{}) })
		r.mu.Unlock()
		undo.add(release)
		if err := r.conn.SetReadDeadline(handover.PastDeadline); err != nil && !errors.Is(err, net.ErrClosed) {
			return err
		}
		if !handover.WaitParked(parked, nil) {
			return errors.New("a program that waits for an app did not pause")
		}
	}
	return nil
}

// collectAppRuns は、止めた接続を渡す形にする。受け取れない（古い）serve には、引き継がずに動き続ける。
func (s *Server) collectAppRuns(st *handoverState, fds *fdList, accepts []string) error {
	for _, r := range s.apps.allRuns() {
		e, ok := s.ws.extraOf(r.wsID, r.id)
		r.mu.Lock()
		ended := r.ended
		r.mu.Unlock()
		uc, isUnix := r.conn.(*net.UnixConn)
		if ended || !ok || e.Launch == nil || !isUnix {
			continue // 渡さない。新しい serve は、待つプログラムのいない App のペインを閉じる
		}
		if !slices.Contains(accepts, acceptsAppRuns) {
			return errSuccessorNoApps
		}
		s.apps.mu.Lock()
		h := handoverAppRun{Workspace: r.wsID, ID: r.id, FD: -1, Launch: *e.Launch, Code: r.code, Reason: r.reason}
		s.apps.mu.Unlock()
		var err error
		if h.FD, err = fds.add(uc); err != nil {
			return fmt.Errorf("app %s: %w", r.id, err)
		}
		st.AppRuns = append(st.AppRuns, h)
	}
	return nil
}

// adoptAppRuns は、待っているプログラムとの接続を受け取る。adoptWorkspaces のあとに呼ぶ。読みは startAdopted で始める。
func (s *Server) adoptAppRuns(st *handoverState, ft *fdTable) error {
	for _, h := range st.AppRuns {
		conn, err := ft.unixConn(h.FD, "app run")
		if err != nil {
			return fmt.Errorf("app %s: %w", h.ID, err)
		}
		r := newAppRun(h.Workspace, h.ID, conn)
		r.code, r.reason = h.Code, h.Reason
		s.apps.runs[r.id] = r
		if x := s.ws.reg[h.Workspace]; x != nil {
			for i := range x.extras {
				if x.extras[i].ID == h.ID {
					x.extras[i].Launch = &h.Launch
				}
			}
		}
	}
	return nil
}

// startAppRuns は、引き継いだ接続を読み始め、待つプログラムのいない App のペイン（前の serve の中でプログラムが終わった）を閉じる。
func (s *Server) startAppRuns() {
	waited := map[string]bool{}
	for _, r := range s.apps.allRuns() {
		waited[r.id] = true
		go func() {
			s.followAppRun(r)
			if !s.isHandedOver() {
				r.conn.Close()
			}
		}()
	}
	list, _ := s.ws.snapshot()
	for _, x := range list {
		for _, e := range x.Extras {
			if e.Over != "" && !waited[e.ID] {
				s.ws.closeExtra(x.ID, e.ID)
			}
		}
	}
}
