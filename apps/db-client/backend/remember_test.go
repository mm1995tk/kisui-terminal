package backend

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/driver"
	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/driver/dbtest"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/core/server"
	"github.com/mm1995tk/kisui-terminal/core/server/servertest"
	"github.com/mm1995tk/kisui-terminal/core/settings"
)

// rememberConn は、DB につながないテストの接続（設定に書いたことにするだけ）。
var rememberConn = connection.DBConnection{
	Name:     "shop",
	Kind:     connection.DBPostgres,
	Host:     "db.example.com",
	Port:     5432,
	User:     "app",
	Variant:  "",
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
}

// rememberServer は、conns を設定に書いたことにした serve。キーチェーンとパスワードのファイルは空。
// remembered は、serve が c の（人のログインの）パスワードを覚えているか。
func rememberServer(t *testing.T, conns ...connection.DBConnection) (srv *dbHarness, sock string, remembered func(c connection.DBConnection) bool) {
	t.Helper()
	pw := &driver.Passwords{
		Keychain: func(context.Context, connection.DBLogin) (string, bool) { return "", false },
		File:     func(connection.DBLogin) (string, bool) { return "", false },
	}
	srv, sock = startDB(t, options{
		Connections: func() ([]connection.DBConnection, []settings.Problem) { return conns, nil },
		Passwords:   pw,
		HistoryDir:  t.TempDir(),
	})
	return srv, sock, func(c connection.DBConnection) bool {
		_, src, err := pw.Find(context.Background(), dbtest.Login(c), nil)
		return err == nil && src == driver.SourceMemory
	}
}

// dbRemember は db.remember を送る：c の行き先で打ったパスワード password を渡し直す。
func dbRemember(t *testing.T, conn *servertest.Conn, c connection.DBConnection, password string) (bool, error) {
	t.Helper()
	var r DBRememberResult
	err := conn.Call(context.Background(), "db.remember", map[string]any{
		"connection": c.Name, "variant": c.Variant, "kind": c.Kind, "host": c.Host, "port": c.Port, "user": c.User, "password": password,
	}, &r)
	return r.Remembered, err
}

// mustRemember は、db.remember が覚えることを確かめる。
func mustRemember(t *testing.T, conn *servertest.Conn, c connection.DBConnection, password string) {
	t.Helper()
	if ok, err := dbRemember(t, conn, c, password); err != nil || !ok {
		t.Fatalf("db.remember: %v %v", ok, err)
	}
}

func TestDBRememberCapability(t *testing.T) {
	_, sock := startDB(t, options{Connections: nil, Passwords: nil, HistoryDir: t.TempDir()})
	var h server.HelloResult
	if err := servertest.Dial(t, sock).Call(context.Background(), "session.hello", servertest.Hello(), &h); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(h.Capabilities, CapDBRemember) {
		t.Errorf("capabilities: %v", h.Capabilities)
	}
}

