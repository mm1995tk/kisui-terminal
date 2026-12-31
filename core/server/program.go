package server

// ペインの中で動くもの（apphost.Program）のうち、ターミナルでない欄（extra.go）の分と、中が何かを問わずに見る所。
//
// 画像・動画・PDF のように、ファイルを映すだけの欄は、読むこと・送ること・始め直すこと・渡すことのどれもできない（次の serve は、
// ファイルを開き直す）。App のプロセス（apps.go）は、この serve が自分で始め直し（app.open）、渡す（apphandover.go）ので、
// ここには出さない。

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// programOf は、欄 e の中で動くもの。
func (s *Server) programOf(e extraPane) *apphost.Program {
	p := &apphost.Program{
		State: func() apphost.State {
			return apphost.State{Alive: true, PID: 0, Title: filepath.Base(e.Path), Folder: appDir(e.Path), Loses: apphost.LosesNothing}
		},
		ReadFolder: func() (string, bool) { return appDir(e.Path), true },
		End:        func() {},
		Discard:    func() {},
		Screen:     nil, Input: nil, Restart: nil, Handover: nil,
	}
	if e.Kind == kindApp {
		p.State = func() apphost.State { return s.apps.state(e) }
		p.End = func() { s.apps.close(e.ID) }
		p.Discard = p.End
	}
	return p
}

// programsIn は、ワークスペース wsID の全部のペイン（ターミナルでない欄も）の中で動くもの。
func (w *wsManager) programsIn(wsID string) []*apphost.Program {
	var out []*apphost.Program
	for _, p := range w.panes.in(wsID) {
		out = append(out, p.prog)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if st := w.reg[wsID]; st != nil {
		for _, e := range st.extras {
			out = append(out, w.contents.programOf(e))
		}
	}
	return out
}

// loses は、ワークスペース wsID を閉じると what を失うか。
func (w *wsManager) loses(wsID string, what apphost.Loss) bool {
	for _, p := range w.programsIn(wsID) {
		if p.State().Loses == what {
			return true
		}
	}
	return false
}
