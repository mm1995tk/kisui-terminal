package server

// ペインの中で動くもの（apphost.Program）のうち、ターミナルでない欄（extra.go）の分と、中が何かを問わずに見る所。
//
// 画像・動画・PDF のように、ファイルを映すだけの欄は、読むこと・送ること・始め直すこと・渡すことのどれもできない（次の serve は、
// ファイルを開き直す）。App のプロセス（internal/apps）は、この serve が自分で始め直し（app.open）、渡すので、
// ここには出さない。

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/apps"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// programOf は、欄 e の中で動くもの。
func (s *Server) programOf(e workspace.Extra) *apphost.Program {
	p := &apphost.Program{
		State: func() apphost.State {
			return apphost.State{Alive: true, PID: 0, Title: filepath.Base(e.Path), Folder: apps.Dir(e.Path), Loses: apphost.LosesNothing}
		},
		ReadFolder: func() (string, bool) { return apps.Dir(e.Path), true },
		End:        func() {},
		Discard:    func() {},
		Screen:     nil, Input: nil, Restart: nil, Handover: nil,
	}
	if e.Kind == workspace.KindApp {
		p.State = func() apphost.State { return s.apps.State(e) }
		p.End = func() { s.apps.Close(e.ID) }
		p.Discard = p.End
	}
	return p
}