// 持ち主の Window の接続が切れたら、覚えたパスワードを全部忘れる。
func TestDBPasswordsForgottenWhenTheOwnerGoes(t *testing.T) {
	other := rememberConn
	other.Name = "logs"
	_, sock, remembered := rememberServer(t, rememberConn, other)
	c := helloed(t, sock)
	mustRemember(t, c, rememberConn, "one")
	mustRemember(t, c, other, "two")
	if !remembered(rememberConn) || !remembered(other) {
		t.Fatal("not remembered")
	}
	c.Close()
	deadline := time.Now().Add(2 * time.Second)
	for remembered(rememberConn) || remembered(other) {
		if time.Now().After(deadline) {
			t.Fatal("still remembered after the owner went away")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// 別の接続が session.hello で持ち主になったら、その返事より前に、覚えたパスワードを全部忘れる。
// 新しい持ち主の要求は、前の持ち主の Window で打ったパスワードを使えない。
func TestDBPasswordsForgottenWhenAnotherTakesOver(t *testing.T) {
	_, sock, remembered := rememberServer(t, rememberConn)
	first := helloed(t, sock)
	mustRemember(t, first, rememberConn, "typed")
	if !remembered(rememberConn) {
		t.Fatal("not remembered")
	}
	second := helloed(t, sock)
	if remembered(rememberConn) {
		t.Fatal("still remembered after another connection took over")
	}
	err := second.Call(context.Background(), "db.query", map[string]any{"connection": rememberConn.Name, "sql": "SELECT 1"}, nil)
	if code, data := dbErr(t, err); code != apphost.CodePasswordRequired || data["reason"] != "missing" {
		t.Errorf("db.query of the new owner: %d %v", code, data)
	}
}

// 同じ接続からの session.hello のやり直しは入れ替わりではないので、忘れない。
func TestDBPasswordsKeptOnHelloAgain(t *testing.T) {
	_, sock, remembered := rememberServer(t, rememberConn)
	c := helloed(t, sock)
	mustRemember(t, c, rememberConn, "typed")
	if err := c.Call(context.Background(), "session.hello", servertest.Hello(), nil); err != nil {
		t.Fatal(err)
	}
	if !remembered(rememberConn) {
		t.Error("forgotten by a second hello of the same connection")
	}
}

// 持ち主でない接続（切れた・入れ替わった）の、返事を待っていた要求が後から通っても、覚え直さない。
func TestDBPasswordNotRememberedForAFormerOwner(t *testing.T) {
	srv, sock, remembered := rememberServer(t, rememberConn)
	if err := helloed(t, sock).Call(context.Background(), "db.connections", struct{}{}, nil); err != nil {
		t.Fatal(err)
	}
	first := srv.lastClient()
	login := dbtest.Login(rememberConn)
	if !srv.m.rememberDBPassword(first, login, "typed") || !remembered(rememberConn) {
		t.Fatal("the owner's password was not remembered")
	}
	helloed(t, sock)
	if srv.m.rememberDBPassword(first, login, "typed") || remembered(rememberConn) {
		t.Error("remembered for a connection that is no longer the owner")
	}
	// ペインの中のコマンド（kisui db）の頼みは、Window の接続を持たない。
	if srv.m.rememberDBPassword(nil, login, "typed") || remembered(rememberConn) {
		t.Error("remembered without a window")
	}
}

// db.remember は、今の設定の接続が、パスワードを打ったときと同じ行き先（種類・ホスト・ポート・ユーザー）のときだけ覚える。
// 接続の名前が同じでも、設定を書き換えたあとは覚えない（別のサーバーにパスワードを送らない）。
func TestDBRememberOnlyForTheSameServer(t *testing.T) {
	local, prod := rememberConn, rememberConn
	local.Name, prod.Name = "env", "env"
	local.Variant, prod.Variant = "local", "prod"
	prod.Host = "prod.example.com"
	_, sock, remembered := rememberServer(t, rememberConn, local, prod)
	c := helloed(t, sock)

	changed := map[string]func(*connection.DBConnection){
		"host": func(c *connection.DBConnection) { c.Host = "evil.example.com" },
		"port": func(c *connection.DBConnection) { c.Port = 6543 },
		"user": func(c *connection.DBConnection) { c.User = "admin" },
		"kind": func(c *connection.DBConnection) { c.Kind = connection.DBMySQL },
		"name": func(c *connection.DBConnection) { c.Name = "nosuch" },
	}
	for what, change := range changed {
		was := rememberConn
		change(&was)
		if ok, err := dbRemember(t, c, was, "typed"); err != nil || ok {
			t.Errorf("another %s: %v %v", what, ok, err)
		}
		if remembered(rememberConn) {
			t.Errorf("another %s: remembered", what)
		}
	}

	// 変種ごとに別のもの：ある変種で打ったものを、別の変種に覚えない。
	mustRemember(t, c, local, "typed")
	if !remembered(local) || remembered(prod) {
		t.Errorf("variants: local %v, prod %v", remembered(local), remembered(prod))
	}
	// 変種 local の行き先のまま、変種の名前だけを prod にしても覚えない。
	was := local
	was.Variant = "prod"
	if ok, err := dbRemember(t, c, was, "typed"); err != nil || ok || remembered(prod) {
		t.Errorf("the server of another variant: %v %v", ok, err)
	}

	// password を省くと断る（空文字はパスワード）。
	err := c.Call(context.Background(), "db.remember", map[string]any{"connection": rememberConn.Name, "kind": rememberConn.Kind, "host": rememberConn.Host, "port": rememberConn.Port, "user": rememberConn.User}, nil)
	if e, ok := err.(*apphost.Error); !ok || e.Code != apphost.CodeInvalidParams {
		t.Errorf("without a password: %v", err)
	}
	mustRemember(t, c, rememberConn, "")
	if !remembered(rememberConn) {
		t.Error("an empty password was not remembered")
	}
}

// hello の前・持ち主でなくなった接続の db.remember は断る。
func TestDBRememberOnlyFromTheOwner(t *testing.T) {
	_, sock, remembered := rememberServer(t, rememberConn)
	c := servertest.Dial(t, sock)
	if _, err := dbRemember(t, c, rememberConn, "typed"); err == nil {
		t.Error("db.remember before hello")
	}
	if remembered(rememberConn) {
		t.Error("remembered before hello")
	}
}

// Window で打って通ったパスワードで、エージェントの kisui db のコマンドが通る。Window の接続が切れると通らなくなり、
// Window がつなぎ直して db.remember で渡し直すと、人が打ち直さなくてもまた通る。渡し直したものを DB が断ったら忘れる。
func TestDBCmdUsesTheWindowPasswordWhileItIsConnected(t *testing.T) {
	conn := dbtest.Postgres(t)
	conn.Agent = connection.DBPermission{
		Name:       "r",
		Run:        connection.DBRunRead,
		Propose:    true,
		AgentUser:  "",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	_, sock, c, _, do := dbCmdServer(t, nil, conn)
	ctx := context.Background()
	agent := func() panecmd.Reply {
		return do(panecmd.Request{
			Cmd:        "db-query",
			Connection: conn.Name,
			SQL:        "SELECT 1",
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Argv:       nil,
			Cwd:        "",
			Env:        nil,
			Title:      "",
			Name:       "",
			To:         "",
			Text:       "",
			Keys:       nil,
			Lines:      0,
			Workspace:  "",
			New:        false,
			Variant:    "",
			MaxRows:    0,
			Machine:    "",
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		})
	}
	if r := agent(); r.OK || r.Code != panecmd.CodePasswordRequired {
		t.Fatalf("before the window typed a password: %+v", r)
	}
	if err := c.Call(ctx, "db.query", map[string]any{"connection": conn.Name, "sql": "SELECT 1", "password": dbtest.Password}, nil); err != nil {
		t.Fatal(err)
	}
	if r := agent(); !r.OK {
		t.Fatalf("with the password typed in the window: %+v", r)
	}

	c.Close()
	deadline := time.Now().Add(2 * time.Second)
	for {
		r := agent()
		if !r.OK && r.Code == panecmd.CodePasswordRequired {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("after the window went away: %+v", r)
		}
		time.Sleep(5 * time.Millisecond)
	}

	again := helloed(t, sock)
	if r := agent(); r.OK || r.Code != panecmd.CodePasswordRequired {
		t.Fatalf("after the window came back, before db.remember: %+v", r)
	}
	mustRemember(t, again, conn, dbtest.Password)
	if r := agent(); !r.OK {
		t.Fatalf("after db.remember: %+v", r)
	}
	if err := again.Call(ctx, "db.query", map[string]any{"connection": conn.Name, "sql": "SELECT 1"}, nil); err != nil {
		t.Errorf("the window, after db.remember: %v", err)
	}

	// 渡し直したパスワードを DB が断ったら、覚えたものを忘れて password_required（rejected）。次は missing。
	mustRemember(t, again, conn, "wrong")
	query := func() error {
		return again.Call(ctx, "db.query", map[string]any{"connection": conn.Name, "sql": "SELECT 1"}, nil)
	}
	if code, data := dbErr(t, query()); code != apphost.CodePasswordRequired || data["reason"] != "rejected" || data["passwordSource"] != nil {
		t.Errorf("a wrong password from db.remember: %d %v", code, data)
	}
	if code, data := dbErr(t, query()); code != apphost.CodePasswordRequired || data["reason"] != "missing" {
		t.Errorf("after it was refused: %d %v", code, data)
	}
}
