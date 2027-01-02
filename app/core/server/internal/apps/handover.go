package apps

// 引き継ぎ（app/core/server/handover.go）で、動いている Appを次の serve に渡す。App は動き続け、App に書き残したものと、読みかけの行も
// 渡すので、メッセージは抜けず、途中で切れもしない。

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/handover"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
)

// AcceptsApps は、app/core/server の handoverMsg.Accepts に入れる、動いている App（Handover.Apps）を受け取れる印。
const AcceptsApps = "apps"

// ErrSuccessorNoApps は、App が動いているのに、新しい serve が App を受け取れない（App を知らない版）とき。引き継ぐと、App の
// 保存していない編集が失われるので、引き継がずに動き続ける。
var ErrSuccessorNoApps = errors.New("the new kisui serve cannot take over the running apps")

// Handed は動いている App。
type Handed struct {
	Workspace string `json:"workspace"`
	ID        string `json:"id"` // ペインの id
	PID       int    `json:"pid"`
	FD        int    `json:"fd"`     // App の標準入力と標準出力につながる socketpair の、serve の端
	Stderr    int    `json:"stderr"` // 標準エラー出力の入るファイル。無ければ -1
	// Queue は、App に書き残した分。Partial は、App から読んだ、改行の来ていない分
	Queue    []byte `json:"queue,omitempty"`
	Partial  []byte `json:"partial,omitempty"`
	Received int64  `json:"received"` // app.received
	// ExitCode は、App がもう知らせた終了コード（app.exitCode。終わりかけの App を渡すとき）。まだなら -1。送らない serve からは nil
	ExitCode *int `json:"exitCode,omitempty"`
	// Leaves は、App が自分から終わることを知らせた（app.leaves）
	Leaves bool `json:"leaves,omitempty"`
	// Again は、終わったら始め直すことを頼んだ App が残したもの（app.again）
	Again json.RawMessage `json:"again,omitempty"`
	// Gone は、プロセスがもう終わっている（残りを読んでいる途中）。新しい serve は、使い回されうる PID のプロセスに触らない
	Gone bool `json:"gone,omitempty"`
	// Unsaved は、保存していないものがある（app.unsaved）
	Unsaved bool `json:"unsaved,omitempty"`
}

// freeze は読み書きを止める。止まらなければ error（読んだものを、遅い Window に送っている間など）。
func (a *App) freeze() error {
	a.change(func() {
		a.frozen = true
		a.setDeadlines()
	})
	late := false
	t := time.AfterFunc(handover.PauseTimeout, func() { a.change(func() { late = true }) })
	defer t.Stop()
	a.mu.Lock()
	defer a.mu.Unlock()
	for (a.reading || a.writing) && !late {
		a.cond.Wait()
	}
	if a.reading || a.writing {
		return fmt.Errorf("app %s did not pause", a.id)
	}
	return nil
}

// unfreeze は止めた読み書きを続ける。
func (a *App) unfreeze() {
	a.change(func() {
		a.frozen = false
		a.setDeadlines()
	})
}

// all は動いている App。
func (m *Manager) all() []*App {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.SortedFunc(maps.Values(m.m), func(a, b *App) int { return strings.Compare(a.id, b.id) })
}

// unsettled は、動いている App と、終わったがペインの後片付けが済んでいない App（leaving）。
func (m *Manager) unsettled() []*App {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.AppendSeq(slices.Collect(maps.Values(m.m)), maps.Keys(m.leaving))
}

// Handover は、引き継ぎで渡すもの。
type Handover struct {
	Apps []Handed
	Runs []HandedRun
}

// Pause は、App と、待っているプログラムの読み書きを止める。閉じない。戻す処理は undo に渡す。
func (m *Manager) Pause(undo func(func())) error {
	if err := m.pauseApps(undo); err != nil {
		return err
	}
	return m.pauseRuns(undo)
}

// Collect は、止めたものを渡す形にする。fd は fds に足す。accepts は、新しい serve が受け取れるもの（app/core/server の handoverMsg.Accepts）。
func (m *Manager) Collect(fds *unixsock.FDList, accepts []string) (Handover, error) {
	st := Handover{Apps: nil, Runs: nil}
	if err := m.collectApps(&st, fds, accepts); err != nil {
		return st, err
	}
	err := m.collectRuns(&st, fds, accepts)
	return st, err
}

