package commands

// 欄の中のコマンド（kisui open など）の頼み。設計は docs/design/gui-protocol.md の「ペインの中のコマンド」。
//
// kisui serve は、始めるどのターミナルにも、serve-primary.rpc の場所・ターミナルの id・そのターミナルだけの秘密を
// 環境変数で渡す（panecmd）。コマンドは serve-primary.rpc に 1 行の panecmd.Request を送り、1 行の panecmd.Reply を受ける。
// ほかの行（listen.go）とは、cmd があるかで分ける。ソケットは 0700 のディレクトリの中なので、ほかのユーザーは
// つなげない。同じユーザーでも、欄の外で始まったプロセスは秘密を知らないので断られる。

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/handover"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// paneCmdConn は panecmd.Request 1 つを受けて、panecmd.Reply を返す。
func (m *Manager) paneCmdConn(c net.Conn, line []byte) {
	var rq panecmd.Request
	if err := json.Unmarshal(line, &rq); err != nil {
		replyPaneCmd(c, panecmd.Reply{
			Error:  err.Error(),
			OK:     false,
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		return
	}
	if rq.Cmd == "mic" && !rq.Probe && rq.Machine == "" { // 録るあいだ音を書き続ける（mic.go）
		m.micConn(c, rq)
		return
	}
	var r panecmd.Reply
	var err error
	if handed := m.deps.Serving.While(func() { r, err = m.paneCmd(rq) }); handed != nil {
		err = handed
	}
	if l, ok := errors.AsType[*paneCmdLater](err); ok {
		// kisui update・kisui pane open・kisui tab は GUI の答えを待ち、App のコマンド（kisui db など）は DB につなぐことなどがある。どちらも長くかかることがあるので、
		// While の外で行う（引き継ぎが待っていても詰まらないように。GUI の答え update.result・pane.opened も引き継ぎを待つ）
		ctx, stop := untilClosed(c)
		r, err = l.run(ctx)
		stop()
	}
	if err != nil {
		r = failed(err)
	}
	replyPaneCmd(c, r)
}

// failed は、err で断る返事。
func failed(err error) panecmd.Reply {
	r := panecmd.Reply{
		Error:  err.Error(),
		OK:     false,
		Code:   "",
		ID:     "",
		Update: nil,
		Panes:  nil,
		Text:   "",
		DB:     nil,
		Result: nil,
	}
	if errors.Is(err, errNotAPane) {
		r.Code = panecmd.CodeNotInPane
	}
	if e, ok := errors.AsType[*apphost.CommandError](err); ok {
		r.Code = e.Code
	}
	return r
}

// untilClosed は、頼んだコマンドが接続 c を切ると終わる ctx を返す（コマンドが止められたら、その頼みのために
// 動かしている SQL や、GUI で待たせている問いをやめるため）。コマンドは頼みを 1 行送ったあとは何も送らないので、
// 読めたものは捨て、読めなくなったら切れたとみなす。stop は見張りをやめる（返事を書く前に呼ぶ）。
func untilClosed(c net.Conn) (ctx context.Context, stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	// 名乗りの 1 行を待つための期限（primaryConn）を外す。残すと、5 秒で「切れた」ことになってしまう
	_ = c.SetReadDeadline(time.Time{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 256)
		for {
			if _, err := c.Read(buf); err != nil {
				cancel()
				return
			}
		}
	}()
	return ctx, func() {
		// 読みを起こして見張りを終わらせる。書き（返事）の期限は変えない
		_ = c.SetReadDeadline(handover.PastDeadline)
		<-done
		cancel()
	}
}

func replyPaneCmd(c net.Conn, r panecmd.Reply) {
	r.OK = r.Error == ""
	b, _ := json.Marshal(r)
	_, _ = c.Write(append(b, '\n'))
}

// errNotAPane は、頼んだのがこの serve のターミナルの中でない（id か秘密が合わない）とき。
var errNotAPane = errors.New("not in a pane of this kisui-terminal")

// ペインの中のものができない頼み（apphost.Program の Screen・Input が nil）。
var (
	errNoScreen = errors.New("this pane has no text to read")
	errNoInput  = errors.New("this pane does not take text or keys")
)

// callingPane は、頼み rq の id と秘密が合う、生きているこの serve のターミナルのペイン。無ければ errNotAPane。
func (m *Manager) callingPane(rq panecmd.Request) (*workspace.Pane, error) {
	p, err := m.deps.Panes.Get(rq.Pane)
	if err != nil {
		return nil, errNotAPane
	}
	if p.Token == "" || subtle.ConstantTimeCompare([]byte(p.Token), []byte(rq.Token)) != 1 || !p.Prog.State().Alive || p.WorkspaceID == "" {
		return nil, errNotAPane
	}
	return p, nil
}

// paneCmd は rq を行う。rq の id と秘密が、生きているこの serve のターミナルのものでなければ断る。
func (m *Manager) paneCmd(rq panecmd.Request) (panecmd.Reply, error) {
	p, err := m.callingPane(rq)
	if err != nil {
		return panecmd.Reply{}, err
	}
	wsID := p.WorkspaceID
	if rq.Machine != "" { // 別のマシンのペイン（--machine）は、手元の GUI に中継させる（relay.go）
		return m.paneRelayStart(p, rq)
	}
	if run := m.deps.AppCommand(rq); run != nil { // kisui db など（app/core/server/backend.go）
		return panecmd.Reply{}, &paneCmdLater{run: run}
	}
	if r, err, ok := m.paneOther(rq, workspace.Origin{Pane: p.ID, Server: ""}, p.ID); ok {
		return r, err
	}
	switch rq.Cmd {
	case "open", "open-app":
		if rq.Cmd == "open" && panecmd.HasScheme(rq.Target) { // URL は欄にせず、GUI の手元のブラウザ（内蔵ブラウザのタブか外部ブラウザ）で開かせる
			id, err := m.deps.Workspaces.OpenURL(wsID, rq.Target)
			return panecmd.Reply{
				ID:     id,
				OK:     false,
				Error:  "",
				Code:   "",
				Update: nil,
				Panes:  nil,
				Text:   "",
				DB:     nil,
				Result: nil,
			}, err
		}
		target := m.deps.Targets.File
		if rq.Cmd == "open-app" {
			target = func(path string) (workspace.Extra, error) { return m.deps.Targets.App(rq.Name, path, envPath(rq.Env)) }
		}
		e, err := target(rq.Target)
		if err != nil {
			return panecmd.Reply{}, err
		}
		e.Ancestors = m.childAncestors(p)
		id, err := m.deps.Workspaces.AddExtra(wsID, e)
		return panecmd.Reply{
			ID:     id,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, err
	case "open-tab":
		return m.paneOpenStart(p, rq)
	case "split":
		// 作ったペインには、打ったペインの系譜を持たせる（打ったペインから届くように。reach.go）
		var ancestors []workspace.Origin
		if from, err := m.deps.Panes.Get(rq.Pane); err == nil {
			ancestors = m.childAncestors(from)
		}
		id, err := m.deps.Workspaces.SplitFrom(wsID, rq, ancestors)
		return panecmd.Reply{
			ID:     id,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, err
	case "update":
		return m.updateStart()
	case "mic": // Probe（Probe でないものは paneCmdConn が micConn に渡す）
		return m.micProbe()
	case "window":
		return m.windowRunStart(p, wsID, rq)
	case "title":
		name, err := workspace.CleanPaneName(rq.Title)
		if err != nil {
			return panecmd.Reply{}, err
		}
		if err := m.deps.Panes.SetName(p, name); err != nil {
			return panecmd.Reply{}, err
		}
		m.deps.Workspaces.Recompute() // workspace.changed で GUI に届く
		return panecmd.Reply{
			ID:     p.ID,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, nil
	}
	return panecmd.Reply{}, fmt.Errorf("unknown command: %q", rq.Cmd)
}

// paneOther は、名前か id で指したこのマシンのペインへの頼み（read・list・send・keys・close）を行う。
// ほかのマシンから GUI が中継した頼み（pane.run）にも使う。caller は頼んだペイン（中継なら、別のマシンのペイン）で、
// 届くのは caller と、caller が作ったペインの先だけ（reach.go）。self は list の Self に印を付けるペイン（中継なら空）。
// ほかの頼みなら ok は false。
func (m *Manager) paneOther(rq panecmd.Request, caller workspace.Origin, self string) (r panecmd.Reply, err error, ok bool) {
	switch rq.Cmd {
	case "list":
		return panecmd.Reply{
			Panes:  m.paneList(caller, self),
			OK:     false,
			Error:  "",
			Code:   "",
			ID:     "",
			Update: nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, nil, true
	case "read", "send", "keys", "close":
	default:
		return panecmd.Reply{
			OK:     false,
			Error:  "",
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, nil, false
	}
	// 相手を先に引いて、届いてよいかを確かめる。あとは、そのペインに頼む
	p, err := m.reachable(caller, rq.To)
	if err != nil {
		return panecmd.Reply{}, err, true
	}
	switch rq.Cmd {
	case "read":
		if p.prog.Screen == nil {
			return panecmd.Reply{}, errNoScreen, true
		}
		text, err := p.prog.Screen.Read(rq.Lines)
		return panecmd.Reply{
			ID:     p.id,
			Text:   text,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			DB:     nil,
			Result: nil,
		}, err, true
	case "send":
		if p.prog.Input == nil {
			return panecmd.Reply{}, errNoInput, true
		}
		err := p.prog.Input.Text(rq.Text)
		return panecmd.Reply{
			ID:     p.id,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, err, true
	case "keys":
		if p.prog.Input == nil {
			return panecmd.Reply{}, errNoInput, true
		}
		err := p.prog.Input.Keys(rq.Keys)
		return panecmd.Reply{
			ID:     p.id,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, err, true
	}
	err = m.deps.Workspaces.ClosePane(p.wsID, p.id, p.prog)
	return panecmd.Reply{
		ID:     p.id,
		OK:     false,
		Error:  "",
		Code:   "",
		Update: nil,
		Panes:  nil,
		Text:   "",
		DB:     nil,
		Result: nil,
	}, err, true
}

// envPath は、env（"NAME=値"）の PATH。無ければ空。
func envPath(env []string) string {
	for _, kv := range env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			return p
		}
	}
	return ""
}
