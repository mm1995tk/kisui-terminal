package apps

// ターミナルの中のプログラムが、そのターミナルの場所に App を出させる頼み（ctl.AppRequest）。設計は docs/design/gui-protocol.md の
// 「ターミナルの場所に出す App」。
//
//   - App のペインは、ほかの App と同じ workspace.Extra で、どのターミナルを覆うか（Over）を持つ。並びには足さない（Window は、Over の
//     ターミナルの場所に App を出し、ターミナルは隠す）。
//   - 頼んだプログラムは、App のペインが無くなるまで、接続を開いたまま待つ。無くなったら、終わり方（ctl.AppResult）を書いて閉じる。
//   - 待っているプログラムが先に終わったら（ターミナルを閉じた・止められた）、接続が切れるので、App を終わらせる。

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/ctl"
	"github.com/mm1995tk/kisui-terminal/app/core/handover"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// AcceptsRuns は、app/core/server の handoverMsg.Accepts に入れる、待っているプログラム（Handover.Runs）を受け取れる印。
const AcceptsRuns = "appRuns"

// Run は、App のペイン id が無くなるのを待っているプログラムとの接続。
type Run struct {
	wsID, id string
	conn     net.Conn

	// App の最後の終わり方。落ちた App のペインは、閉じるか始め直すまで残る。Manager.mu で守る
	code   int
	reason string

	writeMu sync.Mutex // 頼みへの返事を書くまで、終わり方を書かせない

	mu    sync.Mutex
	ended bool // 読みが終わった（プログラムが終わったか、こちらが閉じた）。mu の中で pause.End を呼ぶ
	pause handover.Pauser
}

func newRun(wsID, id string, conn net.Conn) *Run {
	return &Run{
		wsID: wsID, id: id, conn: conn, code: 0, reason: "", writeMu: sync.Mutex{},
		mu: sync.Mutex{}, ended: false, pause: handover.Pauser{},
	}
}

// finish は、App のペインが無くなったことを、待っているプログラムに伝えて、接続を閉じる。
func (r *Run) finish(code int, reason string) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	_ = r.conn.SetWriteDeadline(time.Now().Add(time.Second))
	_ = json.NewEncoder(r.conn).Encode(ctl.AppResult{Exit: code, Error: reason})
	r.conn.Close()
}

// Follow は、頼んだプログラムが終わるか、こちらが接続を閉じるまで待つ。プログラムが終わったら、App のペインを閉じる。
func (m *Manager) Follow(r *Run) {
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
	m.deps.WhileServing(func() {
		m.dropRun(r)
		m.deps.Panes.CloseExtra(r.wsID, r.id)
	})
}

// StartRun は、ペイン e の App を、c でつながった頼んだプログラムのために始める。App は Window の app.open を待たずに始める
// （始められない理由を、頼んだプログラムに返すため）。始めたら、頼みへの返事（OK）を書く。返した Run は、ペインが一覧に載ったら Listed を
// 呼び、Follow で見届ける。
func (m *Manager) StartRun(wsID string, e workspace.Extra, c net.Conn) (*Run, error) {
	r := newRun(wsID, e.ID, c)
	r.writeMu.Lock()
	_ = c.SetDeadline(time.Time{}) // 頼みの 1 行を待つための期限（app/core/server の primaryConn）を外す
	m.addRun(r)
	if _, err := m.Open(wsID, e); err != nil {
		m.dropRun(r)
		r.writeMu.Unlock()
		return nil, err
	}
	_ = json.NewEncoder(c).Encode(ctl.AppReply{OK: true, Error: ""})
	return r, nil
}

// Listed は、r のペインが一覧に載った。それまでは、終わりを書かせない。
func (r *Run) Listed() { r.writeMu.Unlock() }

func (m *Manager) addRun(r *Run) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.runs[r.id] = r
}

func (m *Manager) dropRun(r *Run) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.runs[r.id] == r {
		delete(m.runs, r.id)
	}
}

