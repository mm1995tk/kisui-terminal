// Package backend は、DB の App の裏の処理：db.*（DB の接続の一覧と SQL の実行）と、ペインの中のコマンド kisui db。
// kisui serve に差し込んで（app/core/apphost）使う。
package backend

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/statement"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// CapDB は session.hello の capabilities に入れる、db.*（DB の接続の一覧と SQL の実行）を受けられる印。
const CapDB = "db"

// CapDBPermissions は capabilities に入れる、DB の権限（#381）を知っている印：db.query と db.schema の actor を読み、
// 設定の権限（[db.permissions]）に従う。この印の無い kisui serve は actor を読まずに、全部を人の要求として実行するので、
// エージェントとして頼む側（kisui db のコマンド）は、この印を確かめてから送る。
const CapDBPermissions = "db-permissions"

// CapDBSchema は capabilities に入れる、db.query の schema（タブの既定のスキーマ。#378）を読む印。この印の無い kisui serve は
// schema を黙って無視し、DB の既定のスキーマで実行する（書き込む文も）ので、Window は印を確かめてから既定のスキーマを選ばせる。
const CapDBSchema = "db-schema"

// CapDBStructure は capabilities に入れる、db.structure（1 つのテーブルの構造。#379）を受けられる印。Window は、この印の無い
// kisui serve のタブでは、テーブルの構造を頼まずに理由を出す。
const CapDBStructure = "db-structure"

// CapDBRemember は capabilities に入れる、db.remember（Window が覚えているパスワードを渡し直す）を受けられる印。この印のある
// kisui serve は、Window で打って覚えたパスワードを、その Window の接続が切れたとき・別の Window が持ち主になったときに全部忘れる。
// Window は、この印の無い kisui serve には db.remember を送らず、パスワードを自分では覚えない。
const CapDBRemember = "db-remember"

// dbMaxRunning は同時に動かせる db.query の数。超えたら busy。
const dbMaxRunning = 8

// manager は db.* の要求が使うもの。DB への接続そのものは pane-apps/db-client/backend/driver が受け持ち、ここは
// 「どの接続か」「パスワードはどれか」「動いている SQL はどれか」「どの SQL を実行したか（履歴）」だけを持つ。
//
// DB のログインは、ふつうは持ち続けない。db.query の 1 回ごとにログインし、終わったら切る（理由は pane-apps/db-client/backend/driver の説明）。
// 例外は、SET を実行した DB のタブ（tab.go）。
// 覚えるのは、Window から渡されて通ったパスワードだけ（passwords の中。メモリだけで、ファイルにも引き継ぎにも渡さない）。
// 覚えているのは、渡した Window（持ち主の接続）がつながっている間だけ：その接続が切れたとき・別の接続が持ち主になったときに
// 全部忘れる（OwnerGone）。Window は自分のメモリにも覚えていて、つなぎ直したら db.remember で渡し直す。
type manager struct {
	host apphost.Host
	// load は設定の [[db.connections]] を読む。db.* の要求のたびに呼ぶ（serve を止めずに接続を足せるように）。
	load      func() ([]connection.DBConnection, []settings.Problem)
	passwords *driver.Passwords
	// history は接続ごとの SQL の履歴（ファイル。Dir が "" なら何も残さない）。
	history *driver.History

	mu      sync.Mutex
	running map[*dbRun]struct{}
	// elevations は、時間を決めて強めている権限（#383。elevate.go）。メモリだけに持つ。
	elevations map[dbElevKey]dbElevation
	// tabs は、ログインを残している DB のタブ（タブの id → ログイン。tab.go）。
	tabs map[string]*dbTab
	// tabIdle と proposeWait は Options の TabIdle と ProposeWait。
	tabIdle, proposeWait time.Duration
}

// dbRun は動いている db.query の 1 つ。
type dbRun struct {
	id     string // Window が付けた queryId。付けていなければ ""
	cancel context.CancelFunc
}

