package server

// ペインの中のプログラムの頼みを受ける所（app/core/server/internal/commands）に、この serve ができることを渡す。

import (
	"context"
	"path/filepath"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/ctl"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/commands"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// primarySocketPath は serve-primary.rpc の場所（serve.rpc と同じディレクトリ）。
func (s *Server) primarySocketPath() string {
	return filepath.Join(filepath.Dir(s.opts.SocketPath), ctl.ServePrimaryName)
}

// personWait は、Window の前の人が決めることのある、ペインの中のコマンドの頼みの答えを待つ時間。コーディングエージェントがコマンドを待つ時間
// （2 分のものが多い）より短くして、時間切れを理由と一緒に返せるようにする（kisui db propose の dbProposeWait と同じ考え）。
const personWait = 90 * time.Second

// commandsDeps は、この serve を、頼みを受ける所に渡す形にする。
func (s *Server) commandsDeps() commands.Deps {
	h := commandsHost{s: s}
	return commands.Deps{
		Log:        s.log,
		SocketPath: s.primarySocketPath(),
		ServerID:   s.ServerID,
		ReachAll:   s.opts.PaneReachAll,
		Panes:      s.panes,
		Workspaces: s.ws,
		Apps:       s.apps,
		AppNames:   s.opts.Apps,
		ProgramOf:  s.programOf,
		Targets:    h,
		AppCommand: s.appCommand,
		Window:     h,
		PersonWait: personWait,
		Serving:    h,
	}
}

// commandsHost は、頼みを受ける所が使うこと（commands.Targets・commands.Window・commands.Serving）を、この serve で行う。
type commandsHost struct{ s *Server }

func (h commandsHost) File(path string) (workspace.Extra, error) { return h.s.paneTarget(path) }
func (h commandsHost) App(name, path, pathEnv string) (workspace.Extra, error) {
	return h.s.appTarget(name, path, pathEnv)
}
func (h commandsHost) Notify(method string, params any) bool { return h.s.notifyOwner(method, params) }
func (h commandsHost) Capabilities() ([]string, bool)        { return h.s.ownerCapabilities() }
func (h commandsHost) While(f func()) error                  { return h.s.serving(f) }
func (h commandsHost) WaitHandover() bool                    { return h.s.waitHandover() }
func (h commandsHost) HandedOver() bool                      { return h.s.isHandedOver() }

// appCommand は、App のコマンド（kisui db など）の頼み rq を行うもの。App のコマンドでなければ nil。
func (s *Server) appCommand(rq panecmd.Request) func(ctx context.Context) (panecmd.Reply, error) {
	b := s.backendOf(rq.Cmd, "-")
	if b == nil {
		return nil
	}
	return func(ctx context.Context) (panecmd.Reply, error) { return b.impl.Command(ctx, rq) }
}

// answerNotify は、serve の頼みへの Window の答えを、頼んだ所に渡す。いまの GUI（owner）のものだけを受ける。
func (ss *session) answerNotify(req *rpc.Message) {
	if ss.isSuperseded() || ss.needHello() != nil {
		return
	}
	if !ss.srv.commands.Answer(req.Method, req.Params) {
		ss.srv.backendAnswer(req)
	}
}

// paneRunReq は pane.run：別のマシンのペインから、GUI が中継した頼み。
func (ss *session) paneRunReq(req *rpc.Message) (any, error) {
	if err := ss.needHello(); err != nil {
		return nil, err
	}
	return ss.srv.commands.RunRelayed(req.Params)
}
