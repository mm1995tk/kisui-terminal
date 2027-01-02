package server

// ワークスペース。設計は docs/design/gui-protocol.md の「ワークスペース」。
// ワークスペースの表は app/core/server/internal/workspace が持ち、ここは Window の要求を受けて、表の操作を呼ぶ。

import (
	"encoding/json"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// workspaceRequest は workspace.* のうち返事のあるもの。
func (ss *session) workspaceRequest(req *rpc.Message) (res any, err error, handled bool) {
	switch req.Method {
	case "workspace.list", "workspace.create", "workspace.close", "workspace.closeCheck", "workspace.focus", "workspace.rename", "pane.focus", "pane.cwd":
	default:
		return nil, nil, false
	}
	if err := ss.needHello(); err != nil {
		return nil, err, true
	}
	w := ss.srv.ws
	switch req.Method {
	case "workspace.list":
		l, f := w.Snapshot()
		var focus any
		if f != "" {
			focus = f
		}
		return map[string]any{"workspaces": l, "focus": focus}, nil, true
	case "workspace.create":
		var cp struct {
			Dir string `json:"dir"`
			// From は、今のタブ（ワークスペースの id）。そのフォーカスしているペインの cwd で始める（#550。dir より先に使う）
			From string `json:"from"`
			// StartDir・Shell は、Window が手元の設定から渡す、マシンの始めのフォルダとシェル（shell.go。#485）
			StartDir string `json:"startDir"`
			Shell    string `json:"shell"`
			// RequireDir は、dir のフォルダでだけ始める指定（#607。使えなければ断る。CapCreateRequireDir）
			RequireDir bool `json:"requireDir"`
			// Argv・Env・Name は kisui pane open（#343）：最初のターミナルで動かすコマンドと、そのペインの名前
			Argv []string `json:"argv"`
			Env  []string `json:"env"`
			Name string   `json:"name"`
			// CloseOnExit は、argv のコマンドが終わったらペインを閉じる指定（Workspace context のメモを書くエディタ。CapCreateCloseOnExit）。
			// 無ければ kisui pane open と同じに、終わってもペインを残す
			CloseOnExit bool `json:"closeOnExit"`
			// Ancestry は、kisui pane open を打ったペインの系譜（pane.open・pane.relay で serve が Window に渡したものを、Window がそのまま返す）
			Ancestry []workspace.Origin `json:"ancestry"`
		}
		if len(req.Params) > 0 {
			_ = json.Unmarshal(req.Params, &cp) // 形が違えば dir 無し（start_dir）
		}
		id, termID, err := w.Create(cp.From, cp.Dir, cp.StartDir, cp.RequireDir, workspace.TabCommand{PaneID: "", Argv: cp.Argv, Env: cp.Env, Name: cp.Name, Shell: cp.Shell, CloseOnExit: cp.CloseOnExit, Ancestors: ss.srv.commands.AdoptLineage(cp.Ancestry)})
		if err != nil {
			return nil, err, true
		}
		return map[string]any{"id": id, "termId": termID}, nil, true
	}
	switch req.Method {
	case "pane.focus":
		res, err := ss.paneFocusRequest(req)
		return res, err, true
	case "pane.cwd":
		// ペインのシェルの今の cwd（#610。focus.go の cwdOf）
		var cp struct {
			WorkspaceID string `json:"workspaceId"`
			Pane        string `json:"pane"`
		}
		if err := json.Unmarshal(req.Params, &cp); err != nil || cp.WorkspaceID == "" {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "workspaceId is required"), true
		}
		d, cerr := w.CwdOf(cp.WorkspaceID, cp.Pane)
		if cerr != nil {
			return nil, cerr, true
		}
		return map[string]any{"cwd": d}, nil, true
	}
	if req.Method == "workspace.rename" {
		var rp struct {
			ID   string  `json:"id"`
			Name *string `json:"name"`
		}
		if err := json.Unmarshal(req.Params, &rp); err != nil || rp.ID == "" || rp.Name == nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "id and name are required"), true
		}
		if err := w.Rename(rp.ID, *rp.Name); err != nil {
			return nil, err, true
		}
		return struct{}{}, nil, true
	}
	var p struct {
		ID    string `json:"id"`
		Force bool   `json:"force"`
		// KeepUnsaved は、Force でも、保存していないもののある App がいれば断る印
		KeepUnsaved bool `json:"keepUnsaved"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err), true
	}
	if req.Method == "workspace.close" {
		if err := w.CloseWorkspace(p.ID, p.Force, p.KeepUnsaved); err != nil {
			return nil, err, true
		}
		return struct{}{}, nil, true
	}
	if req.Method == "workspace.closeCheck" {
		reason, err := w.CloseCheck(p.ID)
		if err != nil {
			return nil, err, true
		}
		return map[string]any{"reason": reason}, nil, true
	}
	if !w.FocusOn(p.ID) {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", p.ID), true
	}
	rev := ss.srv.bumpRev()
	return map[string]any{"rev": rev}, nil, true
}
