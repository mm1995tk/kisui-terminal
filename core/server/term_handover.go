package server

// 引き継ぎ（handover.go）のうち、ターミナルの分：PTY を読むのを止め、状態を渡し、受け取って作り直す。

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
)

// freeze は PTY を読む pump を止める。pump が無い（シェルが終わった）ターミナルはそのまま。
func (t *terminal) freeze(undo *undoList) error {
	t.mu.Lock()
	done, ptmx := t.pumpDone, t.ptmx
	t.mu.Unlock()
	if done == nil || isClosed(done) {
		return nil
	}
	parked, release := t.pause.request(func() { _ = ptmx.SetReadDeadline(time.Time{}) })
	undo.add(release)
	if err := ptmx.SetReadDeadline(pastDeadline); err != nil {
		return fmt.Errorf("terminal %s: %w", t.id, err)
	}
	if !waitParked(parked, done) {
		return fmt.Errorf("terminal %s did not pause", t.id)
	}
	return nil
}

// collect は、リング・画面の状態の書き出し・生きていれば PTY の master を、渡す形にする。
func (t *terminal) collect(fds *fdList) (handoverTerm, error) {
	t.mu.Lock()
	ht := handoverTerm{
		ID:         "",
		PID:        t.pid,
		FD:         -1,
		Cwd:        t.cwd,
		Workspace:  "",
		KeepOnExit: false,
		Token:      "",
		Cols:       t.cols,
		Rows:       t.rows,
		Title:      t.title,
		Name:       "",
		Ancestors:  nil,
		Alive:      t.alive,
		Sent:       t.sent,
		Acked:      t.acked,
		RingStart:  0,
		Ring:       nil,
		Screen:     nil,
	}
	ht.RingStart, ht.Ring = t.ringBytes(t.oldest(), t.total)
	ptmx := t.ptmx
	res := t.feed.snapshot(snapshotScrollback)
	t.mu.Unlock()
	if ht.Alive {
		var err error
		if ht.FD, err = fds.add(ptmx); err != nil {
			return handoverTerm{}, fmt.Errorf("terminal %s: %w", t.id, err)
		}
	}
	if r := <-res; r.err == nil {
		ht.Screen = r.data
	} else {
		t.mgr.srv.log.Warn("handover: no screen state", "termId", t.id, "err", r.err)
	}
	return ht, nil
}

// adopt は、受け取ったターミナルを作り直す。画面の状態は書き出しを新しいエミュレーターに書いて戻す。
// 動かし始めるのは resume。
func (m *termManager) adopt(ht handoverTerm, ft *fdTable) (*terminal, error) {
	if ht.Cols <= 0 || ht.Rows <= 0 || ht.RingStart < 0 || ht.RingStart+int64(len(ht.Ring)) < ht.RingStart {
		return nil, errors.New("bad state")
	}
	t := &terminal{
		mgr: m, id: ht.ID, pid: ht.PID, cwd: ht.Cwd,
		cols: ht.Cols, rows: ht.Rows, title: ht.Title, alive: ht.Alive,
		ring: make([]byte, ringSize), base: ht.RingStart, total: ht.RingStart,
		feed:    newScreenFeed(m.srv.log, ht.Rows, ht.Cols),
		ptmx:    nil,
		cmd:     nil,
		process: nil,
		sendMu:  sync.Mutex{},
		inputMu: sync.Mutex{},
		mu:      sync.Mutex{},
		sent:    0,
		acked:   0,
		osc:     oscScan{state: 0, buf: nil},
		modes: modeScan{
			state:          0,
			priv:           false,
			bad:            false,
			params:         nil,
			bracketedPaste: false,
			appCursor:      false,
		},
		pumpDone: nil,
		pause: pauser{
			mu:      sync.Mutex{},
			pausing: false,
			parked:  nil,
			resume:  nil,
		},
	}
	t.ringAppend(ht.Ring)
	t.sent = min(max(ht.Sent, t.base), t.total)
	t.acked = min(max(ht.Acked, t.base), t.total)
	if len(ht.Screen) > 0 {
		t.feed.write(ht.Screen)
		t.modes.feed(ht.Screen) // 書き出しはモードを立てる列を含むので、送り方のモードも戻る
	}
	if !ht.Alive {
		return t, nil
	}
	f, err := ft.take(ht.FD, "/dev/ptmx")
	if err != nil {
		t.feed.close()
		return nil, err
	}
	t.ptmx = pollable(f, m.srv.log)
	// このサーバーの子ではないので、合図は pid に送り、終わりは PTY の EOF のあとプロセスが無くなるので知る。
	// Linux の os.FindProcess は pidfd を使うので、pid が使い回されても別のプロセスに合図しない。
	if p, err := os.FindProcess(ht.PID); err == nil {
		t.process = p
	}
	return t, nil
}

func (t *terminal) resume() { t.startPump() }

func (t *terminal) release() {
	t.feed.close()
	if ptmx, _ := t.proc(); ptmx != nil {
		ptmx.Close()
	}
}

func (t *terminal) reap() {
	t.mu.Lock()
	c, alive := t.cmd, t.alive
	t.mu.Unlock()
	if c != nil && alive {
		go func() { _ = c.Wait() }()
	}
}
