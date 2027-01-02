package backend_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server"
	"github.com/mm1995tk/kisui-terminal/app/core/server/servertest"
	"github.com/mm1995tk/kisui-terminal/app/core/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver/dbtest"
)

// dbCmdServer は、接続 conns を設定に持つ serve と、その GUI の役（c・nt）と、ペインの中のコマンドの役（do）を用意する。
// password は、ファイル（~/.pgpass など）にあることにするパスワード（nil なら、どこにも無い）。
func dbCmdServer(t *testing.T, password *string, conns ...connection.DBConnection) (srv *server.Server, sock string, c *servertest.Conn, nt *servertest.Notes, do func(panecmd.Request) panecmd.Reply) {
	t.Helper()
	return dbCmdServerWaiting(t, 0, password, conns...)
}

// dbCmdServerWaiting は dbCmdServer に、kisui db propose が GUI の答えを待つ時間（0 なら本物のまま）を足したもの。
func dbCmdServerWaiting(t *testing.T, proposeWait time.Duration, password *string, conns ...connection.DBConnection) (srv *server.Server, sock string, c *servertest.Conn, nt *servertest.Notes, do func(panecmd.Request) panecmd.Reply) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	pw := &driver.Passwords{
		Keychain: noKeychain,
		File: func(connection.DBLogin) (string, bool) {
			if password == nil {
				return "", false
			}
			return *password, true
		},
	}
	srv, sock = startDB(t, backend.Options{
		Connections: func() ([]connection.DBConnection, []settings.Problem) { return conns, nil },
		Passwords:   pw,
		HistoryDir:  t.TempDir(),
		TabIdle:     0,
		ProposeWait: proposeWait,
	})
	c, nt = servertest.Connect(t, sock)
	pane := servertest.OpenPane(t, srv, sock, c)
	return srv, sock, c, nt, func(rq panecmd.Request) panecmd.Reply { return pane.Do(t, rq) }
}

