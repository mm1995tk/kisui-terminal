package server

// Window のワークスペース（#502）。設計は docs/design/gui-protocol.md の「ペインの中のコマンド」。
//
// サイドバーのワークスペースは Window（GUI）が持ち、serve は知らない（serve の「ワークスペース」は、Window ではターミナルのタブ 1 つ）。
// kisui pane list に、ペインがどのワークスペースにあるかを出せるように、Window は gws.set {tabs: [{workspaceId, id, name}]} で、
// このマシンのタブそれぞれが入っているワークスペースの id と名前（サイドバーに出ている名前）を知らせる。知らせは、いつも
// このマシンの全部のタブの分で、serve は前に覚えていた対応を丸ごと置き換える（載っていないタブの対応は消す。差分を
// 送らないので、取りこぼしても次の知らせで直る）。覚えた対応は、ワークスペースの保存（workspaces.json）と引き継ぎに
// 載せるので、Window が閉じていても、serve を起動し直しても、kisui pane list は最後に知らされたものを出す。
// タブを閉じれば、その対応も消える。

import (
	"encoding/json"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// CapGwsSet は session.hello の capabilities に入れる、gws.set を受けられる印。Window はこれを見てから送る（古い serve には送らない）。
const CapGwsSet = "gws.set"

// gwsSetReq は Window の gws.set。いまの Window（owner）のものだけを受ける（superseded は handle が先に断る）。
func (ss *session) gwsSetReq(req *rpc.Message) (any, error) {
	if err := ss.needHello(); err != nil {
		return nil, err
	}
	var p struct {
		Tabs []struct {
			WorkspaceID string `json:"workspaceId"`
			workspace.GwsRef
		} `json:"tabs"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err)
	}
	tabs := make(map[string]workspace.GwsRef, len(p.Tabs))
	for _, x := range p.Tabs {
		if x.WorkspaceID == "" {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "a tab has no workspaceId")
		}
		// id が使えないタブは、その 1 つだけ対応を空にする（知らせを丸ごと断ると、その 1 つのために、このマシンのほかのタブの
		// ワークスペースも出なくなり、Window には何も出ないので気づけない）
		g, err := workspace.CleanGwsRef(x.GwsRef)
		if err != nil {
			ss.srv.log.Warn("gws.set: a tab is left without a workspace", "workspace", x.WorkspaceID, "err", err)
			continue
		}
		tabs[x.WorkspaceID] = g
	}
	ss.srv.ws.SetGws(tabs)
	return struct{}{}, nil
}
