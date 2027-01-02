package server

// ワークスペースの表（app/core/server/internal/workspace）に、この serve ができることを渡す。表は Server を知らず、workspace.Deps に書いたことだけを頼む。

import (
	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// workspace.Deps は、この serve をワークスペースの表に渡す形にする。
func (s *Server) wsDeps() workspace.Deps {
	return workspace.Deps{
		Log:      s.log,
		Panes:    s.panes,
		Shells:   s.terms,
		Contents: workspaceHost{s: s},
		Window:   workspaceHost{s: s},
		Serving:  workspaceHost{s: s},
		DefaultDir: func() string {
			d, _ := s.machineDefaults()
			return d
		},
		StatePath:   s.opts.StatePath,
		CwdInterval: s.opts.CwdInterval,
	}
}

// workspaceHost は、ワークスペースの表が頼むこと（workspace.Contents・workspace.Window・workspace.Serving）を、この serve で行う。
type workspaceHost struct{ s *Server }

func (h workspaceHost) StartPane(a workspace.PaneStart) (*workspace.Pane, error) {
	return h.s.startPane(a)
}
func (h workspaceHost) DropPane(id string)                           { h.s.dropPane(id) }
func (h workspaceHost) ReleaseWorkspace(wsID string)                 { h.s.releaseWorkspace(wsID) }
func (h workspaceHost) ProgramOf(e workspace.Extra) *apphost.Program { return h.s.programOf(e) }
func (h workspaceHost) CloseApp(id string)                           { h.s.apps.Close(id) }
func (h workspaceHost) KnownExtras(extras []workspace.Extra) []workspace.Extra {
	return h.s.knownExtras(extras)
}
func (h workspaceHost) Reopen(p workspace.SavedExtra) (workspace.Extra, error) { return h.s.reopen(p) }
func (h workspaceHost) NotifyOwner(method string, params any) bool {
	return h.s.notifyOwner(method, params)
}
func (h workspaceHost) NeedWindow() error     { return h.s.needWindow() }
func (h workspaceHost) WindowTakesBare() bool { return h.s.windowTakesBare() }
func (h workspaceHost) IsClosed() bool        { return h.s.isClosed() }
func (h workspaceHost) WhileServing(f func()) { h.s.whileServing(f) }

// needWindow は、Window がつながっていなければ、その理由のエラー。ペインを足す頼み（kisui pane split・kisui open）は、
// 並びを持つ Window への頼みなので、つながっていなければ、ペインを作らずに断る。
func (s *Server) needWindow() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.owner == nil {
		return &apphost.CommandError{Code: panecmd.CodeNoWindow, Msg: apphost.ErrNoWindow.Error()}
	}
	return nil
}
