package server

// ターミナルの中のプログラムが、そのターミナルの場所に App を出させる頼み（ctl.AppRequest）。設計は docs/design/gui-protocol.md の
// 「ターミナルの場所に出す App」。
//
//   - App のペインは、ほかの App と同じ workspace.Extra で、どのターミナルを覆うか（Over）を持つ。並びには足さない（Window は、Over の
//     ターミナルの場所に App を出し、ターミナルは隠す）。
//   - 頼んだプログラムは、App のペインが無くなるまで、接続を開いたまま待つ。無くなったら、終わり方（ctl.AppResult）を書いて閉じる。
//   - 待っているプログラムが先に終わったら（ターミナルを閉じた・止められた）、接続が切れるので、App を終わらせる。

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/apps"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// CapAppOver は、Window が session.hello の capabilities に入れる、ターミナルの場所に App を出せる（ExtraPane.over を知っている）印。
const CapAppOver = "app.over"

// errOtherSession は、頼んだプログラムの端末が、覆うターミナルではないとき。そのターミナルの中で別の端末（PTY）を開いた
// プログラム（script・Neovim の中のターミナル・コーディングエージェント）の中か、ほかのペインで動いている。
var errOtherSession = errors.New("the program runs in another terminal than the one of the pane")

// appConn は ctl.AppRequest 1 つを受けて、App のペインが無くなるか、頼んだプログラムが終わるまで、接続 c を受け持つ。
func (s *Server) appConn(c net.Conn, line []byte) {
	var rq ctl.AppRequest
	if err := json.Unmarshal(line, &rq); err != nil {
		writeLine(c, ctl.AppReply{OK: false, Error: err.Error()})
		return
	}
	s.opMu.RLock() // 引き継ぎ（handover.go）の間は待つ
	r, err := s.startAppRun(c, rq)
	s.opMu.RUnlock()
	if err != nil {
		writeLine(c, ctl.AppReply{OK: false, Error: err.Error()})
		return
	}
	s.apps.Follow(r)
}

// startAppRun は、rq の App を始めて Window に出させ、OK の返事を書く。opMu の読みロックを持って呼ぶ。
func (s *Server) startAppRun(c net.Conn, rq ctl.AppRequest) (*apps.Run, error) {
	if s.isHandedOver() {
		return nil, errHandedOver
	}
	if !slices.Contains(s.opts.Apps, rq.App) {
		return nil, fmt.Errorf("no such app: %q", rq.App)
	}
	if fi, err := os.Stat(rq.Cwd); err != nil || !fi.IsDir() || !filepath.IsAbs(rq.Cwd) {
		return nil, fmt.Errorf("not an absolute path of a folder: %q", rq.Cwd)
	}
	caps, ok := s.ownerCapabilities()
	if !ok {
		return nil, errNoWindow
	}
	if !slices.Contains(caps, CapAppOver) {
		return nil, errWindowTooOld
	}
	e := workspace.Extra{
		ID: "", Kind: workspace.KindApp, App: rq.App, Path: rq.Cwd, Over: rq.TermID, MIME: "", Size: 0, EnvPath: "", Ancestors: nil,
		Launch: &workspace.AppLaunch{Args: rq.Args, Dir: rq.Cwd, Env: launchEnv(rq.Env)},
	}
	return s.runOver(c, e)
}

// launchEnv は、頼んだプログラムの環境変数 env のうち、App に渡すもの。そのターミナルで名乗るためのもの（ctl.EnvGUIPrimary）は、
// App が始めたプログラムが使えないように外す。
func launchEnv(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		k, _, ok := strings.Cut(kv, "=")
		return !ok || k == "" || k == ctl.EnvGUIPrimary || strings.ContainsRune(kv, 0)
	})
}

// runOver は、ターミナル e.Over の場所に出す App のペイン e を足して、App を始める。始められなければ、ペインを外す。
// c は頼んだプログラムとの接続で、プログラムは、そのターミナルのシェルのセッションにいなければならない（unixsock.PeerSession）。
func (s *Server) runOver(c net.Conn, e workspace.Extra) (*apps.Run, error) {
	p, err := s.panes.Get(e.Over)
	if err != nil {
		return nil, err
	}
	over := p.Prog.State()
	if !over.Alive {
		return nil, errNotAPane
	}
	if sid, err := unixsock.PeerSession(c); err != nil {
		return nil, fmt.Errorf("the session of the asking program: %w", err)
	} else if sid != over.PID {
		return nil, errOtherSession
	}
	var r *apps.Run
	err = s.ws.AddOver(p.WorkspaceID, e, func(e workspace.Extra) (err error) {
		r, err = s.apps.StartRun(p.WorkspaceID, e, c)
		return err
	})
	if err != nil {
		return nil, err
	}
	r.Listed()
	return r, nil
}

func writeLine(c net.Conn, v any) {
	b, _ := json.Marshal(v)
	_, _ = c.Write(append(b, '\n'))
}
