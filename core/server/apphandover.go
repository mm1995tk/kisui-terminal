package server

// 引き継ぎ（handover.go）で、動いている App（apps.go）を次の serve に渡す。App は動き続け、App に書き残したものと、読みかけの行も
// 渡すので、メッセージは抜けず、途中で切れもしない。

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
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
}

// freeze は読み書きを止める。止まらなければ error（読んだものを、遅い Window に送っている間など）。
func (a *app) freeze() error {
	a.change(func() { a.frozen = true })
	_ = a.conn.SetDeadline(pastDeadline)
	late := false
	t := time.AfterFunc(handoverPauseTimeout, func() { a.change(func() { late = true }) })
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
	_ = a.conn.SetDeadline(time.Time{})
	a.change(func() { a.frozen = false })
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

// pauseApps は App の読み書きを止める。終わった App は、ペインを閉じ終えるまで待つ（ペインだけを次の serve に渡さないように）。
func (s *Server) pauseApps(undo *undoList) error {
	for _, a := range s.apps.unsettled() {
		undo.add(a.unfreeze)
		if err := a.freeze(); err != nil {
			return err
		}
	}
	return nil
}

// collectApps は、止めた App を渡す形にする。accepts は、新しい serve が受け取れるもの（handoverMsg.Accepts）。
func (s *Server) collectApps(st *handoverState, fds *fdList, accepts []string) error {
	for _, a := range s.apps.all() { // 止めている間に終わったものは、もう入っていない
		if !slices.Contains(accepts, acceptsApps) {
			return errSuccessorNoApps
		}
		a.mu.Lock()
		h := handoverApp{
			Workspace: a.wsID, ID: a.id, PID: a.process.Pid, FD: -1, Stderr: -1,
			Queue: a.queue, Partial: a.partial, Received: a.received, ExitCode: new(a.exitCode),
		}
		a.mu.Unlock()
		var err error
		if h.FD, err = fds.add(a.conn); err != nil {
			return fmt.Errorf("app %s: %w", a.id, err)
		}
		if a.stderr != nil {
			if h.Stderr, err = fds.add(a.stderr); err != nil {
				return fmt.Errorf("app %s: %w", a.id, err)
			}
		}
		st.Apps = append(st.Apps, h)
	}
	return nil
}

// adoptApps は動いている App を受け取る。読み書きは startAdopted で始める。
func (s *Server) adoptApps(st *handoverState, ft *fdTable) error {
	for _, h := range st.Apps {
		conn, err := ft.unixConn(h.FD, "app")
		if err != nil {
			return fmt.Errorf("app %s: %w", h.ID, err)
		}
		var stderr *os.File
		if h.Stderr >= 0 {
			if stderr, err = ft.take(h.Stderr, "app stderr"); err != nil {
				conn.Close()
				return fmt.Errorf("app %s: %w", h.ID, err)
			}
		}
		p, err := os.FindProcess(h.PID)
		if err != nil {
			conn.Close()
			return fmt.Errorf("app %s: %w", h.ID, err)
		}
		a := newApp(s.apps, h.Workspace, h.ID, conn, stderr, nil, p)
		a.queue, a.partial, a.received = h.Queue, h.Partial, h.Received
		if h.ExitCode != nil {
			a.exitCode = *h.ExitCode
		}
		s.apps.m[a.id] = a
	}
	return nil
}

// reapApps は、渡した自分の子の App が終わったら刈り取る（reapShells と同じ）。
func (s *Server) reapApps() {
	for _, a := range s.apps.all() {
		if a.cmd != nil {
			go func() { _ = a.cmd.Wait() }()
		}
	}
}

// dropApps は、次の serve に渡した（または、受け取ったが動かさない）App の、こちらの fd を閉じる。App は動き続ける。
func (s *Server) dropApps() {
	for _, a := range s.apps.all() {
		a.conn.Close()
		if a.stderr != nil {
			a.stderr.Close()
		}
	}
}
