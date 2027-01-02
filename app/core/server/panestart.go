package server

// ターミナルのペインを足す・始め直す・閉じる。どこに・どのシェルを・どの環境変数で始めるかは、ここ（本体）が決め、
// PTY とプロセスは中のもの（apphost.Program）が持つ。

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/ctl"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/install"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

type termCreateParams struct {
	WorkspaceID string `json:"workspaceId"`
	Cols        int    `json:"cols"`
	Rows        int    `json:"rows"`
	// Shell は始めるシェル（shell.go）。無ければ、ワークスペースが覚えているシェル
	Shell *string           `json:"shell"`
	Env   map[string]string `json:"env"`
	// Split は足す場所。無ければ Window が決める
	Split *workspace.SplitParams `json:"split,omitempty"`
	// Dir は始めるフォルダ（Workspace context のパスを、今のタブのペインで開く。#610。CapTermCreateDir）。あれば、分けるペインの cwd を
	// 使わず、このフォルダでだけ始める。~ と ~/x はこのマシンのホーム。絶対パスのフォルダでなければ、ペインを足さずに断る
	// （workspace.create の requireDir と同じ確かめ。workspace.RequiredDir）
	Dir *string `json:"dir"`
	// Proxy は、このペインの通信を、このペインだけのプロキシに通して始める印（proxy.go。CapProxyPane）
	Proxy bool `json:"proxy"`
}

// startPane はシェルを始めてターミナルのペインを足す。ワークスペースの一覧は作り直さない（呼ぶ側がする）。
func (s *Server) startPane(a workspace.PaneStart) (*workspace.Pane, error) {
	if fi, err := os.Stat(a.Dir); err != nil || !fi.IsDir() {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "cwd is not a directory: %s", a.Dir)
	}
	return s.panes.Add(a.ID, func(id string) (*workspace.Pane, error) { return s.launchPane(id, a) })
}

// paneEnv は、ペイン id で始めるプログラムに渡す環境変数。始めるとき（launchPane）と始め直すとき（restartPane）で同じものを渡す。
// extra は term.create などで頼まれた分（同じ名前なら、プロキシの分より勝つ）。token は kisui のコマンドを通す秘密（workspace.Pane.Token）。
func (s *Server) paneEnv(id, wsID, token string, extra []string) []string {
	env := append(s.proxy.PaneEnv(id), extra...)
	// ペインの中の shj のために、すべての欄に渡す（docs/protocol.md。値はその欄の id。KISUI_PANE と同じ）。
	env = append(slices.Clone(env), ctl.EnvGUIPrimary+"="+id)
	if wsID != "" {
		// 同じワークスペースのどのターミナルの shj のコマンドも、そのワークスペースのエディタに届くように。
		env = append(env, ctl.EnvGUIWorkspace+"="+wsID)
	}
	// 欄の中のコマンド（kisui open など。panecmd）が serve に話しかけるための、ソケット・ターミナルの id・秘密。
	return append(env,
		panecmd.EnvSocket+"="+s.primarySocketPath(),
		panecmd.EnvPane+"="+id,
		panecmd.EnvToken+"="+token)
}

// launchPane は、シェル a.shell（a.argv があれば、そのコマンド）を始めて、ペイン id を作る。workspace.Panes.mu を持って呼ぶ（workspace.Panes.add）。
func (s *Server) launchPane(id string, a workspace.PaneStart) (*workspace.Pane, error) {
	// プロキシに通すペイン（proxy.go。#409）には、プロキシと認証局の環境変数を渡す（paneEnv）
	if a.Proxy {
		if err := s.proxy.StartPane(id); err != nil {
			return nil, err
		}
	}
	started := false
	defer func() {
		if !started {
			s.proxy.ClosePane(id)
		}
	}()
	token, err := newPaneToken()
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "pane token: %v", err)
	}
	env := s.paneEnv(id, a.WorkspaceID, token, a.Env)
	// kisui 自身のフォルダも PATH に足す（Nix のように kisui が PATH に無い配り方でも打てるように）。
	dirs := install.Lookup()
	t, err := s.terms.Start(id, apphost.TerminalOptions{
		Shell: a.Shell, Argv: a.Argv, Dir: a.Dir, Env: dirs.WithPath(env), Tools: dirs.Tools(), Cols: a.Cols, Rows: a.Rows,
	})
	if err != nil {
		return nil, err
	}
	started = true
	s.log.Info("term created", "termId", id, "pid", t.State().PID, "shell", a.Shell, "command", len(a.Argv) > 0, "cwd", a.Dir, "workspace", a.WorkspaceID, "keepOnExit", a.KeepOnExit)
	return workspace.NewPane(id, a.WorkspaceID, token, a.Name, a.Ancestors, a.KeepOnExit, t), nil
}