// kisui db のコマンドは、エージェントの権限の実行の段階に従う：「しない」と権限を書いていない接続は DB につながずに断り、
// 「読むだけ」は DB が書き込みを断り、「自由」は書ける。スキーマの一覧は、どの段階でも読める。実行した文は、エージェントの文として履歴に残る。
func TestDBCmdPermission(t *testing.T) {
	bothDB(t, func(t *testing.T, conn connection.DBConnection) {
		variant := func(name string, agent connection.DBPermission) connection.DBConnection {
			c := conn
			c.Variant, c.Agent = name, agent
			return c
		}
		password := dbtest.Password
		_, _, c, _, do := dbCmdServer(t, &password,
			variant("plain", connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			}),
			variant("free", connection.DBPermission{
				Name:       "free",
				Run:        connection.DBRunFree,
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			}),
			variant("read", connection.DBPermission{
				Name:       "r",
				Run:        connection.DBRunRead,
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			}),
			variant("none", connection.DBPermission{
				Name:       "n",
				Run:        connection.DBRunNone,
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			}),
		)
		query := func(variant, sql string) (dbResult, panecmd.Reply) {
			r := do(panecmd.Request{
				Cmd:        "db-query",
				Connection: conn.Name,
				Variant:    variant,
				SQL:        sql,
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
				MaxRows:    0,
				Machine:    "",
				Command:    "",
				Args:       nil,
				Long:       false,
				Probe:      false,
				Program:    "",
			})
			var res dbResult
			if r.OK {
				if err := json.Unmarshal(r.DB, &res); err != nil {
					t.Fatal(err)
				}
			}
			return res, r
		}
		table := "t_server_dbcmd_perm"
		// 人（Window）が表を用意する。
		for _, sql := range []string{"DROP TABLE IF EXISTS " + table, "CREATE TABLE " + table + " (id INT)", "INSERT INTO " + table + " VALUES (1)"} {
			if err := c.Call(context.Background(), "db.query", map[string]any{"connection": conn.Name, "variant": "plain", "sql": sql}, nil); err != nil {
				t.Fatalf("%s: %v", sql, err)
			}
		}
		for _, v := range []string{"plain", "none"} {
			if _, r := query(v, "SELECT 1"); r.OK || r.Code != panecmd.CodeDenied || strings.Contains(r.Error, "rpc error") {
				t.Errorf("%s: SELECT: %+v", v, r)
			}
			var cat driver.Catalog
			r := do(panecmd.Request{
				Cmd:        "db-schema",
				Connection: conn.Name,
				Variant:    v,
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
				SQL:        "",
				MaxRows:    0,
				Machine:    "",
				Command:    "",
				Args:       nil,
				Long:       false,
				Probe:      false,
				Program:    "",
			})
			if !r.OK || json.Unmarshal(r.DB, &cat) != nil || len(cat.Schemas) == 0 {
				t.Errorf("%s: db-schema: %+v", v, r)
			}
		}
		if _, r := query("read", "UPDATE "+table+" SET id = 3"); r.OK || r.Code != "" {
			t.Errorf("read: UPDATE: %+v", r)
		}
		if res, r := query("read", "SELECT id FROM "+table); !r.OK || len(res.Rows) != 1 || *res.Rows[0][0] != "1" {
			t.Errorf("read: SELECT: %+v %+v", res, r)
		}
		if res, r := query("free", "UPDATE "+table+" SET id = 2"); !r.OK || res.RowsAffected == nil || *res.RowsAffected != 1 {
			t.Errorf("free: UPDATE: %+v %+v", res, r)
		}
		// 行数の上限は、コマンドの MaxRows。
		if err := c.Call(context.Background(), "db.query", map[string]any{"connection": conn.Name, "variant": "plain", "sql": "INSERT INTO " + table + " VALUES (5), (6)"}, nil); err != nil {
			t.Fatal(err)
		}
		r := do(panecmd.Request{
			Cmd:        "db-query",
			Connection: conn.Name,
			Variant:    "free",
			SQL:        "SELECT id FROM " + table,
			MaxRows:    2,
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
			Machine:    "",
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		})
		var cut dbResult
		if !r.OK || json.Unmarshal(r.DB, &cut) != nil || len(cut.Rows) != 2 || !cut.Truncated {
			t.Errorf("MaxRows: %+v %+v", cut, r)
		}
		// 無い接続・変種を付けない指し方は not-found。別のマシンは指せない。
		for _, rq := range []panecmd.Request{
			{
				Cmd:        "db-query",
				Connection: "nope",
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
			},
			{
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
			},
			{
				Cmd:        "db-schema",
				Connection: conn.Name,
				Variant:    "nope",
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
				SQL:        "",
				MaxRows:    0,
				Machine:    "",
				Command:    "",
				Args:       nil,
				Long:       false,
				Probe:      false,
				Program:    "",
			},
			{
				Cmd:        "db-propose",
				Connection: "nope",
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
			},
		} {
			if r := do(rq); r.OK || r.Code != panecmd.CodeNotFound {
				t.Errorf("%+v: %+v", rq, r)
			}
		}
		if r := do(panecmd.Request{
			Cmd:        "db-connections",
			Machine:    "dev",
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
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		}); r.OK || !strings.Contains(r.Error, "does not take a machine") {
			t.Errorf("with a machine: %+v", r)
		}
		// 履歴：エージェントが DB に送った文は、エージェントの文として残る。断られて送らなかった文は残らない。
		type history struct {
			Entries []driver.HistoryEntry `json:"entries"`
		}
		var free, human history
		if err := c.Call(context.Background(), "db.history", map[string]any{"connection": conn.Name, "variant": "free"}, &free); err != nil {
			t.Fatal(err)
		}
		if len(free.Entries) != 2 || free.Entries[1].Actor != "agent" || !strings.HasPrefix(free.Entries[1].SQL, "UPDATE") {
			t.Errorf("history of free: %+v", free.Entries)
		}
		if err := c.Call(context.Background(), "db.history", map[string]any{"connection": conn.Name, "variant": "plain"}, &human); err != nil {
			t.Fatal(err)
		}
		if len(human.Entries) != 4 {
			t.Errorf("history of plain: %+v", human.Entries)
		}
		for _, e := range human.Entries {
			if e.Actor != "" {
				t.Errorf("history of plain: a statement of the window is marked as the agent's: %+v", e)
			}
		}
	})
}

