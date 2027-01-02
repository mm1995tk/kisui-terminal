package server

import (
	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/commands"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// 引き継ぎ（handover.go）で渡すものを、持ち主ごとに分ける。引き継ぐ状態を足すときは、その持ち主の handoverPart だけを直す
// （渡す形は handoverState）。

// handoverPart は、引き継ぐ状態の持ち主。
type handoverPart interface {
	// pause は、状態を変えるものを止める（古い serve）。閉じない。戻す処理は undo に足す
	pause(undo *undoList) error
	// collect は、止めた状態を渡す形にする（古い serve）。accepts は、新しい serve が受け取れるもの（handoverMsg.Accepts）
	collect(st *handoverState, fds *unixsock.FDList, accepts []string) error
	// adopt は、状態を受け取って作り直す（新しい serve）。まだ動かさない
	adopt(st *handoverState, ft *unixsock.FDTable) error
	// resume は、受け取ったものを動かし始める（新しい serve）
	resume()
	// release は、こちらの fd を閉じる（渡し終えた古い serve と、動かし始める前にやめた新しい serve）。中で動いているものに合図は送らない
	release()
}

// handoverParts は、引き継ぐ状態の持ち主の全部。どの段も、この順に呼ぶ：ワークスペースの一覧はペインから、待っているプログラムは
// ワークスペースから作るので、並べ替えない。
func (s *Server) handoverParts() []handoverPart {
	return []handoverPart{paneHandover{panes: s.panes, terms: s.terms}, commandsHandover{commands: s.commands}, workspaceHandover{ws: s.ws}, proxyHandover{table: s.proxy}, appsHandover{apps: s.apps}}
}

// commandsHandover は、ペインの中のプログラムの頼みを受ける待ち受け（serve-primary.rpc）の引き継ぎ（handoverPart）。
type commandsHandover struct{ commands *commands.Manager }

func (h commandsHandover) pause(undo *undoList) error { return h.commands.Pause(undo.add) }

func (h commandsHandover) collect(st *handoverState, fds *unixsock.FDList, _ []string) error {
	path, fd, ok, err := h.commands.Collect(fds)
	if ok {
		st.PrimaryPath, st.PrimaryLn = path, fd
	}
	return err
}

// adopt は serve-primary.rpc の待ち受けを受け取る。ペインの shj が名乗った接続（この serve は使わない）を渡す、
// 前の版の serve からなら、その接続は閉じる。
func (h commandsHandover) adopt(st *handoverState, ft *unixsock.FDTable) error {
	if st.PrimaryLn >= 0 {
		ln, err := ft.Listener(st.PrimaryLn, "serve-primary.rpc")
		if err != nil {
			return err
		}
		h.commands.Adopt(st.PrimaryPath, ln)
	}
	for _, l := range st.Links {
		c, err := ft.Conn(l.FD, "announced connection")
		if err != nil {
			return err
		}
		c.Close()
	}
	return nil
}

func (h commandsHandover) resume()  { h.commands.Resume() }
func (h commandsHandover) release() { h.commands.Release() }

// workspaceHandover は、ワークスペースの表の引き継ぎ（handoverPart）。
type workspaceHandover struct{ ws *workspace.Manager }

// pause は何もしない。ワークスペースを変える仕事は、opMu で止まっている。
func (workspaceHandover) pause(*undoList) error { return nil }

func (h workspaceHandover) collect(st *handoverState, _ *unixsock.FDList, _ []string) error {
	t := h.ws.Handover()
	st.NextWorkspace, st.NextExtra, st.Focus, st.Workspaces = t.Next, t.NextExtra, t.Focus, t.Workspaces
	return nil
}

func (h workspaceHandover) adopt(st *handoverState, _ *unixsock.FDTable) error {
	h.ws.Adopt(workspace.HandoverTable{Next: st.NextWorkspace, NextExtra: st.NextExtra, Focus: st.Focus, Workspaces: st.Workspaces})
	return nil
}

// resume は、引き継いだワークスペースの一覧を作る。
func (h workspaceHandover) resume() { h.ws.Recompute() }

// release は何もしない。ワークスペースは fd を持たない。
func (workspaceHandover) release() {}