// startDirFor は、term.create で足すペインを始めるフォルダ。ワークスペースが無ければ not_found。
//   - p.Dir がある（#610）：そのフォルダでだけ始める。絶対パスのフォルダでなければ、ほかのフォルダでは始めずに断る（workspace.RequiredDir）。
//   - 無い：分けるペイン target（split.target）のシェルの cwd。split が無い（古い Window）・ターミナルでないペインを分けるときは、
//     フォーカスしているペインの cwd（workspace.Manager.PaneDir）。
func (s *Server) startDirFor(p termCreateParams, target string) (string, *rpc.Error) {
	if p.Dir != nil {
		if !s.ws.Has(p.WorkspaceID) {
			return "", rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", p.WorkspaceID)
		}
		return workspace.RequiredDir(*p.Dir)
	}
	dir, ok := s.ws.PaneDir(p.WorkspaceID, target)
	if !ok {
		return "", rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", p.WorkspaceID)
	}
	return dir, nil
}

// createPane は term.create。ワークスペースにターミナルのペインを足す。
func (s *Server) createPane(p termCreateParams) (any, error) {
	if p.Cols <= 0 || p.Rows <= 0 || p.Cols > apphost.MaxTerminalDim || p.Rows > apphost.MaxTerminalDim {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "cols and rows must be 1..%d", apphost.MaxTerminalDim)
	}
	var env []string
	for k, v := range p.Env {
		if k == "" || strings.ContainsAny(k, "=\x00") {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid env name: %q", k)
		}
		env = append(env, k+"="+v)
	}
	var want workspace.SplitParams
	if p.Split != nil {
		want = *p.Split
		if want.Target == "" {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "split.target is required")
		}
	}
	dir, derr := s.startDirFor(p, want.Target)
	if derr != nil {
		return nil, derr
	}
	n, err := s.ws.CreatePane(want, p.Shell, workspace.PaneStart{
		ID:          "",
		Cols:        p.Cols,
		Rows:        p.Rows,
		Dir:         dir,
		Shell:       "",
		Env:         env,
		WorkspaceID: p.WorkspaceID,
		Argv:        nil,
		KeepOnExit:  false,
		Name:        "",
		Ancestors:   nil,
		Proxy:       p.Proxy,
	})
	if err != nil {
		return nil, err
	}
	st := n.Prog.State()
	return map[string]any{"termId": n.ID, "pid": st.PID, "cwd": st.Folder}, nil
}

// releaseWorkspace は、閉じるワークスペース wsID のターミナルを全部終わらせて忘れ、そのワークスペースのプロキシを止める。
func (s *Server) releaseWorkspace(wsID string) {
	for _, p := range s.panes.RemoveIn(wsID) {
		s.forget(p)
	}
	s.proxy.CloseWorkspace(wsID)
}

// forget は、表から外したペイン p の中のものを終わらせる。
func (s *Server) forget(p *workspace.Pane) {
	s.proxy.ClosePane(p.ID)
	p.Prog.Discard()
}

// restartPane は term.restart。プロセスが終わっても残したペイン（keepOnExit）に新しいシェルを始める（termId はそのまま）。フォルダは、
// そのペインの最後の cwd。shell は Window が渡したシェル（nil なら渡していない。shell.go）。残したペインでなければ断る
// （ほかのペインは、終わると serve が閉じるので、始め直すものが無い）。
func (s *Server) restartPane(p *workspace.Pane, shell *string) (any, error) {
	wsID, keep, st := p.WorkspaceID, p.Keeps(), p.Prog.State()
	dir := st.Folder
	if st.Alive {
		return nil, rpc.Errorf(rpc.CodeBusy, "the shell is still running: %s", p.ID)
	}
	if !keep || p.Prog.Restart == nil {
		return nil, rpc.Errorf(rpc.CodeDenied, "only a pane kept after its command ended can be restarted: %s", p.ID)
	}
	if !s.ws.Has(wsID) {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", wsID)
	}
	if fi, err := os.Stat(dir); dir == "" || err != nil || !fi.IsDir() {
		// フォルダが無くなっていたら、start_dir（それも無ければ ~）で始める。
		dir = s.ws.StartDir()
	}
	sh, serr := s.ws.ShellFor(wsID, shell)
	if serr != nil {
		return nil, serr
	}
	if err := s.panes.WhileIn(p, func() error {
		dirs := install.Lookup()
		cols, rows := p.Size()
		var err error
		if st, err = p.Prog.Restart.Start(apphost.TerminalOptions{
			Shell: sh, Argv: nil, Dir: dir, Env: dirs.WithPath(s.paneEnv(p.ID, wsID, p.Token, nil)), Tools: dirs.Tools(), Cols: cols, Rows: rows,
		}); err != nil {
			return err
		}
		// 始めたのはシェル。終わればペインを閉じる。alive のあとに外す（workspace.Manager.ProgramExited は、印・alive の順に見る）
		p.SetKeep(false)
		return nil
	}); err != nil {
		return nil, err
	}
	s.ws.RememberShell(wsID, shell)
	s.log.Info("term restarted", "termId", p.ID, "pid", st.PID, "cwd", dir)
	return map[string]any{"pid": st.PID, "cwd": st.Folder}, nil
}

