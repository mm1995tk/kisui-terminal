package commands

// kisui update（欄の中のコマンド。#94）。アプリに新しい版を調べ直させ、アプリの答えを kisui update に返す。
//
// serve は update.check {id} を GUI（owner）に通知し、GUI が update.result {id, status, ...} の通知で答えるのを待つ。
// 調べるのも知らせを出すのも GUI（native 側の updater）で、serve は取り次ぐだけ。ssh 先の serve も同じ道で、手元の GUI が調べる。

import (
	"encoding/json"
	"errors"

	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
)

var errUpdateTimeout = errors.New("the window did not answer in time (the notice may still appear)")

// updateStart は kisui update。GUI に update.check を送り、答えを待つ paneCmdLater を返す（待つのは呼ぶ側）。
func (m *Manager) updateStart() (panecmd.Reply, error) {
	return askWindow(m, m.updates, "update.check", map[string]any{}, errUpdateTimeout, func(r panecmd.UpdateResult) (panecmd.Reply, error) {
		return panecmd.Reply{
			Update: &r,
			OK:     false,
			Error:  "",
			Code:   "",
			ID:     "",
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, nil
	})
}

// updated は GUI の update.result。
func (m *Manager) updated(params json.RawMessage) {
	var p struct {
		ID string `json:"id"`
		panecmd.UpdateResult
	}
	if json.Unmarshal(params, &p) != nil || p.ID == "" {
		return
	}
	m.updates.Deliver(p.ID, p.UpdateResult)
}
