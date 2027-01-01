package backend

// kisui db（ペインの中のコマンド。#382）。コーディングエージェントが、シェルから DB の接続の一覧・スキーマの一覧を読み、
// SQL を実行し、DB のタブの入力欄に SQL を書く。設計は docs/design/gui-protocol.md の「DB」の「ペインの中のコマンド」。
//
// どの頼みも、コーディングエージェントのもの（actor は "agent"）として扱う。人のものとして通す道は無い：
// Window の要求（db.*）と同じ dbWith を通り、権限の判定（manager.access）も同じ 1 か所。
// パスワードは受け取らない（コマンドの引数に書かせない）。どこにも無ければ、聞かずに断る。
//
// 接続は、頼んだペインのマシンの kisui serve の設定のもの（--machine は無い）。
//
// 入力欄に書く（db-propose）は、DB のタブを持つ Window に頼む：確かめられること（接続があるか・権限が許すか）を確かめてから
// db.propose {id, connection, variant?, sql} を GUI（owner）に通知し、GUI の db.proposed {id, status?, error?} を待つ。
// GUI は、今のワークスペースの、同じマシン・同じ接続（と変種）の DB のタブを探し（無ければ開き）、入力欄が空ならそのまま書く。
// SQL があれば人に聞く。人の答えを待つので、ほかの頼みより長く待つ。待つのをやめたら
// db.proposeCancel {id} を通知して、GUI に問いを取り下げさせる（コマンドが「書けなかった」と返したあとで、上書きされないように）。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/driver"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// dbProposeWait は、kisui db propose が GUI の答え（人が上書きを許すか）を待つ時間。
// コーディングエージェントがコマンドを待つ時間（2 分のものが多い）より短くして、時間切れを理由と一緒に返せるようにする。
// 変数なのは、テストで短くするため。
var dbProposeWait = 90 * time.Second

// maxProposeSQL は、入力欄に書く SQL の長さの上限（バイト）。履歴に残せる長さと同じ。
const maxProposeSQL = driver.MaxHistorySQL

// dbProposeResult は GUI の db.proposed の中身。
type dbProposeResult struct {
	// Status は "written"（入力欄に書いた）か "declined"（人が上書きを断った）
	Status string `json:"status"`
	// Error は書けなかった理由（GUI が書いた文。そのまま kisui db propose が出す）
	Error string `json:"error"`
}

var errProposeTimeout = errors.New("nobody answered in the window in time, so the SQL was not written")

// Command は kisui db の頼み。
func (m *manager) Command(ctx context.Context, rq panecmd.Request) (panecmd.Reply, error) {
	login := dbLogin{
		Connection: rq.Connection,
		Variant:    rq.Variant,
		Actor:      string(connection.DBAgent),
		Password:   nil,
		QueryID:    "",
		from:       nil,
		tab:        nil,
	}
	switch rq.Cmd {
	case "db-connections":
		return dbCmdReply(m.dbConnections(), nil)
	case "db-schema":
		return dbCmdReply(m.dbSchema(ctx, login))
	case "db-query":
		return dbCmdReply(m.dbQuery(ctx, dbQueryParams{
			dbLogin: login,
			SQL:     rq.SQL,
			MaxRows: rq.MaxRows,
			Offset:  0,
			OrderBy: 0,
			Desc:    false,
			Rerun:   false,
			Schema:  "",
			// エージェントのログインは、いつも文ごと（tab.go）。
			Tab:       "",
			LoginKept: false,
		}))
	case "db-propose":
		return m.dbPropose(ctx, rq)
	}
	return panecmd.Reply{}, fmt.Errorf("unknown command: %q", rq.Cmd)
}

// dbCmdReply は、db.* の結果 res（か間違い err）を、コマンドへの返事にする。
func dbCmdReply(res any, err error) (panecmd.Reply, error) {
	if err != nil {
		return panecmd.Reply{}, dbCmdError(err)
	}
	b, err := json.Marshal(res)
	if err != nil {
		return panecmd.Reply{}, err
	}
	return panecmd.Reply{
		DB:     b,
		OK:     false,
		Error:  "",
		Code:   "",
		ID:     "",
		Update: nil,
		Panes:  nil,
		Text:   "",
		Result: nil,
	}, nil
}

// dbCmdError は、db.* の間違い（*apphost.Error）を、コマンドへの返事の間違いにする。文は rpc の番号を除いた中身だけにし、
// コマンドが見分けるもの（権限が許さない・パスワードが無い・接続が無い）には panecmd の Code を付ける。
func dbCmdError(err error) error {
	e, ok := errors.AsType[*apphost.Error](err)
	if !ok {
		return err
	}
	code := ""
	switch e.Code {
	case apphost.CodeDenied:
		code = panecmd.CodeDenied
	case apphost.CodePasswordRequired:
		code = panecmd.CodePasswordRequired
	case apphost.CodeNotFound:
		code = panecmd.CodeNotFound
	}
	return &apphost.CommandError{Code: code, Msg: e.Message}
}

// dbPropose は kisui db propose。rq.Connection（と rq.Variant）の DB のタブの入力欄に rq.SQL を書くよう GUI に頼み、
// 答えを待つ。接続が設定にあるか・エージェントの権限が許すかは、GUI に頼む前にここで確かめる。
func (m *manager) dbPropose(ctx context.Context, rq panecmd.Request) (panecmd.Reply, error) {
	switch {
	case strings.TrimSpace(rq.SQL) == "":
		return panecmd.Reply{}, errors.New("sql is empty")
	case len(rq.SQL) > maxProposeSQL:
		return panecmd.Reply{}, fmt.Errorf("the SQL is too long (at most %d bytes)", maxProposeSQL)
	case !utf8.ValidString(rq.SQL) || strings.ContainsRune(rq.SQL, 0):
		return panecmd.Reply{}, errors.New("the SQL is not text")
	}
	conf, err := m.find(rq.Connection, rq.Variant)
	if err != nil {
		return panecmd.Reply{}, dbCmdError(err)
	}
	if acc := m.access(conf, connection.DBAgent); !acc.Propose {
		return panecmd.Reply{}, &apphost.CommandError{Code: panecmd.CodeDenied,
			Msg: fmt.Sprintf("the permission of the %s does not allow writing SQL into the input of the connection %s", acc.Actor, conf.Label())}
	}
	params := map[string]any{"connection": conf.Name, "sql": rq.SQL}
	if conf.Variant != "" {
		params["variant"] = conf.Variant
	}
	raw, err := m.host.Ask(ctx, apphost.Question{Method: "db.propose", Params: params, Wait: dbProposeWait, Withdraw: "db.proposeCancel"})
	if errors.Is(err, apphost.ErrNoAnswer) {
		return panecmd.Reply{}, errProposeTimeout
	}
	if err != nil {
		return panecmd.Reply{}, err
	}
	var r dbProposeResult
	if err := json.Unmarshal(raw, &r); err != nil {
		return panecmd.Reply{}, fmt.Errorf("the window answered something unknown: %w", err)
	}
	switch {
	case r.Error != "":
		return panecmd.Reply{}, errors.New(r.Error)
	case r.Status == "written":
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
		}, nil
	case r.Status == "declined":
		return panecmd.Reply{}, &apphost.CommandError{Code: panecmd.CodeDeclined,
			Msg: "the person at the window declined to replace the SQL in the input, so the SQL was not written"}
	}
	return panecmd.Reply{}, errors.New("the window did not write the SQL")
}