// Adopt は、渡されたものを受け取る。まだ動かさない。
func (m *Manager) Adopt(st Handover, ft *unixsock.FDTable) error {
	if err := m.adoptApps(&st, ft); err != nil {
		return err
	}
	return m.adoptRuns(&st, ft)
}

// Resume は、受け取ったものを動かし始める。
func (m *Manager) Resume() {
	for _, a := range m.all() {
		a.run()
	}
	m.startRuns()
}

// pauseApps は App の読み書きを止める。終わった App は、ペインを閉じ終えるまで待つ（ペインだけを次の serve に渡さないように）。
// 待つ間に始め直した App（apphost.AppAgainLine）も止める。
func (m *Manager) pauseApps(undo func(func())) error {
	frozen := map[*App]bool{}
	for {
		rest := slices.DeleteFunc(m.unsettled(), func(a *App) bool { return frozen[a] })
		if len(rest) == 0 {
			return nil
		}
		for _, a := range rest {
			frozen[a] = true
			undo(a.unfreeze)
			if err := a.freeze(); err != nil {
				return err
			}
		}
	}
}

// collectApps は、止めた App を渡す形にする。accepts は、新しい serve が受け取れるもの（app/core/server の handoverMsg.Accepts）。
func (m *Manager) collectApps(st *Handover, fds *unixsock.FDList, accepts []string) error {
	for _, a := range m.all() { // 止めている間に終わったものは、もう入っていない
		if !slices.Contains(accepts, AcceptsApps) {
			return ErrSuccessorNoApps
		}
		a.mu.Lock()
		h := Handed{
			Workspace: a.wsID, ID: a.id, PID: a.process.Pid, FD: -1, Stderr: -1,
			Queue: a.queue, Partial: a.partial, Received: a.received, ExitCode: new(a.exitCode), Gone: isClosed(a.gone),
			Unsaved: a.unsaved, Leaves: a.leaves, Again: a.again,
		}
		a.mu.Unlock()
		var err error
		if h.FD, err = fds.Add(a.conn); err != nil {
			return fmt.Errorf("app %s: %w", a.id, err)
		}
		if a.stderr != nil {
			if h.Stderr, err = fds.Add(a.stderr); err != nil {
				return fmt.Errorf("app %s: %w", a.id, err)
			}
		}
		st.Apps = append(st.Apps, h)
	}
	return nil
}

// adoptApps は動いている App を受け取る。読み書きは resume で始める。
func (m *Manager) adoptApps(st *Handover, ft *unixsock.FDTable) error {
	for _, h := range st.Apps {
		conn, err := ft.UnixConn(h.FD, "app")
		if err != nil {
			return fmt.Errorf("app %s: %w", h.ID, err)
		}
		var stderr *os.File
		if h.Stderr >= 0 {
			if stderr, err = ft.Take(h.Stderr, "app stderr"); err != nil {
				conn.Close()
				return fmt.Errorf("app %s: %w", h.ID, err)
			}
		}
		p, err := os.FindProcess(h.PID)
		if err != nil {
			conn.Close()
			return fmt.Errorf("app %s: %w", h.ID, err)
		}
		a := newApp(m, h.Workspace, h.ID, conn, stderr, nil, p)
		a.queue, a.partial, a.received, a.unsaved, a.leaves = h.Queue, h.Partial, h.Received, h.Unsaved, h.Leaves
		a.again = h.Again
		if h.ExitCode != nil {
			a.exitCode = *h.ExitCode
		}
		if h.Gone {
			close(a.gone)
		}
		m.m[a.id] = a
	}
	return nil
}

// Release は、次の serve に渡した（または、受け取ったが動かさない）App と、App を待つプログラムの、こちらの fd を閉じる。どちらも
// 動き続ける。
func (m *Manager) Release() {
	for _, a := range m.all() {
		a.conn.Close()
		if a.stderr != nil {
			a.stderr.Close()
		}
	}
	for _, r := range m.allRuns() {
		r.conn.Close()
	}
}

func isClosed(c <-chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}
