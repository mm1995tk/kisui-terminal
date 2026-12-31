package server

// App のペイン（app.*）を serve につなぐ所。App のプロセスは internal/apps が動かす。設計は docs/design/gui-protocol.md の「App のペイン」。

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/apps"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// envPath は、env（"NAME=値"）の PATH。無ければ空。
func envPath(env []string) string {
	for _, kv := range env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			return p
		}
	}
	return ""
}

// appTarget は `kisui open --app <name> <パス>` から、App のペインを作る（ID は付けない）。target は、あるファイルかフォルダか、
// あるフォルダの中のまだ無いファイルの絶対パス。開けるかは App が決める。path は、App に渡す PATH。
func (s *Server) appTarget(name, target, path string) (workspace.Extra, error) {
	if !slices.Contains(s.opts.Apps, name) {
		return workspace.Extra{}, fmt.Errorf("no such app: %q", name)
	}
	if !filepath.IsAbs(target) {
		return workspace.Extra{}, fmt.Errorf("not an absolute path: %s", target)
	}
	if _, err := os.Stat(apps.Dir(target)); err != nil {
		return workspace.Extra{}, err
	}
	return workspace.Extra{ID: "", Kind: workspace.KindApp, App: name, Path: target, Over: "", MIME: "", Size: 0, EnvPath: path, Ancestors: nil, Launch: nil}, nil
}

// appRequest は app.open・app.send。扱わないメソッドは handled == false。
func (ss *session) appRequest(req *rpc.Message) (res any, err error, handled bool) {
	switch req.Method {
	case "app.open", "app.send":
	default:
		return nil, nil, false
	}
	if err := ss.needHello(); err != nil {
		return nil, err, true
	}
	var p struct {
		extraParams
		Messages []json.RawMessage `json:"messages"` // app.send
		Field    *apps.Field       `json:"field"`    // app.open
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, invalidParams(err), true
	}
	field := p.WorkspaceID == "" // 欄は、どのワークスペースのものでもない
	var e workspace.Extra
	if !field {
		var ok bool
		if e, ok = ss.srv.ws.ExtraOf(p.WorkspaceID, p.ID); !ok || e.Kind != workspace.KindApp {
			return nil, rpc.Errorf(rpc.CodeNotFound, "no such app pane: %s", p.ID), true
		}
	}
	if req.Method == "app.open" {
		var a *apps.App
		var err error
		switch {
		case !field:
			a, err = ss.srv.apps.Open(p.WorkspaceID, e)
		case p.Field == nil:
			err = rpc.Errorf(rpc.CodeInvalidParams, "no workspace and no field")
		default:
			a, err = ss.srv.apps.OpenField(p.ID, *p.Field)
		}
		if err != nil {
			return nil, err, true
		}
		return a.View(ss.conn), nil, true
	}
	a := ss.srv.apps.Get(p.ID)
	if a == nil {
		return nil, rpc.Errorf(rpc.CodeNotFound, "the app is not running: %s", p.ID), true
	}
	if err := a.Send(p.Messages); err != nil {
		return nil, err, true
	}
	return struct{}{}, nil, true
}

// appNotify は app.ack・app.leave。
func (ss *session) appNotify(req *rpc.Message) {
	var p struct {
		extraParams
		Seq  int64 `json:"seq"`  // app.ack
		View int64 `json:"view"` // app.leave
	}
	if json.Unmarshal(req.Params, &p) != nil {
		return
	}
	a := ss.srv.apps.Get(p.ID)
	switch {
	case a == nil:
	case req.Method == "app.ack":
		a.Ack(ss.conn, p.Seq)
	case req.Method == "app.leave":
		ss.srv.apps.Leave(a, ss.conn, p.View)
	}
}

// appsDeps は、この serve を App を動かす所に渡す形にする。
func (s *Server) appsDeps() apps.Deps {
	return apps.Deps{Log: s.log, Names: s.opts.Apps, Panes: s.ws, Notify: s.notifyOwner, WhileServing: s.whileServing}
}

// appsHandover は、App と、App を待つプログラムの引き継ぎ（handoverPart）。
type appsHandover struct{ apps *apps.Manager }

func (h appsHandover) pause(undo *undoList) error { return h.apps.Pause(undo.add) }

func (h appsHandover) collect(st *handoverState, fds *unixsock.FDList, accepts []string) error {
	x, err := h.apps.Collect(fds, accepts)
	st.Apps, st.AppRuns = x.Apps, x.Runs
	return err
}

func (h appsHandover) adopt(st *handoverState, ft *unixsock.FDTable) error {
	return h.apps.Adopt(apps.Handover{Apps: st.Apps, Runs: st.AppRuns}, ft)
}

func (h appsHandover) resume()  { h.apps.Resume() }
func (h appsHandover) release() { h.apps.Release() }
