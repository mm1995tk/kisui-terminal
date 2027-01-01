package backend

// serve の引き継ぎ（core/server/handover.go）のうち、ターミナルの分：PTY を読むのを止め、状態を渡し、受け取って作り直す。

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/handover"
)

// Freeze は PTY を読む pump を止める。pump が無い（シェルが終わった）ターミナルはそのまま。
func (t *terminal) Freeze(undo func(func())) error {
	t.mu.Lock()
	done, ptmx := t.pumpDone, t.ptmx
	t.mu.Unlock()
	if done == nil || ended(done) {
		return nil
	}
	parked, release := t.pause.Request(func() { _ = ptmx.SetReadDeadline(time.Time{}) })
	undo(release)
	if err := ptmx.SetReadDeadline(handover.PastDeadline); err != nil {
		return fmt.Errorf("terminal %s: %w", t.id, err)
	}
	t.signalRoom() // 読みに行かずに GUI を待っている pump を起こす
	if !handover.WaitParked(parked, done) {
		return fmt.Errorf("terminal %s did not pause", t.id)
	}
	return nil
}

// Collect は、リング・画面の状態の書き出し・生きていれば PTY の master を、渡す形にする。
func (t *terminal) Collect() apphost.TerminalHandover {
	t.mu.Lock()
	h := apphost.TerminalHandover{
		Alive: t.alive, PID: t.pid, Cwd: t.cwd, Title: t.title, Cols: t.cols, Rows: t.rows,
		PTY:       nil,
		RingStart: 0,
		Ring:      nil,
		Sent:      t.sent,
		Acked:     t.acked,
		Screen:    nil,
	}
	h.RingStart, h.Ring = t.ringBytes(t.oldest(), t.total)
	if h.Alive {
		h.PTY = t.ptmx
	}
	res := t.feed.snapshot(snapshotScrollback)
	partial := bytes.Clone(t.partial.bytes())
	t.mu.Unlock()
	if r := <-res; r.err == nil {
		h.Screen = append(r.data, partial...)
	} else {
		t.mgr.log.Warn("handover: no screen state", "termId", t.id, "err", r.err)
	}
	return h
}

// Adopt は、受け取ったターミナルを作り直す。画面の状態は書き出しを新しいエミュレーターに書いて戻す。
// 動かし始めるのは Resume。
func (m *manager) Adopt(id string, h apphost.TerminalHandover) (*apphost.Program, error) {
	if h.Cols <= 0 || h.Rows <= 0 || h.RingStart < 0 || h.RingStart+int64(len(h.Ring)) < h.RingStart || h.Alive != (h.PTY != nil) {
		if h.PTY != nil {
			h.PTY.Close()
		}
		return nil, errors.New("bad state")
	}
	t := &terminal{
		mgr: m, id: id, pid: h.PID, prog: nil, cwd: h.Cwd,
		cols: h.Cols, rows: h.Rows, title: h.Title, alive: h.Alive,
		ring: make([]byte, ringSize), base: h.RingStart, total: h.RingStart,
		feed:    newScreenFeed(m.log, h.Rows, h.Cols),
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
		partial:   partialSeq{state: partialNone, osc: false, uploading: false, plain: 0, buf: nil},
		following: false,
		progress:  time.Time{},
		room:      make(chan struct{}, 1),
		pumpDone:  nil,
		pause:     handover.Pauser{},
	}
	t.ringAppend(h.Ring)
	t.sent = min(max(h.Sent, t.base), t.total)
	t.acked = min(max(h.Acked, t.base), t.total)
	if len(h.Screen) > 0 {
		t.feed.write(h.Screen)
		t.modes.feed(h.Screen) // 書き出しはモードを立てる列を含むので、送り方のモードも戻る
		t.partial.feed(h.Screen)
	}
	if !h.Alive {
		return m.add(t), nil
	}
	t.ptmx = pollable(h.PTY, m.log)
	// このサーバーの子ではないので、合図は pid に送り、終わりは PTY の EOF のあとプロセスが無くなるので知る。
	// Linux の os.FindProcess は pidfd を使うので、pid が使い回されても別のプロセスに合図しない。
	if p, err := os.FindProcess(h.PID); err == nil {
		t.process = p
	}
	return m.add(t), nil
}

func (t *terminal) Resume() { t.startPump() }

func (t *terminal) Release() {
	t.feed.close()
	if ptmx, _ := t.proc(); ptmx != nil {
		ptmx.Close()
	}
}

func (t *terminal) Reap() {
	t.mu.Lock()
	c, alive := t.cmd, t.alive
	t.mu.Unlock()
	if c != nil && alive {
		go func() { _ = c.Wait() }()
	}
}

// ended は、done（terminal.pumpDone）が閉じたか。
func ended(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}