// ranOut は、ペイン id の App が code で終わったことを、待っているプログラムのために覚える。待っているプログラムがいて、App が
// 自分で終わったのなら（byItself）、終了コードが 0 でなくても、ペインを閉じてプログラムに伝えるので、true を返す。
func (m *Manager) ranOut(id string, code int, reason string, byItself bool) (closes bool) {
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
func (m *Manager) endRun(id string, code int, reason string) {
	m.mu.Lock()
	r := m.runs[id]
	delete(m.runs, id)
	m.mu.Unlock()
	if r != nil {
		r.finish(code, reason)
	}
}

// allRuns は、待っているプログラムとの接続（ペインの id の順）。
func (m *Manager) allRuns() []*Run {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*Run, 0, len(m.runs))
	for _, r := range m.runs {
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b *Run) int { return workspace.ExtraIDNum(a.id) - workspace.ExtraIDNum(b.id) })
	return out
}

// HandedRun は、待っているプログラムとの接続と、そのペインの App の始め方・最後の終わり方。
type HandedRun struct {
	Workspace string              `json:"workspace"`
	ID        string              `json:"id"` // ペインの id
	FD        int                 `json:"fd"`
	Launch    workspace.AppLaunch `json:"launch"`
	Code      int                 `json:"code"`
	Reason    string              `json:"reason,omitempty"`
}

// pauseRuns は、待っているプログラムとの接続の読みを止める。
func (m *Manager) pauseRuns(undo func(func())) error {
	for _, r := range m.allRuns() {
		r.mu.Lock()
		if r.ended {
			r.mu.Unlock()
			continue
		}
		parked, release := r.pause.Request(func() { _ = r.conn.SetReadDeadline(time.Time{}) })
		r.mu.Unlock()
		undo(release)
		if err := r.conn.SetReadDeadline(handover.PastDeadline); err != nil && !errors.Is(err, net.ErrClosed) {
			return err
		}
		if !handover.WaitParked(parked, nil) {
			return errors.New("a program that waits for an app did not pause")
		}
	}
	return nil
}

// collectRuns は、止めた接続を渡す形にする。受け取れない（古い）serve には、引き継がずに動き続ける。
func (m *Manager) collectRuns(st *Handover, fds *unixsock.FDList, accepts []string) error {
	for _, r := range m.allRuns() {
		e, ok := m.deps.Panes.ExtraOf(r.wsID, r.id)
		r.mu.Lock()
		ended := r.ended
		r.mu.Unlock()
		uc, isUnix := r.conn.(*net.UnixConn)
		if ended || !ok || e.Launch == nil || !isUnix {
			continue // 渡さない。新しい serve は、待つプログラムのいない App のペインを閉じる
		}
		if !slices.Contains(accepts, AcceptsRuns) {
			return ErrSuccessorNoApps
		}
		m.mu.Lock()
		h := HandedRun{Workspace: r.wsID, ID: r.id, FD: -1, Launch: *e.Launch, Code: r.code, Reason: r.reason}
		m.mu.Unlock()
		var err error
		if h.FD, err = fds.Add(uc); err != nil {
			return fmt.Errorf("app %s: %w", r.id, err)
		}
		st.Runs = append(st.Runs, h)
	}
	return nil
}

// adoptRuns は、待っているプログラムとの接続を受け取る。workspace.Manager の adopt のあとに呼ぶ。読みは resume で始める。
func (m *Manager) adoptRuns(st *Handover, ft *unixsock.FDTable) error {
	for _, h := range st.Runs {
		conn, err := ft.UnixConn(h.FD, "app run")
		if err != nil {
			return fmt.Errorf("app %s: %w", h.ID, err)
		}
		r := newRun(h.Workspace, h.ID, conn)
		r.code, r.reason = h.Code, h.Reason
		m.runs[r.id] = r
		m.deps.Panes.Relaunch(h.Workspace, h.ID, h.Launch)
	}
	return nil
}

// startRuns は、引き継いだ接続を読み始め、待つプログラムのいない App のペイン（前の serve の中でプログラムが終わった）を閉じる。
func (m *Manager) startRuns() {
	waited := map[string]bool{}
	for _, r := range m.allRuns() {
		waited[r.id] = true
		go func() {
			m.Follow(r)
			m.deps.WhileServing(func() { r.conn.Close() })
		}()
	}
	list, _ := m.deps.Panes.Snapshot()
	for _, x := range list {
		for _, e := range x.Extras {
			if e.Over != "" && !waited[e.ID] {
				m.deps.Panes.CloseExtra(x.ID, e.ID)
			}
		}
	}
}
