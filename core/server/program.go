package server

// ペインの中で動くもの（apphost.Program）のうち、ターミナルでない欄（extra.go）の分と、中が何かを問わずに見る所。
//
// 画像・動画・PDF のように、ファイルを映すだけの欄は、読むこと・送ること・始め直すこと・渡すことのどれもできない（次の serve は、
// ファイルを開き直す）。App のプロセス（apps.go）は、この serve が自分で始め直し（app.open）、渡す（apphandover.go）ので、
// ここには出さない。

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// programOf は、欄 e の中で動くもの。
func (s *Server) programOf(e workspace.Extra) *apphost.Program {
	p := &apphost.Program{
		State: func() apphost.State {
			return apphost.State{Alive: true, PID: 0, Title: filepath.Base(e.Path), Folder: appDir(e.Path), Loses: apphost.LosesNothing}
		},
		ReadFolder: func() (string, bool) { return appDir(e.Path), true },
		End:        func() {},
		Discard:    func() {},
		Screen:     nil, Input: nil, Restart: nil, Handover: nil,
	}
	if e.Kind == workspace.KindApp {
		p.State = func() apphost.State { return s.apps.state(e) }
		p.End = func() { s.apps.close(e.ID) }
		p.Discard = p.End
	}
	return p
}
