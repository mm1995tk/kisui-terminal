package server

// 引き継ぎ（handover.go）で、ターミナルのペインと、その中のものを次の serve に渡す。

import (
	"fmt"
	"os"
	"slices"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// paneHandover は、ペインの表と、中のものを作り直すターミナル。
type paneHandover struct {
	panes *workspace.Panes
	terms apphost.Terminals
}

// pause は、ペインの中のものの出力を読むのを止める。
func (h paneHandover) pause(undo *undoList) error {
	for _, p := range h.panes.All() {
		if p.Prog.Handover == nil {
			return fmt.Errorf("the program of %s cannot be handed over", p.ID)
		}
		if err := p.Prog.Handover.Freeze(undo.add); err != nil {
			return err
		}
	}
	return nil
}

// collect はターミナル（リング・画面の状態の書き出し・生きていれば PTY の master）。
func (h paneHandover) collect(st *handoverState, fds *unixsock.FDList, _ []string) error {
	st.NextTerm = h.panes.LastID()
	for _, p := range h.panes.All() {
		x, fd := p.Prog.Handover.Collect(), -1
		if x.PTY != nil {
			var err error
			if fd, err = fds.Add(x.PTY); err != nil {
				return fmt.Errorf("terminal %s: %w", p.ID, err)
			}
		}
		st.Terms = append(st.Terms, handoverTerm{
			ID:         p.ID,
			PID:        x.PID,
			FD:         fd,
			Cwd:        x.Cwd,
			Workspace:  p.WorkspaceID,
			KeepOnExit: p.Keeps(),
			Token:      p.Token,
			Cols:       x.Cols,
			Rows:       x.Rows,
			Title:      x.Title,
			Name:       p.Name(),
			Ancestors:  p.Ancestors,
			Alive:      x.Alive,
			RingStart:  x.RingStart,
			Ring:       x.Ring,
			Sent:       x.Sent,
			Acked:      x.Acked,
			Screen:     x.Screen,
		})
	}
	slices.SortFunc(st.Terms, func(a, b handoverTerm) int { return workspace.TermIDNum(a.ID) - workspace.TermIDNum(b.ID) })
	return nil
}

// adopt はペインと、その中のものを作り直す。
func (h paneHandover) adopt(st *handoverState, ft *unixsock.FDTable) error {
	panes := make([]*workspace.Pane, 0, len(st.Terms))
	for _, ht := range st.Terms {
		t, err := h.adoptTerm(ht, ft)
		if err != nil {
			return fmt.Errorf("terminal %s: %w", ht.ID, err)
		}
		panes = append(panes, workspace.NewPane(ht.ID, ht.Workspace, ht.Token, ht.Name, ht.Ancestors, ht.KeepOnExit, t))
	}
	h.panes.Adopt(st.NextTerm, panes)
	return nil
}

// adoptTerm は、ペイン 1 つの中のものを作り直す。
func (h paneHandover) adoptTerm(ht handoverTerm, ft *unixsock.FDTable) (*apphost.Program, error) {
	var ptmx *os.File
	if ht.Alive {
		var err error
		if ptmx, err = ft.Take(ht.FD, "/dev/ptmx"); err != nil {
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
	for _, p := range h.panes.All() {
		if p.Prog.State().Alive {
			p.Prog.Handover.Resume()
		}
	}
}

func (h paneHandover) release() {
	for _, p := range h.panes.All() {
		p.Prog.Handover.Release()
	}
}