// 一覧は DB につながずに返し、エージェントにしてよいことが入っている。パスワードがどこにも無ければ、聞かずに断る。
func TestDBCmdConnectionsAndPassword(t *testing.T) {
	conn := dbtest.Postgres(t)
	conn.Agent = connection.DBPermission{
		Name:       "r",
		Run:        connection.DBRunRead,
		Propose:    true,
		AgentUser:  "",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	_, _, _, _, do := dbCmdServer(t, nil, conn)
	r := do(panecmd.Request{
		Cmd:        "db-connections",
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
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	var list backend.DBConnectionsResult
	if !r.OK || json.Unmarshal(r.DB, &list) != nil || len(list.Connections) != 1 {
		t.Fatalf("db-connections: %+v", r)
	}
	if got := list.Connections[0]; got.Name != conn.Name || got.Agent != (backend.DBAgentAccess{
		Permission: "r",
		Run:        connection.DBRunRead,
		Propose:    true,
		User:       conn.User,
		Elevate:    nil,
		Elevated:   nil,
	}) {
		t.Errorf("db-connections: %+v", got)
	}
	for _, cmd := range []string{"db-query", "db-schema"} {
		if r := do(panecmd.Request{
			Cmd:        cmd,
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
		}); r.OK || r.Code != panecmd.CodePasswordRequired {
			t.Errorf("%s without a password: %+v", cmd, r)
		}
	}
}

// コマンドが切れたら（止められた）、動かしていた文を取り消す。
func TestDBCmdCancelledWhenTheCommandGoesAway(t *testing.T) {
	conn := dbtest.Postgres(t)
	conn.Agent = connection.DBPermission{
		Name:       "r",
		Run:        connection.DBRunRead,
		Propose:    false,
		AgentUser:  "",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	password := dbtest.Password
	srv, sock, c, _, _ := dbCmdServer(t, &password, conn)
	pane := servertest.OpenPane(t, srv, sock, c)
	w := watchDB(t, conn)
	nc := pane.Send(t, panecmd.Request{
		Cmd:        "db-query",
		Pane:       "",
		Token:      "",
		Connection: conn.Name,
		SQL:        "SELECT pg_sleep(60)",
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
	running := func() int {
		return len(w.column("SELECT pid::text FROM pg_stat_activity WHERE state = 'active' AND query = 'SELECT pg_sleep(60)'"))
	}
	servertest.WaitFor(t, "the statement runs", func() bool { return running() == 1 })
	// 接続の最初の 1 行を待つための期限（primaryConn の 5 秒）を過ぎても、コマンドが切れたことにはしない（文は動き続ける）
	time.Sleep(5200 * time.Millisecond)
	if running() != 1 {
		t.Fatal("the statement was cancelled while the command was still waiting")
	}
	nc.Close()
	servertest.WaitFor(t, "the statement is cancelled", func() bool { return running() == 0 })
}

// kisui db propose は、権限が許すときだけ GUI に db.propose を通知し、GUI の db.proposed を待って返す。
// 権限を書いていない接続では書ける。人が断れば declined。
func TestDBCmdPropose(t *testing.T) {
	conn := connection.DBConnection{
		Name:     "shop",
		Kind:     connection.DBPostgres,
		Host:     "localhost",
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
	variant := func(name string, agent connection.DBPermission) connection.DBConnection {
		c := conn
		c.Variant, c.Agent = name, agent
		return c
	}
	plain := conn
	plain.Name = "plain"
	_, _, c, nt, do := dbCmdServer(t, nil, plain,
		variant("yes", connection.DBPermission{
			Name:       "p",
			Run:        connection.DBRunNone,
			Propose:    true,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		}),
		variant("no", connection.DBPermission{
			Name:       "free",
			Run:        connection.DBRunFree,
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		}),
	)
	type proposeParams struct {
		ID         string `json:"id"`
		Connection string `json:"connection"`
		Variant    string `json:"variant"`
		SQL        string `json:"sql"`
	}
	// GUI の役：届いた db.propose の n 番目（1 から）の中身
	nth := func(n int) proposeParams {
		var p proposeParams
		servertest.WaitFor(t, "db.propose", func() bool {
			all := nt.All("db.propose")
			if len(all) < n {
				return false
			}
			_ = json.Unmarshal(all[n-1], &p)
			return true
		})
		return p
	}
	done := make(chan panecmd.Reply, 1)
	propose := func(connection, variant, sql string) {
		go func() {
			done <- do(panecmd.Request{
				Cmd:        "db-propose",
				Connection: connection,
				Variant:    variant,
				SQL:        sql,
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
				MaxRows:    0,
				Machine:    "",
				Command:    "",
				Args:       nil,
				Long:       false,
				Probe:      false,
				Program:    "",
			})
		}()
	}

	// 権限が許さなければ、GUI に頼まずに断る（実行は自由でも、入力欄に書くのは別）
	if r := do(panecmd.Request{
		Cmd:        "db-propose",
		Connection: "shop",
		Variant:    "no",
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
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); r.OK || r.Code != panecmd.CodeDenied {
		t.Fatalf("without propose: %+v", r)
	}
	for _, sql := range []string{"", "  \n", strings.Repeat("x", driver.MaxHistorySQL+1), "a\x00b"} {
		if r := do(panecmd.Request{
			Cmd:        "db-propose",
			Connection: "shop",
			Variant:    "yes",
			SQL:        sql,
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
			MaxRows:    0,
			Machine:    "",
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		}); r.OK {
			t.Fatalf("a bad SQL was taken: %d bytes", len(sql))
		}
	}
	if n := len(nt.All("db.propose")); n != 0 {
		t.Fatalf("asked the window %d times for what is refused", n)
	}

	// 書けた
	propose("shop", "yes", "UPDATE t SET a = 1")
	p := nth(1)
	if p.ID == "" || p.Connection != "shop" || p.Variant != "yes" || p.SQL != "UPDATE t SET a = 1" {
		t.Fatalf("db.propose: %+v", p)
	}
	if err := c.Notify("db.proposed", map[string]any{"id": p.ID, "status": "written"}); err != nil {
		t.Fatal(err)
	}
	if r := <-done; !r.OK {
		t.Fatalf("written: %+v", r)
	}

	// 権限を書いていない接続（変種も無い）でも書ける。人が断れば declined
	propose("plain", "", "SELECT 2")
	p = nth(2)
	if p.Connection != "plain" || p.Variant != "" {
		t.Fatalf("db.propose of a connection without a permission: %+v", p)
	}
	if err := c.Notify("db.proposed", map[string]any{"id": p.ID, "status": "declined"}); err != nil {
		t.Fatal(err)
	}
	if r := <-done; r.OK || r.Code != panecmd.CodeDeclined {
		t.Fatalf("declined: %+v", r)
	}

	// GUI が書けなければ（ワークスペースが無いなど）、その理由で断る
	propose("plain", "", "SELECT 3")
	p = nth(3)
	if err := c.Notify("db.proposed", map[string]any{"id": p.ID, "error": "there is no workspace"}); err != nil {
		t.Fatal(err)
	}
	if r := <-done; r.OK || r.Error != "there is no workspace" || r.Code != "" {
		t.Fatalf("refused by the window: %+v", r)
	}
}

// 人が答えなければ、kisui db propose は時間切れで断り、GUI に取り下げを知らせる。遅れて来た答えは捨てる。
func TestDBCmdProposeTimeout(t *testing.T) {
	_, _, c, nt, do := dbCmdServerWaiting(t, 50*time.Millisecond, nil, rememberConn)
	r := do(panecmd.Request{
		Cmd:        "db-propose",
		Connection: rememberConn.Name,
		SQL:        "SELECT 4",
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
	if r.OK || r.Error != "nobody answered in the window in time, so the SQL was not written" {
		t.Fatalf("no answer: %+v", r)
	}
	var id [2]string
	for i, method := range []string{"db.propose", "db.proposeCancel"} {
		servertest.WaitFor(t, method, func() bool { return len(nt.All(method)) == 1 })
		var got struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(nt.All(method)[0], &got); err != nil {
			t.Fatal(err)
		}
		id[i] = got.ID
	}
	if id[0] == "" || id[0] != id[1] {
		t.Errorf("asked %q, withdrew %q", id[0], id[1])
	}
	if err := c.Notify("db.proposed", map[string]any{"id": id[0], "status": "written"}); err != nil {
		t.Fatal(err)
	}
}

// GUI がつながっていなければ、kisui db propose は断る。
func TestDBCmdProposeWithoutWindow(t *testing.T) {
	conn := connection.DBConnection{
		Name:     "shop",
		Kind:     connection.DBPostgres,
		Host:     "localhost",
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
	_, _, c, _, do := dbCmdServer(t, nil, conn)
	c.Close()
	var r panecmd.Reply
	servertest.WaitFor(t, "the window is gone", func() bool {
		r = do(panecmd.Request{
			Cmd:        "db-propose",
			Connection: "shop",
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
		return !r.OK && r.Error == apphost.ErrNoWindow.Error()
	})
}
