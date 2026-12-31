package server

// 引き継ぎ（handover.go）で、動いている App（apps.go）を次の serve に渡す。App は動き続け、App に書き残したものと、読みかけの行も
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

	"github.com/mm1995tk/kisui-terminal/core/handover"
	"github.com/mm1995tk/kisui-terminal/core/internal/unixsock"
)

// acceptsApps は、handoverMsg.Accepts に入れる、動いている App（handoverState.Apps）を受け取れる印。
const acceptsApps = "apps"

// errSuccessorNoApps は、App が動いているのに、新しい serve が App を受け取れない（App を知らない版）とき。引き継ぐと、App の
// 保存していない編集が失われるので、引き継がずに動き続ける。
var errSuccessorNoApps = errors.New("the new kisui serve cannot take over the running apps")

// handoverApp は動いている App。
type handoverApp struct {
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
func (a *app) freeze() error {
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
func (a *app) unfreeze() {
	a.change(func() {
		a.frozen = false
		a.setDeadlines()
	})
}

// all は動いている App。
func (m *appManager) all() []*app {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.SortedFunc(maps.Values(m.m), func(a, b *app) int { return strings.Compare(a.id, b.id) })
}

// unsettled は、動いている App と、終わったがペインの後片付けが済んでいない App（leaving）。
func (m *appManager) unsettled() []*app {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.AppendSeq(slices.Collect(maps.Values(m.m)), maps.Keys(m.leaving))
}

func (m *appManager) pause(undo *undoList) error {
	if err := m.pauseApps(undo); err != nil {
		return err
	}
	return m.pauseRuns(undo)
}

func (m *appManager) collect(st *handoverState, fds *unixsock.FDList, accepts []string) error {
	if err := m.collectApps(st, fds, accepts); err != nil {
		return err
	}
	return m.collectRuns(st, fds, accepts)
}

func (m *appManager) adopt(st *handoverState, ft *unixsock.FDTable) error {
	if err := m.adoptApps(st, ft); err != nil {
		return err
	}
	return m.adoptRuns(st, ft)
}

func (m *appManager) resume() {
	for _, a := range m.all() {
		a.run()
	}
	m.startRuns()
}

// pauseApps は App の読み書きを止める。終わった App は、ペインを閉じ終えるまで待つ（ペインだけを次の serve に渡さないように）。
// 待つ間に始め直した App（AppAgainLine）も止める。
func (m *appManager) pauseApps(undo *undoList) error {
	frozen := map[*app]bool{}
	for {
		rest := slices.DeleteFunc(m.unsettled(), func(a *app) bool { return frozen[a] })
		if len(rest) == 0 {
			return nil
		}
		for _, a := range rest {
			frozen[a] = true
			undo.add(a.unfreeze)
			if err := a.freeze(); err != nil {
				return err
			}
		}
	}
}

// collectApps は、止めた App を渡す形にする。accepts は、新しい serve が受け取れるもの（handoverMsg.Accepts）。
func (m *appManager) collectApps(st *handoverState, fds *unixsock.FDList, accepts []string) error {
	for _, a := range m.all() { // 止めている間に終わったものは、もう入っていない
		if !slices.Contains(accepts, acceptsApps) {
			return errSuccessorNoApps
		}
		a.mu.Lock()
		h := handoverApp{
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
func (m *appManager) adoptApps(st *handoverState, ft *unixsock.FDTable) error {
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

// release は、次の serve に渡した（または、受け取ったが動かさない）App と、App を待つプログラムの、こちらの fd を閉じる。どちらも
// 動き続ける。
func (m *appManager) release() {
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