// Options は、DB の裏の処理が外から受け取るもの。書かないもの（ゼロ値）は、Spec が使うものになる。
type Options struct {
	// Connections は設定の [[db.connections]] を読む（db.* の要求のたびに呼ぶ）。nil なら connection.LoadDB。
	Connections func() ([]connection.DBConnection, []settings.Problem)
	// Passwords は DB の接続のパスワードを探すもの。nil なら OS のキーチェーンと ~/.pgpass・~/.my.cnf を見る。
	Passwords *driver.Passwords
	// HistoryDir は DB の接続ごとの SQL の履歴を置くフォルダ。"" なら serve.log と同じフォルダの db-history。
	HistoryDir string
	// TabIdle は、DB のタブに残したログインを、次の文が来ないまま持っておく時間（tab.go）。0 なら 30 分。
	TabIdle time.Duration
	// ProposeWait は、kisui db propose が GUI の答え（人が上書きを許すか）を待つ時間（cmd.go）。0 なら 90 秒。
	ProposeWait time.Duration
}

// Spec は、kisui serve に差し込む DB の裏の処理。このマシンの設定・パスワード・履歴を使う。
func Spec() apphost.Spec {
	return SpecWith(Options{Connections: nil, Passwords: nil, HistoryDir: "", TabIdle: 0, ProposeWait: 0})
}

// SpecWith は、opts の接続やパスワードを使う Spec。
func SpecWith(opts Options) apphost.Spec {
	return apphost.Spec{
		Name:         "db",
		Capabilities: []string{CapDB, CapDBPermissions, CapDBSchema, CapDBStructure, CapDBElevate, CapDBRemember},
		Files:        nil,
		New:          func(h apphost.Host) apphost.Backend { return newManager(h, opts) },
	}
}

func newManager(host apphost.Host, opts Options) *manager {
	m := &manager{
		host:        host,
		load:        opts.Connections,
		passwords:   opts.Passwords,
		history:     &driver.History{Dir: historyDir(host, opts)},
		running:     map[*dbRun]struct{}{},
		elevations:  map[dbElevKey]dbElevation{},
		tabs:        map[string]*dbTab{},
		tabIdle:     cmp.Or(opts.TabIdle, dbTabIdle),
		proposeWait: cmp.Or(opts.ProposeWait, dbProposeWait),
		mu:          sync.Mutex{},
	}
	if m.load == nil {
		m.load = func() ([]connection.DBConnection, []settings.Problem) { return connection.LoadDB(buildinfo.Suffix()) }
	}
	if m.passwords == nil {
		m.passwords = &driver.Passwords{Keychain: nil, File: nil}
	}
	return m
}

// historyDir は DB の SQL の履歴を置くフォルダ。決められなければ ""（履歴を残さない）。
func historyDir(host apphost.Host, opts Options) string {
	if opts.HistoryDir != "" {
		return opts.HistoryDir
	}
	dir, err := host.StateDir()
	if err != nil {
		host.Log().Warn("db history", "err", err)
		return ""
	}
	return filepath.Join(dir, "db-history")
}

// find は名前と環境の変種の接続を設定から探す。変種のある接続は、変種を付けずには見つからない
// （どの環境かを決めずに、どれかにつなぐことはしない）。無ければ not_found。
func (m *manager) find(name, variant string) (connection.DBConnection, error) {
	conns, _ := m.load()
	c, ok := connection.FindDB(conns, name, variant)
	if !ok {
		return c, apphost.Errorf(apphost.CodeNotFound, "no such connection: %s", connection.DBConnection{
			Name:     name,
			Variant:  variant,
			Kind:     "",
			Host:     "",
			Port:     0,
			User:     "",
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}.Label())
	}
	return c, nil
}

