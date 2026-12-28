package server

// ターミナルのペインを足す・始め直す・閉じる。どこに・どのシェルを・どの環境変数で始めるかは、ここ（本体）が決め、
// PTY とプロセスは中のもの（apphost.Program。apps/terminal）が持つ。

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

type termCreateParams struct {
	WorkspaceID string `json:"workspaceId"`
	Cols        int    `json:"cols"`
	Rows        int    `json:"rows"`
	// Shell は始めるシェル（shell.go）。無ければ、ワークスペースが覚えているシェル
	Shell *string           `json:"shell"`
	Env   map[string]string `json:"env"`
	// Split は足す場所。無ければ Window が決める
	Split *splitParams `json:"split,omitempty"`
	// Dir は始めるフォルダ（Workspace context のパスを、今のタブのペインで開く。#610。CapTermCreateDir）。あれば、分けるペインの cwd を
	// 使わず、このフォルダでだけ始める。~ と ~/x はこのマシンのホーム。絶対パスのフォルダでなければ、ペインを足さずに断る
	// （workspace.create の requireDir と同じ確かめ。shell.go の requiredDir）
	Dir *string `json:"dir"`
	// Proxy は、このペインの通信を、このペインだけのプロキシに通して始める印（proxy.go。CapProxyPane）
	Proxy bool `json:"proxy"`
}

// splitParams は term.create の split：欄 Target を Dir（"right"・"down"・"left"・"up"）に分けて、新しい欄を足す。
type splitParams struct {
	Target string `json:"target"`
	Dir    string `json:"dir"`
}

// Window が大きさを知らせるまでの、ターミナルの桁数と行数。
const (
	startCols = 80
	startRows = 24
)

// paneStart は新しいターミナルの始め方。
type paneStart struct {
	// id は、作り直すペインの id（止まる前のもの。workspace_store.go）。空・使えない形・もうあるものなら、新しい番号を振る
	id         string
	cols, rows int
	dir        string // 始めるフォルダ
	shell      string // 始めるシェル（実行できるファイルの絶対パス）。空なら、ワークスペースが覚えているシェル（shell.go）
	env        []string
	wsID       string
	argv       []string // 空でなければ、シェルの代わりに動かすコマンド（kisui pane split・kisui pane open のコマンド）
	// keepOnExit は、終わってもペインを閉じず、出力を残す印（pane.keepOnExit）。付けるのは呼ぶ側で、kisui pane open の
	// コマンドのペインだけ（wsManager.createLocked）。付けなければ、終わるとペインを閉じる（シェルと、kisui pane split のコマンド）
	keepOnExit bool
	name       string // 欄の名前（kisui pane split --name）。呼ぶ側が nameMu を持って、重ならないことを確かめておく
	// ancestors は、このペインを作ったペインの系譜（panereach.go。人が Window で開いたペインは空）
	ancestors []paneOrigin
	// proxy は、シェルの通信を、このペインだけのプロキシに通す印（proxy.go）
	proxy bool
}

// startPane はシェルを始めてターミナルのペインを足す。ワークスペースの一覧は作り直さない（呼ぶ側がする）。
func (s *Server) startPane(a paneStart) (*pane, error) {
	if fi, err := os.Stat(a.dir); err != nil || !fi.IsDir() {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "cwd is not a directory: %s", a.dir)
	}
	sh := a.shell
	if sh == "" {
		sh = s.ws.rememberedShell(a.wsID)
	}
	return s.panes.add(a.id, func(id string) (*pane, error) { return s.launchPane(id, sh, a) })
}

