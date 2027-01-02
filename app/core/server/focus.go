package server

// フォーカスしているペイン（#550）。設計は docs/design/gui-protocol.md の「フォーカスしているペイン」。
// 覚え方と使い方は app/core/server/internal/workspace/focus.go。

import (
	"encoding/json"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
)

// CapPaneFocus は session.hello の capabilities に入れる、pane.focus を受けられる印。Window はこれを見てから送る（古い serve には送らない）。
const CapPaneFocus = "pane.focus"

// CapPaneCwd は session.hello の capabilities に入れる、pane.cwd（ペインのシェルの今の cwd を答える。#610）を受けられる印。
// Window はこれを見てから送る（古い serve には送らない）。
const CapPaneCwd = "pane.cwd"

// paneFocusRequest は Window の pane.focus {workspaceId, pane} → {}。
func (ss *session) paneFocusRequest(req *rpc.Message) (any, error) {
	var p struct {
		WorkspaceID string `json:"workspaceId"`
		Pane        string `json:"pane"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil || p.WorkspaceID == "" || p.Pane == "" {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "workspaceId and pane are required")
	}
	if err := ss.srv.ws.FocusPane(p.WorkspaceID, p.Pane); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}