// begin は db.query を 1 つ動いているものに足す。返す ctx は、db.cancel か接続が切れると終わる。
// 終わったら done を呼ぶ。
func (m *manager) begin(ctx context.Context, id string) (_ context.Context, done func(), err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.running) >= dbMaxRunning {
		return nil, nil, apphost.Errorf(apphost.CodeBusy, "too many statements are running (the limit is %d)", dbMaxRunning)
	}
	if id != "" {
		for r := range m.running {
			if r.id == id {
				return nil, nil, apphost.Errorf(apphost.CodeInvalidParams, "queryId %q is in use", id)
			}
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	r := &dbRun{id: id, cancel: cancel}
	m.running[r] = struct{}{}
	return ctx, func() {
		cancel()
		m.mu.Lock()
		delete(m.running, r)
		m.mu.Unlock()
	}, nil
}

// cancel は queryId の db.query を取り消す。動いていなければ false。
func (m *manager) cancel(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for r := range m.running {
		if r.id == id && id != "" {
			r.cancel()
			return true
		}
	}
	return false
}

// run は c に password でログインして、そのログインで f を呼ぶ（終われば切る。f が keep を返したら、切るのは f の側）。src は password の出どころで、
// Window から渡されて通ったものは覚え（remember を呼ぶ）、覚えていて断られたものは忘れる。
func (m *manager) run(ctx context.Context, c connection.DBLogin, password string, src driver.Source, remember func(), f func(driver.Session) (keep bool, err error)) error {
	sess, err := driver.Open(ctx, c, password)
	if err != nil {
		if e, ok := errors.AsType[*driver.Error](err); ok && e.Kind == driver.KindAuth && src.Typed() {
			m.passwords.Forget(c)
		}
		return err
	}
	keep := false
	defer func() {
		if !keep {
			sess.Close()
		}
	}()
	if src == driver.SourceRequest {
		remember()
	}
	keep, err = f(sess)
	return err
}

// rememberDBPassword は、Window の接続 from が渡したパスワードを覚える。from が今の持ち主でなければ覚えない：
// 切れた接続・持ち主でなくなった接続の、返事を待っていた要求が後から通っても、忘れたあとに覚え直さない。
// 持ち主が替わらないようにしたまま（Host.WhileOwner）覚えるので、OwnerGone と前後しない。覚えたら true。
func (m *manager) rememberDBPassword(from apphost.Client, c connection.DBLogin, password string) bool {
	return m.host.WhileOwner(from, func() { m.passwords.Remember(c, password) })
}

// OwnerGone は、Window で打って覚えたパスワードを全部忘れる。キーチェーンとファイルのパスワードには触らない。
// そのパスワードで通ったログインを新しい持ち主に使わせないように、DB のタブに残したログインも切る。
func (m *manager) OwnerGone() {
	m.passwords.ForgetAll()
	m.dropTabs()
}

// dbLogin は db.query と db.schema の共通の引数。
type dbLogin struct {
	Connection string `json:"connection"`
	// Variant は環境の変種の名前。変種の無い接続では省く（""）。
	Variant string `json:"variant"`
	// Password は Window で入力されたパスワード。省いたとき（nil）と空文字（パスワード無しでログインする）は違う。
	Password *string `json:"password"`
	QueryID  string  `json:"queryId"`
	// Actor は、誰の要求か：省く（""）か "human" は人（Window）、"agent" はコーディングエージェント（kisui db のコマンド）。
	// 権限はこれで決まる（connection.DBConnection.Access）。
	Actor string `json:"actor"`
	// from は、この要求を送った Window の接続（ペインの中のコマンド kisui db の頼みでは nil）。渡されて通ったパスワードは、
	// from が持ち主の間だけ覚える（manager.rememberDBPassword）。
	from apphost.Client
	// tab は、DB のタブの文か（tab.go）。nil なら、文が終わればログインを切る。
	tab *dbTabUse
}

// dbActor は要求の actor を読む。知らない値は、人として通さずに断る（invalid_params）。
func dbActor(s string) (connection.DBActor, error) {
	switch s {
	case "", string(connection.DBHuman):
		return connection.DBHuman, nil
	case string(connection.DBAgent):
		return connection.DBAgent, nil
	}
	return "", apphost.Errorf(apphost.CodeInvalidParams, "actor must be %q or %q: %q", connection.DBHuman, connection.DBAgent, s)
}

// access は、actor が c にしてよいこと。権限の判定はここだけを通る。actor の権限を時間を決めて強めている間（#383。
// elevate.go）は、c の権限を強めた先に差し替えてから聞く。
func (m *manager) access(c connection.DBConnection, actor connection.DBActor) connection.DBAccess {
	return m.elevated(c, actor).Access(actor)
}

// errDBDenied は、権限が実行を許さないときの denied。data は {actor, permission}（permission は使った権限の名前。
// 設定に書いていなければ ""）。
func errDBDenied(c connection.DBConnection, a connection.DBAccess) *apphost.Error {
	e := apphost.Errorf(apphost.CodeDenied, "the permission of the %s does not allow running SQL on the connection %s", a.Actor, c.Label())
	e.Data, _ = json.Marshal(map[string]any{"actor": a.Actor, "permission": a.Permission})
	return e
}

// dbWith は p の接続にログインして f を呼ぶ。接続を探す・権限を確かめる・動いているものに足す（db.cancel で止められる）・
// パスワードを探す・間違いを返事（*apphost.Error）にする、は db.query と db.schema で同じ。what はログに書く要求の名前。
// Window の要求（dbRequest）も、ペインの中のコマンド kisui db（cmd.go）も、ここを通る。
//
// run は、SQL を実行する要求か（db.query）。実行の段階が「しない」なら、DB につながずに denied で断る。
// スキーマの一覧（run が false）は段階に関わらず通す（データの行ではなく、テーブルと列の名前と型だけなので）。
// ログインは、p.Actor のユーザーで、段階が「自由」でなければ読むだけ。f に渡す接続は設定のもの（履歴の鍵と種類に使う）。
func (m *manager) dbWith(ctx context.Context, p dbLogin, what string, run bool, f func(context.Context, connection.DBConnection, driver.Session) error) error {
	actor, err := dbActor(p.Actor)
	if err != nil {
		return err
	}
	conf, err := m.find(p.Connection, p.Variant)
	if err != nil {
		return err
	}
	acc := m.access(conf, actor)
	if run && acc.Run == connection.DBRunNone {
		return errDBDenied(conf, acc)
	}
	c := conf.Login(acc)
	ctx, done, err := m.begin(ctx, p.QueryID)
	if err != nil {
		return err
	}
	defer done()
	if p.tab != nil {
		t, err := m.useTab(ctx, p.tab, c)
		if err != nil {
			return err
		}
		if t != nil {
			defer m.leaveTab(p.tab.id, t)
			err := f(ctx, conf, t.sess)
			if serr := settle(ctx, t.sess); serr != nil {
				m.dropTab(p.tab.id, t)
				if err == nil {
					err = serr
				}
			}
			if err != nil {
				if e, ok := errors.AsType[*driver.Error](err); ok && e.Kind == driver.KindLoginClosed {
					m.dropTab(p.tab.id, t)
				}
				m.host.Log().Info(what+" failed", "connection", c.Name, "variant", c.Variant, "actor", actor)
				return dbQueryError(ctx, err, driver.SourceMemory)
			}
			p.tab.kept = true
			return nil
		}
	}
	password, src, err := m.passwords.Find(ctx, c, p.Password)
	if err != nil {
		if c.AgentUser {
			return errPasswordRequired("missing", "", "a password is required for the agent's user "+c.User+" of the connection "+conf.Label())
		}
		return errPasswordRequired("missing", "", "a password is required for the connection "+conf.Label())
	}
	remember := func() { m.rememberDBPassword(p.from, c, password) }
	err = m.run(ctx, c, password, src, remember, func(sess driver.Session) (keep bool, err error) {
		if err := f(ctx, conf, sess); err != nil || p.tab == nil || !statement.KeepsState(c.Kind, p.tab.sql) {
			return false, err
		}
		if err := settle(ctx, sess); err != nil {
			return false, err
		}
		// 取り消された（タブを閉じた）ものは残さない。
		p.tab.kept = ctx.Err() == nil && m.keepTab(p.from, p.tab.id, c, sess)
		return p.tab.kept, nil
	})
	if err != nil {
		// SQL とパスワードはログに書かない。
		m.host.Log().Info(what+" failed", "connection", c.Name, "variant", c.Variant, "actor", actor)
		return dbQueryError(ctx, err, src)
	}
	return nil
}

// Request は db.* の要求を振り分ける。
func (m *manager) Request(ctx context.Context, from apphost.Client, method string, params json.RawMessage) (any, error) {
	switch method {
	case "db.connections":
		return m.dbConnections(), nil
	case "db.query":
		return m.dbQueryReq(ctx, from, params)
	case "db.cancel":
		return m.dbCancelReq(params)
	case "db.schema":
		return m.dbSchemaReq(ctx, from, params)
	case "db.structure":
		return m.dbStructureReq(ctx, from, params)
	case "db.history":
		return m.dbHistoryReq(params)
	case "db.elevate":
		return m.dbElevateReq(params)
	case "db.elevateEnd":
		return m.dbElevateEndReq(params)
	case "db.releaseLogin":
		return m.dbReleaseLoginReq(params)
	case "db.remember":
		return m.dbRememberReq(from, params)
	}
	return nil, apphost.Errorf(apphost.CodeMethodNotFound, "method not found: %s", method)
}

// DBConnectionInfo は db.connections が返す接続の 1 つ。設定に書いたものだけで、パスワードは持たない
// （connection.DBConnection にパスワードの欄が無いので、入りようがない）。
// 環境の変種のある接続は、変種ごとに 1 つ（Name が同じで Variant が違うものが、設定に書いた順に続く）。
type DBConnectionInfo struct {
	Name     string `json:"name"`
	Variant  string `json:"variant"` // 環境の変種の名前。変種の無い接続は ""
	Kind     string `json:"kind"`    // "postgres" か "mysql"
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Database string `json:"database"` // 書いていなければ ""
	// ReadOnly は、人（Window）の実行が「読むだけ」か（Human.Run が "read"）。権限を書いていない接続では、設定の read-only。
	ReadOnly bool `json:"readOnly"`
	// Human と Agent は、人とコーディングエージェントがこの接続にしてよいこと（設定の権限と read-only を合わせた結果）。
	Human DBHumanAccess `json:"human"`
	Agent DBAgentAccess `json:"agent"`
}

// DBHumanAccess は、人がある接続にしてよいこと。
type DBHumanAccess struct {
	Permission string           `json:"permission"` // 使っている権限の名前。設定に書いていなければ ""
	Run        connection.DBRun `json:"run"`        // "none"・"read"・"free"
	// Elevate は、この権限を時間を決めて強められること（#383。強められなければ無い）。Elevated は、今強めていること
	// （強めていなければ無い）。強めている間、Permission と Run は強めた先のもの。
	Elevate  *DBElevate  `json:"elevate,omitempty"`
	Elevated *DBElevated `json:"elevated,omitempty"`
}

// DBAgentAccess は、コーディングエージェントがある接続にしてよいこと。
type DBAgentAccess struct {
	Permission string           `json:"permission"`
	Run        connection.DBRun `json:"run"`
	// Propose は、DB のタブの入力欄に SQL を書いてよいか。
	Propose bool `json:"propose"`
	// User は、エージェントがログインする DB のユーザー（権限に agent-user が無ければ、接続の user と同じ）。
	User string `json:"user"`
	// Elevate と Elevated は DBHumanAccess と同じ。
	Elevate  *DBElevate  `json:"elevate,omitempty"`
	Elevated *DBElevated `json:"elevated,omitempty"`
}

// DBConnectionsResult は db.connections の結果。
type DBConnectionsResult struct {
	Connections []DBConnectionInfo `json:"connections"`
	// Problems は設定の [[db.connections]] の間違い（「ファイル: キー: 理由」。serve の ui-language の言葉）。
	// 間違いのある接続は Connections に入らない。
	Problems []string `json:"problems"`
}

// dbConnections は db.connections：このマシンの設定に書いた接続の一覧。
func (m *manager) dbConnections() DBConnectionsResult {
	conns, probs := m.load()
	res := DBConnectionsResult{Connections: make([]DBConnectionInfo, len(conns)), Problems: make([]string, len(probs))}
	for i, c := range conns {
		res.Connections[i] = m.dbConnectionInfo(c)
	}
	for i, p := range probs {
		res.Problems[i] = p.Text()
	}
	return res
}

// dbConnectionInfo は、設定の接続 c を、db.connections に入れる形にする（権限を合わせた結果と、強めている状態）。
func (m *manager) dbConnectionInfo(c connection.DBConnection) DBConnectionInfo {
	h, a := m.access(c, connection.DBHuman), m.access(c, connection.DBAgent)
	info := DBConnectionInfo{
		Name: c.Name, Variant: c.Variant, Kind: c.Kind, Host: c.Host, Port: c.Port, User: c.User, Database: c.Database,
		ReadOnly: h.Run == connection.DBRunRead,
		Human: DBHumanAccess{
			Permission: h.Permission,
			Run:        h.Run,
			Elevate:    nil,
			Elevated:   nil,
		},
		Agent: DBAgentAccess{
			Permission: a.Permission,
			Run:        a.Run,
			Propose:    a.Propose,
			User:       a.User,
			Elevate:    nil,
			Elevated:   nil,
		},
	}
	info.Human.Elevate, info.Human.Elevated = m.elevateInfo(c, connection.DBHuman)
	info.Agent.Elevate, info.Agent.Elevated = m.elevateInfo(c, connection.DBAgent)
	return info
}

// dbQueryParams は db.query の引数。
type dbQueryParams struct {
	dbLogin
	SQL     string `json:"sql"`
	MaxRows int    `json:"maxRows"`
	// Offset は、前に実行した結果の続きのページ（#373）。0 より大きければ、SQL を包んで（pane-apps/db-client/backend/statement）、
	// その行数の後から読む。
	Offset int `json:"offset"`
	// OrderBy は、結果の列の位置（1 が最初の列）での並べ替え（#377）。0 か省けば並べ替えない。Desc は降順。
	// SQL を包んで ORDER BY を付ける（pane-apps/db-client/backend/statement）ので、全部の行が並び、offset のページもその順になる。
	OrderBy int  `json:"orderBy"`
	Desc    bool `json:"desc"`
	// Rerun は、前に実行した SQL を読み直すだけの実行（ページ・並べ替え・並べ替えをやめる）。履歴に残さない。
	Rerun bool `json:"rerun"`
	// Schema は、スキーマを書かない名前を先に探すスキーマ（#378。DB のタブで選んだもの）。省くか "" なら、DB の既定のまま。
	// ログインはふつう 1 つの文ごとなので、実行のたびに付けて送られる（pane-apps/db-client/backend/driver の QueryOptions.Schema）。
	Schema string `json:"schema"`
	// Tab は、文を実行する DB のタブの id（Window が付ける）。付いていれば、SET を実行したあとのログインを、同じタブの次の文のために
	// 残す（tab.go）。LoginKept は、前の文の結果の loginKept が真だった印：残したはずのログインがもう無ければ、実行せずに断る。
	Tab       string `json:"tab"`
	LoginKept bool   `json:"loginKept"`
}

// dbQueryReq は db.query：接続に SQL を 1 つ実行して結果を返す。結果の形は driver.Result。
func (m *manager) dbQueryReq(ctx context.Context, from apphost.Client, params json.RawMessage) (any, error) {
	var p dbQueryParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, invalidParams(err)
	}
	p.from = from
	// 人の文だけ。エージェントのログインは、いつも文ごと。
	if p.Tab != "" && p.Actor != string(connection.DBAgent) {
		p.tab = &dbTabUse{id: p.Tab, expected: p.LoginKept, sql: p.SQL, kept: false}
	}
	return m.dbQuery(ctx, p)
}