// paneEnv は、ペイン id で始めるプログラムに渡す環境変数。始めるとき（launchPane）と始め直すとき（restartPane）で同じものを渡す。
// extra は term.create などで頼まれた分（同じ名前なら、プロキシの分より勝つ）。token は kisui のコマンドを通す秘密（pane.token）。
func (s *Server) paneEnv(id, wsID, token string, extra []string) []string {
	env := append(s.proxy.envFor(id), extra...)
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

// launchPane は、シェル sh（a.argv があれば、そのコマンド）を始めて、ペイン id を作る。paneTable.mu を持って呼ぶ（paneTable.add）。
func (s *Server) launchPane(id, sh string, a paneStart) (*pane, error) {
	// プロキシに通すペイン（proxy.go。#409）には、プロキシと認証局の環境変数を渡す（paneEnv）
	if a.proxy {
		if _, err := s.proxy.start(paneScopePrefix+id, id); err != nil {
			return nil, err
		}
	}
	started := false
	defer func() {
		if !started {
			s.proxy.closeTerm(id)
		}
	}()
	token, err := newPaneToken()
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "pane token: %v", err)
	}
	env := s.paneEnv(id, a.wsID, token, a.env)
	// kisui 自身のフォルダも PATH に足す（Nix のように kisui が PATH に無い配り方でも打てるように）。
	dirs := lookupPaneDirs()
	t, err := s.terms.Start(id, apphost.TerminalOptions{
		Shell: sh, Argv: a.argv, Dir: a.dir, Env: withKisuiPath(env, dirs), Tools: dirs.tools(), Cols: a.cols, Rows: a.rows,
	})
	if err != nil {
		return nil, err
	}
	started = true
	s.log.Info("term created", "termId", id, "pid", t.State().PID, "shell", sh, "command", len(a.argv) > 0, "cwd", a.dir, "workspace", a.wsID, "keepOnExit", a.keepOnExit)
	return &pane{
		id: id, wsID: a.wsID, token: token, ancestors: a.ancestors, prog: t,
		mu: sync.Mutex{}, name: a.name, keepOnExit: a.keepOnExit, standIn: false,
	}, nil
}

// startDirFor は、term.create で足すペインを始めるフォルダ。ワークスペースが無ければ not_found。
//   - p.Dir がある（#610）：そのフォルダでだけ始める。絶対パスのフォルダでなければ、ほかのフォルダでは始めずに断る（shell.go の requiredDir）。
//   - 無い：分けるペイン target（split.target）のシェルの cwd。split が無い（古い Window）・ターミナルでないペインを分けるときは、
//     フォーカスしているペインの cwd（focus.go の paneDir）。
func (s *Server) startDirFor(p termCreateParams, target string) (string, *rpc.Error) {
	if p.Dir != nil {
		if !s.ws.has(p.WorkspaceID) {
			return "", rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", p.WorkspaceID)
		}
		return requiredDir(*p.Dir)
	}
	dir, ok := s.ws.paneDir(p.WorkspaceID, target)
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
	var want splitParams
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
	// 足す場所を決めるのと作るのを、recompute と同じロックで 1 つずつにする
	s.ws.recomputeMu.Lock()
	defer s.ws.recomputeMu.Unlock()
	place, perr := s.ws.planSplit(p.WorkspaceID, want.Target, want.Dir)
	if perr != nil {
		code := rpc.CodeBusy
		switch {
		case errors.Is(perr, errNoWorkspace), errors.Is(perr, errNoPane):
			code = rpc.CodeNotFound
		case errors.Is(perr, errBadDir):
			code = rpc.CodeInvalidParams
		}
		return nil, rpc.Errorf(code, "%v", perr)
	}
	sh, serr := s.ws.shellFor(p.WorkspaceID, p.Shell)
	if serr != nil {
		return nil, serr
	}
	n, err := s.startPane(paneStart{
		id:         "",
		cols:       p.Cols,
		rows:       p.Rows,
		dir:        dir,
		shell:      sh,
		env:        env,
		wsID:       p.WorkspaceID,
		argv:       nil,
		keepOnExit: false,
		name:       "",
		ancestors:  nil,
		proxy:      p.Proxy,
	})
	if err != nil {
		return nil, err
	}
	s.ws.rememberShell(p.WorkspaceID, p.Shell)
	s.ws.placePane(p.WorkspaceID, n.id, place)
	s.ws.recomputeLocked()
	st := n.prog.State()
	return map[string]any{"termId": n.id, "pid": st.PID, "cwd": st.Folder}, nil
}

// closePanesIn はワークスペースのターミナルを全部終わらせて忘れる。
func (s *Server) closePanesIn(wsID string) {
	for _, p := range s.panes.removeIn(wsID) {
		s.forget(p)
	}
}

