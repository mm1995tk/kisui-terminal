package server

// ターミナルでない欄（動画・画像・PDF・App）と、URL を GUI の手元のブラウザ（内蔵ブラウザのタブか外部ブラウザ）で開かせる通知。設計は docs/design/gui-protocol.md の「ターミナルでないペイン」。
//
// 欄は、ペインの中の kisui open（internal/commands/open.go）が足し、GUI の extra.close で閉じる。どのファイルをどの種類の欄に出すかと、中身を GUI に
// 渡すことは、差し込まれた App（apphost.Files）が受け持つ。URL は欄を作らず、
// GUI に browser.open の通知を送るだけで、ページは GUI が手元のブラウザ（内蔵ブラウザを有効にしていればワークスペースのタブ、無効なら外部ブラウザ）で開く。

import (
	"encoding/json"
	"fmt"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// extraParams は、欄への要求（extra.close・app.send など）が欄を指す部分。
type extraParams struct {
	WorkspaceID string `json:"workspaceId"`
	ID          string `json:"id"`
}

// closeExtraReq は extra.close：GUI が欄を閉じる。保存していないもののある App は、force が無ければ busy で断る。
func (ss *session) closeExtraReq(req *rpc.Message) (any, error) {
	if err := ss.needHello(); err != nil {
		return nil, err
	}
	var p struct {
		extraParams
		Force bool `json:"force"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, invalidParams(err)
	}
	e, ok := ss.srv.ws.ExtraOf(p.WorkspaceID, p.ID)
	if !ok {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such pane: %s", p.ID)
	}
	if !p.Force && ss.srv.programOf(e).State().Loses == apphost.LosesUnsaved {
		return nil, workspace.BusyError(workspace.ReasonUnsaved)
	}
	ss.srv.ws.CloseExtra(p.WorkspaceID, p.ID)
	return struct{}{}, nil
}

// reopen は、保存していた p のファイルを開き直すペイン。
func (s *Server) reopen(p workspace.SavedExtra) (workspace.Extra, error) {
	open := s.paneTarget
	if p.Kind == workspace.KindApp {
		open = func(path string) (workspace.Extra, error) { return s.appTarget(p.App, path, p.EnvPath) }
	}
	e, err := open(p.Path)
	if err != nil {
		return e, err
	}
	if e.Kind != p.Kind {
		return e, fmt.Errorf("the file is now another kind: %s", e.Kind)
	}
	e.ID = p.ID
	return e, nil
}