// dropPane はターミナルを終わらせて忘れる（term.close と欄を閉じるときで同じ）。呼ぶ側が一覧を作り直す。
// ワークスペースの最後のターミナルかどうかは見ない（見るのは workspace.Manager.CloseTerminal）。
func (s *Server) dropPane(id string) {
	if p := s.panes.Remove(id); p != nil {
		s.forget(p)
	}
}

// termInfo は term.list の 1 つ分。
func termInfo(p *workspace.Pane) map[string]any {
	st := p.Prog.State()
	cols, rows := p.Size()
	return map[string]any{
		"termId": p.ID, "pid": st.PID, "cwd": st.Folder, "workspaceId": p.WorkspaceID,
		"title": st.Title, "cols": cols, "rows": rows, "alive": st.Alive,
	}
}

func sortTerms(l []map[string]any) {
	for i := 1; i < len(l); i++ {
		for j := i; j > 0 && termNum(l[j]) < termNum(l[j-1]); j-- {
			l[j], l[j-1] = l[j-1], l[j]
		}
	}
}

func termNum(m map[string]any) int { return workspace.TermIDNum(m["termId"].(string)) }

// termRequest は term.* のうち返事のあるもの。ペインを足す・閉じる・始め直すのは本体が、ターミナルの中のことは
// 差し込まれたターミナル（apphost.Terminals）が行う。扱わないメソッドは handled == false。
func (ss *session) termRequest(req *rpc.Message) (res any, err error, handled bool) {
	switch req.Method {
	case "term.create", "term.list", "term.attach", "term.close", "term.restart", "term.resize", "term.input", "term.cd", "term.putFile":
	default:
		return nil, nil, false
	}
	if err := ss.needHello(); err != nil {
		return nil, err, true
	}
	s := ss.srv
	switch req.Method {
	case "term.create":
		var p termCreateParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err), true
		}
		res, err = s.createPane(p)
		return res, err, true
	case "term.list":
		all := s.panes.All()
		list := make([]map[string]any, 0, len(all))
		for _, p := range all {
			list = append(list, termInfo(p))
		}
		sortTerms(list)
		return map[string]any{"terms": list}, nil, true
	case "term.close", "term.restart":
		res, err = s.termPaneRequest(req)
		return res, err, true
	}
	res, err = s.terms.Request(req.Method, req.Params)
	return res, err, true
}

// termPaneRequest は、今あるペインを閉じる・始め直す要求（term.close・term.restart）。
func (s *Server) termPaneRequest(req *rpc.Message) (any, error) {
	var q struct {
		TermID string  `json:"termId"`
		Shell  *string `json:"shell"` // term.restart：始めるシェル（shell.go）
		// KeepRunning は、プログラムが動いていれば閉じずに断る印（term.close。人に確かめてから、この印を外して送り直す）
		KeepRunning bool `json:"keepRunning"`
	}
	if err := json.Unmarshal(req.Params, &q); err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err)
	}
	p, err := s.panes.Get(q.TermID)
	if err != nil {
		return nil, err
	}
	if req.Method == "term.restart" {
		return s.restartPane(p, q.Shell)
	}
	if q.KeepRunning && p.Prog.State().Loses == apphost.LosesRunning {
		return nil, workspace.BusyError(workspace.ReasonRunning)
	}
	s.ws.CloseTerminal(p.ID)
	return struct{}{}, nil
}

// termNotify は term.ack を受ける。
func (ss *session) termNotify(req *rpc.Message) {
	if req.Method != "term.ack" || ss.isSuperseded() || ss.needHello() != nil {
		return
	}
	ss.srv.terms.Ack(req.Params)
}

// newPaneToken はターミナルの秘密（128 ビットの乱数を 16 進で）。
func newPaneToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
