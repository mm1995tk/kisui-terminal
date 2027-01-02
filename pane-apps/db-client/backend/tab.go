package backend

import (
	"context"
	"encoding/json"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver"
)

// DB のタブに残すログイン。
//
// DB のログインは文ごとに切る（pane-apps/db-client/backend/driver の説明）が、SET の変数や設定はログインとともに消えるので、SET だけは実行しても意味が
// 無くなる。MySQL では、消えた変数が NULL になり、次の SELECT が間違いも出さずに 0 件になる。そこで、DB のタブで SET を実行したら
// （statement.KeepsState）、そのログインを、同じタブの次の文のために残す。
//
// 残すのは、本番の DB に使っていないログインを置き続けないように、必要な間だけ：タブを閉じた（db.releaseLogin）・dbTabIdle の間
// 使わなかった・Window の接続が切れた・ログインの中身（権限や接続の設定）が変わった、のどれかで切る。トランザクションは、残した
// ログインでも文をまたがない（driver.Session の Settle）。
//
// 残したはずのログインが無くなっていたら、次の文は実行せずに 1 度断る（errDBLoginClosed）。黙って新しいログインで実行すると、
// 変数が NULL のまま実行されるので。

// dbTabIdle は、残したログインを、次の文が来ないまま持っておく時間。
const dbTabIdle = 30 * time.Minute

// dbSettleTimeout は、文のあとの片付け（driver.Session の Settle）を待つ時間。DB が返事をしないときに、タブの番を持ち続けないため。
const dbSettleTimeout = 10 * time.Second

// settle は、取り消された文のあとでも、sess の片付けをする。
func settle(ctx context.Context, sess driver.Session) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), dbSettleTimeout)
	defer cancel()
	return sess.Settle(ctx)
}

// dbTabUse は、DB のタブの文 1 つ。
type dbTabUse struct {
	id string
	// expected は、Window が、ログインが残っているつもりで送ったか。
	expected bool
	sql      string
	// kept は、文のあと、ログインが残っているか（結果の loginKept になる）。
	kept bool
}

// dbTab は、DB のタブに残したログイン 1 つ。
type dbTab struct {
	login connection.DBLogin
	sess  driver.Session
	// turn は、sess を使う番（driver.Session は同時に使えない）。入れられたら使ってよく、使い終わったら取り出す。
	turn chan struct{}
	// busy と idle は、manager.mu の中で読み書きする。
	busy bool
	idle *time.Timer
}

func errDBLoginClosed() *apphost.Error {
	e := apphost.Errorf(apphost.CodeDBError, "the login that held what SET left was closed, so the statement was not run; run the SET again")
	e.Data, _ = json.Marshal(map[string]any{"kind": driver.KindLoginClosed})
	return e
}

// useTab は、u のタブに残したログインを使い始める。終わったら leaveTab を呼ぶ。残していなければ nil（u.expected なら断る）。
// 残したログインが、今の設定と権限のログイン c と違う・もう通じないときは、切って断る。
func (m *manager) useTab(ctx context.Context, u *dbTabUse, c connection.DBLogin) (*dbTab, error) {
	for {
		m.mu.Lock()
		t := m.tabs[u.id]
		m.mu.Unlock()
		if t == nil {
			if u.expected {
				return nil, errDBLoginClosed()
			}
			return nil, nil
		}
		select {
		case t.turn <- struct{}{}:
		case <-ctx.Done():
			return nil, dbQueryError(ctx, &driver.Error{Kind: driver.KindCancelled, SQLState: "", Message: ctx.Err().Error()}, driver.SourceMemory)
		}
		m.mu.Lock()
		alive := m.tabs[u.id] == t
		if alive {
			t.busy = true
			t.idle.Stop()
		}
		m.mu.Unlock()
		if !alive {
			// 番を待つ間に切られた。
			<-t.turn
			continue
		}
		pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		ok := t.login == c && t.sess.Ping(pctx) == nil
		cancel()
		if !ok {
			m.dropTab(u.id, t)
			m.leaveTab(u.id, t)
			return nil, errDBLoginClosed()
		}
		return t, nil
	}
}

// leaveTab は、useTab で使い始めたログインを使い終わる。
func (m *manager) leaveTab(id string, t *dbTab) {
	m.mu.Lock()
	t.busy = false
	if m.tabs[id] == t {
		t.idle.Reset(m.tabIdle)
	}
	m.mu.Unlock()
	<-t.turn
}

// keepTab は、ログイン sess をタブ id に残す。from が持ち主でなくなっていれば残さない（false。rememberDBPassword と同じ理由）。
func (m *manager) keepTab(from apphost.Client, id string, c connection.DBLogin, sess driver.Session) bool {
	return m.host.WhileOwner(from, func() {
		t := &dbTab{login: c, sess: sess, turn: make(chan struct{}, 1), busy: false, idle: nil}
		m.mu.Lock()
		defer m.mu.Unlock()
		if old := m.tabs[id]; old != nil {
			m.dropLocked(id, old)
		}
		t.idle = time.AfterFunc(m.tabIdle, func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			if !t.busy {
				m.dropLocked(id, t)
			}
		})
		m.tabs[id] = t
	})
}

// dropTab は、タブ id に残したログイン t を切る。もう t でなければ何もしない。
func (m *manager) dropTab(id string, t *dbTab) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dropLocked(id, t)
}

// dropTabs は、残したログインを全部切る。
func (m *manager) dropTabs() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, t := range m.tabs {
		m.dropLocked(id, t)
	}
}

// dropLocked は dropTab の、mu を持ったまま呼ぶもの。切るのは、使っている文が終わってから（待たずに戻る）。
func (m *manager) dropLocked(id string, t *dbTab) {
	if m.tabs[id] != t {
		return
	}
	delete(m.tabs, id)
	t.idle.Stop()
	go func() {
		t.turn <- struct{}{}
		t.sess.Close()
		<-t.turn
	}()
}

// dbReleaseLoginReq は db.releaseLogin：DB のタブを閉じたので、残したログインを切る。残していなければ何もしない。
func (m *manager) dbReleaseLoginReq(params json.RawMessage) (any, error) {
	var p struct {
		Tab string `json:"tab"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, invalidParams(err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if t := m.tabs[p.Tab]; t != nil {
		m.dropLocked(p.Tab, t)
	}
	return struct{}{}, nil
}
