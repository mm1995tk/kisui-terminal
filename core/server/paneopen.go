package server

// kisui pane open（欄の中のコマンド。#343）。GUI のワークスペースに、コマンドを動かすターミナルのタブを足す。
// 設計は docs/design/gui-protocol.md の「ペインの中のコマンド」。
//
// GUI のワークスペースは手元の GUI が持ち、serve は知らない（serve の「ワークスペース」は、GUI ではターミナルのタブ 1 つ）。
// だから serve は、確かめられることを確かめてから pane.open {id, workspace, new, name, dir, argv, env} を GUI（owner）に通知し、
// GUI の pane.opened {id, termId?, error?} を待つ。GUI はワークスペースを名前で探し（--new なら作り）、タブを作るマシンの serve に
// workspace.create {dir, argv, env, name} を送って、できたタブをそのワークスペースの最後に入れる（フォーカスは移さない）。
// タブを作るマシンは今は頼んだ serve 自身。GUI の側で相手のマシンを選んでいるので、別のマシンに開く（--machine。#344）ときは、
// GUI が送る相手を変えればよい。

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// CapCreateCommand は session.hello の capabilities に入れる、workspace.create の argv・env・name（kisui pane open）を
// 受けられる印。古い serve は知らずに無視してシェルを始めるので、GUI はこれを見てから送る。
const CapCreateCommand = "workspace.create.command"

// CapCreateCloseOnExit は session.hello の capabilities に入れる、workspace.create の closeOnExit（argv のコマンドが終わったら
// ペインを閉じる。Workspace context のメモを書くエディタ）を受けられる印。古い serve は知らずに無視してペインを残すだけなので、
// GUI は印が無ければ送らない（送っても害は無い）。
const CapCreateCloseOnExit = "workspace.create.closeOnExit"

// paneOpenResult は GUI の pane.opened の中身。
type paneOpenResult struct {
	// TermID は作ったタブの最初のターミナル（作れたとき）
	TermID string `json:"termId"`
	// Error は作れなかった理由（GUI が書いた文。そのまま kisui pane open が出す）
	Error string `json:"error"`
}

var (
	errOpenTimeout     = errors.New("the window did not answer in time (the tab may still open)")
	errNoWorkspaceName = errors.New("the name of the workspace is empty")
	errNoPaneName      = errors.New("the name of the pane is empty")
)

// paneOpenStart は kisui pane open。頼んだペイン p から、rq.Workspace の名前の GUI のワークスペースに、rq.Argv（空ならシェル）を
// rq.Cwd で動かすタブを足すよう GUI に頼み、答えを待つ paneCmdLater を返す（待つのは呼ぶ側）。
// 名前・コマンド・フォルダは、GUI に頼む前にここで確かめる（作るときに serve がもう一度確かめる）。
func (s *Server) paneOpenStart(p *workspace.Pane, rq panecmd.Request) (panecmd.Reply, error) {
	// ワークスペースの名前の決まりは、ペインの名前と同じ（workspace.Manager.Rename と同じく workspace.CleanPaneName で確かめる）
	ws, err := workspace.CleanPaneName(rq.Workspace)
	if err != nil {
		return panecmd.Reply{}, fmt.Errorf("the name of the workspace: %w", err)
	}
	if ws == "" {
		return panecmd.Reply{}, errNoWorkspaceName
	}
	env, err := workspace.ValidCommand(rq.Argv, rq.Env)
	if err != nil {
		return panecmd.Reply{}, err
	}
	name, err := workspace.CleanPaneName(rq.Name)
	if err != nil {
		return panecmd.Reply{}, err
	}
	if name == "" {
		return panecmd.Reply{}, errNoPaneName
	}
	if err := s.panes.CheckName(name); err != nil {
		return panecmd.Reply{}, err
	}
	dir := rq.Cwd
	if dir != "" {
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() || !filepath.IsAbs(dir) {
			return panecmd.Reply{}, fmt.Errorf("not a folder: %s", dir)
		}
	} else {
		dir = p.Prog.State().Folder
	}
	// ancestry は、作るタブのペインに持たせる系譜（打ったペインから届くように。Window が workspace.create にそのまま渡す。panereach.go）
	params := map[string]any{"workspace": ws, "name": name, "dir": dir, "ancestry": s.lineage(p)}
	if rq.New {
		params["new"] = true
	}
	if len(rq.Argv) > 0 {
		params["argv"] = rq.Argv
	}
	if len(env) > 0 {
		params["env"] = env
	}
	return askWindow(s, &s.opens, "pane.open", params, errOpenTimeout, func(r paneOpenResult) (panecmd.Reply, error) {
		if r.Error != "" || r.TermID == "" {
			msg := r.Error
			if msg == "" {
				msg = "the window did not open the tab"
			}
			return panecmd.Reply{}, errors.New(msg)
		}
		return panecmd.Reply{
			ID:     r.TermID,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, nil
	})
}

// paneOpenedNotify は GUI の pane.opened。いまの GUI（owner）のものだけを受ける。
func (ss *session) paneOpenedNotify(params json.RawMessage) {
	if ss.isSuperseded() || ss.needHello() != nil {
		return
	}
	var p struct {
		ID string `json:"id"`
		paneOpenResult
	}
	if json.Unmarshal(params, &p) != nil || p.ID == "" {
		return
	}
	ss.srv.opens.deliver(p.ID, p.paneOpenResult)
}