// dbQuery は p の接続に SQL を 1 つ実行する。間違いは *apphost.Error。
func (m *manager) dbQuery(ctx context.Context, p dbQueryParams) (*driver.Result, error) {
	if strings.TrimSpace(p.SQL) == "" {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "sql is empty")
	}
	if p.MaxRows < 0 {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "maxRows is negative")
	}
	if p.Offset < 0 {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "offset is negative")
	}
	if p.OrderBy < 0 {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "orderBy is negative")
	}
	var res *driver.Result
	err := m.dbWith(ctx, p.dbLogin, "db.query", true, func(ctx context.Context, c connection.DBConnection, sess driver.Session) error {
		// 履歴に足すのは、ログインが通って SQL を DB に送ったものだけ。ログインできなかった SQL は実行していないうえ、
		// password_required のあとに Window が送り直すと同じ SQL が 2 つ残ってしまう。ページを切り替えるための実行（offset あり）と並べ替えるための実行（orderBy あり）も
		// 残さない：同じ SQL の続きを読むだけで、ページを送るたびに同じ SQL が並んでしまう。
		at := m.host.Now()
		var err error
		res, err = sess.Query(ctx, p.SQL, driver.QueryOptions{MaxRows: p.MaxRows, Offset: p.Offset, OrderBy: p.OrderBy, Desc: p.Desc, Schema: p.Schema})
		if p.Offset > 0 || p.OrderBy > 0 || p.Rerun {
			return err
		}
		// エージェントの文も、人の文と同じ履歴に残す（エージェントが何を実行したかを、人が後から見られるように）。
		// どちらの文かは Actor で分かる。
		entry := driver.HistoryEntry{
			SQL:   p.SQL,
			At:    at,
			OK:    err == nil,
			Actor: "",
		}
		if p.Actor == string(connection.DBAgent) {
			entry.Actor = p.Actor
		}
		if herr := m.history.Add(driver.HistoryKey(c), entry); herr != nil {
			// 履歴に残せなくても、SQL の結果は返す。
			m.host.Log().Warn("db history", "connection", c.Name, "variant", c.Variant, "err", herr)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	res.LoginKept = p.tab != nil && p.tab.kept
	return res, nil
}

// dbSchemaReq は db.schema：接続のスキーマ・テーブル（ビューを含む）・列の一覧。結果の形は driver.Catalog。
func (m *manager) dbSchemaReq(ctx context.Context, from apphost.Client, params json.RawMessage) (any, error) {
	var p dbLogin
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, invalidParams(err)
	}
	p.from = from
	return m.dbSchema(ctx, p)
}

// dbSchema は p の接続のスキーマの一覧を読む。間違いは *apphost.Error。
func (m *manager) dbSchema(ctx context.Context, p dbLogin) (*driver.Catalog, error) {
	var cat *driver.Catalog
	err := m.dbWith(ctx, p, "db.schema", false, func(ctx context.Context, c connection.DBConnection, sess driver.Session) error {
		var err error
		cat, err = driver.ReadCatalog(ctx, sess, c.Kind)
		return err
	})
	if err != nil {
		return nil, err
	}
	return cat, nil
}

// dbStructureParams は db.structure の引数。
type dbStructureParams struct {
	dbLogin
	// Schema と Table は、構造を見るテーブル（ビュー）。db.schema の一覧の名前のまま（引用符を付けない）。
	Schema string `json:"schema"`
	Table  string `json:"table"`
}

// dbStructureReq は db.structure：1 つのテーブル（ビュー）の構造（列・インデックス・外部キー。#379）。結果の形は driver.Structure。
func (m *manager) dbStructureReq(ctx context.Context, from apphost.Client, params json.RawMessage) (any, error) {
	var p dbStructureParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, invalidParams(err)
	}
	p.from = from
	return m.dbStructure(ctx, p)
}

