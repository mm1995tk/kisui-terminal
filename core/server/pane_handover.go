package server

// 引き継ぎ（handover.go）で、ターミナルのペインと、その中のものを次の serve に渡す。

import (
	"fmt"
	"os"
	"slices"
	"sync"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// paneHandover は、ペインの表と、中のものを作り直すターミナル。
type paneHandover struct {
	panes *paneTable
	terms apphost.Terminals
}

// pause は、ペインの中のものの出力を読むのを止める。
func (h paneHandover) pause(undo *undoList) error {
	for _, p := range h.panes.all() {
		if p.prog.Handover == nil {
			return fmt.Errorf("the program of %s cannot be handed over", p.id)
		}
		if err := p.prog.Handover.Freeze(undo.add); err != nil {
			return err
		}
	}
	return nil
}

// collect はターミナル（リング・画面の状態の書き出し・生きていれば PTY の master）。
func (h paneHandover) collect(st *handoverState, fds *fdList, _ []string) error {
	h.panes.mu.Lock()
	st.NextTerm = h.panes.next
	h.panes.mu.Unlock()
	for _, p := range h.panes.all() {
		x, fd := p.prog.Handover.Collect(), -1
		if x.PTY != nil {
			var err error
			if fd, err = fds.add(x.PTY); err != nil {
				return fmt.Errorf("terminal %s: %w", p.id, err)
			}
		}
		st.Terms = append(st.Terms, handoverTerm{
			ID:         p.id,
			PID:        x.PID,
			FD:         fd,
			Cwd:        x.Cwd,
			Workspace:  p.wsID,
			KeepOnExit: p.keeps(),
			Token:      p.token,
			Cols:       x.Cols,
			Rows:       x.Rows,
			Title:      x.Title,
			Name:       p.getName(),
			Ancestors:  p.ancestors,
			Alive:      x.Alive,
			RingStart:  x.RingStart,
			Ring:       x.Ring,
			Sent:       x.Sent,
			Acked:      x.Acked,
			Screen:     x.Screen,
		})
	}
	slices.SortFunc(st.Terms, func(a, b handoverTerm) int { return termIDNum(a.ID) - termIDNum(b.ID) })
	return nil
}

// adopt はペインと、その中のものを作り直す。
func (h paneHandover) adopt(st *handoverState, ft *fdTable) error {
	h.panes.next = st.NextTerm
	for _, ht := range st.Terms {
		t, err := h.adoptTerm(ht, ft)
		if err != nil {
			return fmt.Errorf("terminal %s: %w", ht.ID, err)
		}
		h.panes.list[ht.ID] = &pane{
			id: ht.ID, wsID: ht.Workspace, token: ht.Token, ancestors: ht.Ancestors, prog: t,
			mu: sync.Mutex{}, name: ht.Name, keepOnExit: ht.KeepOnExit, standIn: false,
		}
	}
	return nil
}

// adoptTerm は、ペイン 1 つの中のものを作り直す。
func (h paneHandover) adoptTerm(ht handoverTerm, ft *fdTable) (*apphost.Program, error) {
	var ptmx *os.File
	if ht.Alive {
		var err error
		if ptmx, err = ft.take(ht.FD, "/dev/ptmx"); err != nil {
			return nil, err
		}
	}
	return h.terms.Adopt(ht.ID, apphost.TerminalHandover{
		Alive: ht.Alive, PID: ht.PID, Cwd: ht.Cwd, Title: ht.Title, Cols: ht.Cols, Rows: ht.Rows,
		PTY:       ptmx,
		RingStart: ht.RingStart,
		Ring:      ht.Ring,
		Sent:      ht.Sent,
		Acked:     ht.Acked,
		Screen:    ht.Screen,
	})
}

// resume は、引き継いだペインの中のものの出力を読み始める。
func (h paneHandover) resume() {
	h.panes.mu.Lock()
	defer h.panes.mu.Unlock()
	for _, p := range h.panes.list {
		if p.prog.State().Alive {
			p.prog.Handover.Resume()
		}
	}
}

func (h paneHandover) release() {
	for _, p := range h.panes.all() {
		p.prog.Handover.Release()
	}
}