// forget は、表から外したペイン p の中のものを終わらせる。
func (s *Server) forget(p *pane) {
	s.proxy.closeTerm(p.id)
	p.prog.Discard()
}

// restartPane は term.restart。プロセスが終わっても残したペイン（keepOnExit）に新しいシェルを始める（termId はそのまま）。フォルダは、
// そのペインの最後の cwd。shell は Window が渡したシェル（nil なら渡していない。shell.go）。残したペインでなければ断る
// （ほかのペインは、終わると serve が閉じるので、始め直すものが無い）。
func (s *Server) restartPane(p *pane, shell *string) (any, error) {
	wsID, keep, st := p.wsID, p.keeps(), p.prog.State()
	dir := st.Folder
	if st.Alive {
		return nil, rpc.Errorf(rpc.CodeBusy, "the shell is still running: %s", p.id)
	}
	if !keep || p.prog.Restart == nil {
		return nil, rpc.Errorf(rpc.CodeDenied, "only a pane kept after its command ended can be restarted: %s", p.id)
	}
	if !s.ws.has(wsID) {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", wsID)
	}
	if fi, err := os.Stat(dir); dir == "" || err != nil || !fi.IsDir() {
		// フォルダが無くなっていたら、start_dir（それも無ければ ~）で始める。
		dir = s.ws.startDir()
	}
	sh, serr := s.ws.shellFor(wsID, shell)
	if serr != nil {
		return nil, serr
	}
	if err := s.panes.whileIn(p, func() error {
		dirs := lookupPaneDirs()
		cols, rows := p.size()
		var err error
		if st, err = p.prog.Restart.Start(apphost.TerminalOptions{
			Shell: sh, Argv: nil, Dir: dir, Env: withKisuiPath(s.paneEnv(p.id, wsID, p.token, nil), dirs), Tools: dirs.tools(), Cols: cols, Rows: rows,
		}); err != nil {
			return err
		}
		// 始めたのはシェル。終わればペインを閉じる。alive のあとに外す（wsManager.programExited は、印・alive の順に見る）
		p.setKeep(false)
		return nil
	}); err != nil {
		return nil, err
	}
	s.ws.recomputeMu.Lock()
	s.ws.rememberShell(wsID, shell)
	s.ws.recomputeMu.Unlock()
	s.log.Info("term restarted", "termId", p.id, "pid", st.PID, "cwd", dir)
	return map[string]any{"pid": st.PID, "cwd": st.Folder}, nil
}

// dropPane はターミナルを終わらせて忘れる（term.close と欄を閉じるときで同じ）。呼ぶ側が一覧を作り直す。
// ワークスペースの最後のターミナルかどうかは見ない（見るのは wsManager.closeTerminal）。
func (s *Server) dropPane(id string) {
	if p := s.panes.remove(id); p != nil {
		s.forget(p)
	}
}

// termInfo は term.list の 1 つ分。
func termInfo(p *pane) map[string]any {
	st := p.prog.State()
	cols, rows := p.size()
	return map[string]any{
		"termId": p.id, "pid": st.PID, "cwd": st.Folder, "workspaceId": p.wsID,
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

func termNum(m map[string]any) int { return termIDNum(m["termId"].(string)) }

func termIDNum(id string) int {
	var n int
	fmt.Sscanf(id, "t%d", &n)
	return n
}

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
		all := s.panes.all()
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
	p, err := s.panes.get(q.TermID)
	if err != nil {
		return nil, err
	}
	if req.Method == "term.restart" {
		return s.restartPane(p, q.Shell)
	}
	if q.KeepRunning && p.prog.State().Loses == apphost.LosesRunning {
		return nil, busyError(reasonRunning)
	}
	s.ws.closeTerminal(p.id)
	return struct{}{}, nil
}

// termNotify は term.ack を受ける。
func (ss *session) termNotify(req *rpc.Message) {
	if req.Method != "term.ack" || ss.isSuperseded() || ss.needHello() != nil {
		return
	}
	ss.srv.terms.Ack(req.Params)
}
