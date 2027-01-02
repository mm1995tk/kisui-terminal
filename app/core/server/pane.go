package server

// ターミナルのペインの中で動くもの（apphost.Terminals）との受け渡し。ペインの表は app/core/server/internal/workspace/pane.go。

import (
	"log/slog"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
)

// closePanes は、serve を止めるときに、全部のペインの中のものを終わらせ、終わるのを待つ。
func (s *Server) closePanes() {
	for _, p := range s.panes.Close() {
		p.Prog.Discard()
	}
	s.terms.Wait()
}

// terminalHost は apphost.TerminalHost。
type terminalHost struct{ s *Server }

func (h terminalHost) Log() *slog.Logger { return h.s.log }

func (h terminalHost) Notify(method string, params any) bool { return h.s.notifyOwner(method, params) }

func (h terminalHost) ConfiguredShell() string {
	_, sh := h.s.machineDefaults()
	return sh
}

func (h terminalHost) Exited(id string, old *apphost.Program, exit map[string]any) {
	// 終わったペインを閉じる。ワークスペースの最後のターミナルだったら、ワークスペース（画面ではターミナルのタブ）を閉じる
	// （kisui pane open のコマンドのペインは残す）
	h.s.ws.ProgramExited(id, old)
	h.s.notifyOwner("term.exit", exit)
	h.s.ws.Recompute()
	h.s.log.Info("term exited", "termId", id, "code", exit["code"])
}