// dbStructure は p の接続の、p のテーブルの構造を読む。権限は db.schema と同じで、実行の段階に関わらず通す
// （データの行ではなく、列・インデックス・外部キーの定義だけなので）。間違いは *apphost.Error。
func (m *manager) dbStructure(ctx context.Context, p dbStructureParams) (*driver.Structure, error) {
	if p.Table == "" {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "table is empty")
	}
	var st *driver.Structure
	err := m.dbWith(ctx, p.dbLogin, "db.structure", false, func(ctx context.Context, c connection.DBConnection, sess driver.Session) error {
		var err error
		st, err = driver.ReadStructure(ctx, sess, c.Kind, p.Schema, p.Table)
		return err
	})
	if err != nil {
		return nil, err
	}
	return st, nil
}

// DBHistoryResult は db.history の結果。
type DBHistoryResult struct {
	// Entries は新しい順。
	Entries []driver.HistoryEntry `json:"entries"`
}

// dbHistoryReq は db.history：接続で実行した SQL の履歴（新しい順）。DB にはつながない。
func (m *manager) dbHistoryReq(params json.RawMessage) (any, error) {
	var p struct {
		Connection string `json:"connection"`
		Variant    string `json:"variant"`
		Limit      int    `json:"limit"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, invalidParams(err)
	}
	if p.Limit < 0 {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "limit is negative")
	}
	c, err := m.find(p.Connection, p.Variant)
	if err != nil {
		return nil, err
	}
	list, err := m.history.List(driver.HistoryKey(c), p.Limit)
	if err != nil {
		m.host.Log().Warn("db history", "connection", c.Name, "variant", c.Variant, "err", err)
		return nil, apphost.Errorf(apphost.CodeInternalError, "the history could not be read: %v", err)
	}
	return DBHistoryResult{Entries: list}, nil
}

// dbRememberParams は db.remember の引数：Window が覚えているパスワードと、それを打ったときの接続の行き先。
type dbRememberParams struct {
	Connection string `json:"connection"`
	Variant    string `json:"variant"`
	// Kind・Host・Port・User は、パスワードを打ったときに db.connections が返していた、その接続の種類・サーバー・ユーザー。
	Kind string `json:"kind"`
	Host string `json:"host"`
	Port int    `json:"port"`
	User string `json:"user"`
	// Password は覚えているパスワード。空文字もパスワード（パスワード無しでログインする）。省くと invalid_params。
	Password *string `json:"password"`
}

// DBRememberResult は db.remember の結果。
type DBRememberResult struct {
	// Remembered は、覚えたか。接続が設定に無い・種類かサーバーかユーザーが変わっていたら false（Window は、覚えていたものを捨てる）。
	Remembered bool `json:"remembered"`
}

// dbRememberReq は db.remember：Window が、前に打って通ったパスワードを、つなぎ直したあとに渡し直す。kisui serve は、持ち主の
// 接続が切れると覚えたパスワードを忘れるので、Window がつなぎ直したら、人が打ち直さなくても kisui db のコマンドがまた通るように。
// DB にはつながない（通るかは、次に使うときに分かる。断られたら、ほかの覚えたパスワードと同じに忘れる）。
//
// 覚えるのは、今の設定の接続が、パスワードを打ったときと同じ行き先（driver.SameLogin）のときだけ：設定を書き換えたあとに、
// 前の行き先のパスワードを別のサーバーに送らない。覚える先は、人のログイン（接続の user）。
func (m *manager) dbRememberReq(from apphost.Client, params json.RawMessage) (any, error) {
	var p dbRememberParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, invalidParams(err)
	}
	if p.Password == nil {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "password is missing")
	}
	conns, _ := m.load()
	conf, ok := connection.FindDB(conns, p.Connection, p.Variant)
	if !ok {
		return DBRememberResult{Remembered: false}, nil
	}
	c := conf.Login(m.access(conf, connection.DBHuman))
	was := connection.DBLogin{
		Name:      p.Connection,
		Variant:   p.Variant,
		Kind:      p.Kind,
		Host:      p.Host,
		Port:      p.Port,
		User:      p.User,
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}
	if !driver.SameLogin(c, was) {
		return DBRememberResult{Remembered: false}, nil
	}
	if !m.rememberDBPassword(from, c, *p.Password) {
		// この要求を受けてから、持ち主でなくなった。Window が覚えているものは、捨てさせない（remembered: false にしない）。
		return nil, apphost.Errorf(apphost.CodeNotOwner, "another GUI took over this server")
	}
	return DBRememberResult{Remembered: true}, nil
}

func invalidParams(err error) *apphost.Error {
	return apphost.Errorf(apphost.CodeInvalidParams, "invalid params: %v", err)
}

// errPasswordRequired は password_required を作る。reason は "missing"（どこにも無い）か "rejected"（DB が断った）。
// source は、断られたパスワードを見つけた場所（driver.SourceKeychain か driver.SourceFile）。入力したものが断られたときと
// "missing" では ""（data に付けない）。
func errPasswordRequired(reason string, source driver.Source, message string) *apphost.Error {
	e := apphost.Errorf(apphost.CodePasswordRequired, "%s", message)
	data := map[string]any{"reason": reason}
	if source != "" {
		data["passwordSource"] = source
	}
	e.Data, _ = json.Marshal(data)
	return e
}

// dbQueryError は driver.Open・Session.Query の間違いを、Window への返事にする。
//   - パスワードを DB が断った：password_required（reason は "rejected"）。Window は聞き直す。入力されたものは、次から
//     キーチェーン・ファイルで見つけたものより先に使う（driver.Passwords）。見つけたものが断られたなら、data の
//     passwordSource にその場所（"keychain" か "file"）を付け、Window は聞く画面に出す。
//   - それ以外：db_error。data は {kind, sqlState?}。kind は driver.ErrorKind。
func dbQueryError(ctx context.Context, err error, src driver.Source) *apphost.Error {
	e, ok := errors.AsType[*driver.Error](err)
	if !ok {
		return apphost.Errorf(apphost.CodeInternalError, "%v", err)
	}
	// ログインの途中で取り消されたものも、取り消しとして返す。
	e = driver.Cancelled(ctx, e)
	if e.Kind == driver.KindAuth {
		var found driver.Source
		if !src.Typed() {
			found = src
		}
		return errPasswordRequired("rejected", found, e.Message)
	}
	data := map[string]any{"kind": e.Kind}
	if e.SQLState != "" {
		data["sqlState"] = e.SQLState
	}
	re := apphost.Errorf(apphost.CodeDBError, "%s", e.Message)
	re.Data, _ = json.Marshal(data)
	return re
}

// dbCancelReq は db.cancel：queryId を付けた db.query を取り消す。DB にその SQL を止めさせ、
// db.query は db_error（kind は "cancelled"）で返る。
func (m *manager) dbCancelReq(params json.RawMessage) (any, error) {
	var p struct {
		QueryID string `json:"queryId"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, invalidParams(err)
	}
	if !m.cancel(p.QueryID) {
		return nil, apphost.Errorf(apphost.CodeNotFound, "no such running statement: %s", p.QueryID)
	}
	return struct{}{}, nil
}
