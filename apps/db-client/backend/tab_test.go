package backend

import (
	"context"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/driver"
	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/driver/dbtest"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/server/servertest"
	"github.com/mm1995tk/kisui-terminal/core/settings"
)

// tabServer は、conns（ポインタの先を後から変えられる）を設定に書いたことにした serve と、持ち主の接続。
func tabServer(t *testing.T, conn *connection.DBConnection) (*dbHarness, string, *servertest.Conn) {
	t.Helper()
	srv, sock := startDB(t, options{
		Connections: func() ([]connection.DBConnection, []settings.Problem) { return []connection.DBConnection{*conn}, nil },
		Passwords: &driver.Passwords{
			Keychain: func(context.Context, connection.DBLogin) (string, bool) { return "", false },
			File:     func(connection.DBLogin) (string, bool) { return dbtest.Password, true },
		},
		HistoryDir: t.TempDir(),
	})
	return srv, sock, helloed(t, sock)
}

// tabQuery は、タブ tab で sql を実行して、1 列目の値と loginKept を返す。
func tabQuery(t *testing.T, c *servertest.Conn, conn connection.DBConnection, tab, sql string, kept bool) ([]string, bool, error) {
	t.Helper()
	var res struct {
		dbResult
		LoginKept bool `json:"loginKept"`
	}
	err := c.Call(context.Background(), "db.query", map[string]any{"connection": conn.Name, "sql": sql, "tab": tab, "loginKept": kept}, &res)
	var out []string
	for _, r := range res.Rows {
		if r[0] != nil {
			out = append(out, *r[0])
		}
	}
	return out, res.LoginKept, err
}

// tabSQL は、変数を作る文と、その変数で絞る SELECT。
func tabSQL(conn connection.DBConnection) (set, get string) {
	if conn.Kind == connection.DBMySQL {
		return "SET @x = 2", "SELECT n FROM (SELECT 1 AS n UNION SELECT 2) AS v WHERE n = @x"
	}
	return "SET my.x = '2'", "SELECT n FROM (VALUES (1), (2)) AS v(n) WHERE n = current_setting('my.x', true)::int"
}

// wantClosed は、err が「残したログインがもう無い」の断りか。
func wantClosed(t *testing.T, what string, err error) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: the statement ran", what)
		return
	}
	if code, data := dbErr(t, err); code != apphost.CodeDBError || data["kind"] != string(driver.KindLoginClosed) {
		t.Errorf("%s: %v", what, err)
	}
}

// SET の変数は、同じタブの次の文に続き、ほかのタブには渡らない。
func TestDBTabKeepsTheLoginAfterSet(t *testing.T) {
	bothDB(t, func(t *testing.T, conn connection.DBConnection) {
		srv, _, c := tabServer(t, &conn)
		set, get := tabSQL(conn)
		if _, kept, err := tabQuery(t, c, conn, "a", "SELECT 1", false); err != nil || kept {
			t.Errorf("a login is kept without a SET: %v %v", kept, err)
		}
		if _, kept, err := tabQuery(t, c, conn, "a", set, false); err != nil || !kept {
			t.Fatalf("SET: %v %v", kept, err)
		}
		if got, kept, err := tabQuery(t, c, conn, "a", get, true); err != nil || !kept || len(got) != 1 || got[0] != "2" {
			t.Errorf("the same tab: %v %v %v", got, kept, err)
		}
		if got, kept, err := tabQuery(t, c, conn, "b", get, false); err != nil || kept || len(got) != 0 {
			t.Errorf("another tab: %v %v %v", got, kept, err)
		}
		// 文が失敗しても、変数は残る。
		if _, _, err := tabQuery(t, c, conn, "a", "SELECT nosuch", true); err == nil {
			t.Error("no error")
		}
		if got, _, err := tabQuery(t, c, conn, "a", get, true); err != nil || len(got) != 1 {
			t.Errorf("after an error: %v %v", got, err)
		}
		if err := c.Call(context.Background(), "db.releaseLogin", map[string]any{"tab": "a"}, nil); err != nil {
			t.Fatal(err)
		}
		srv.m.mu.Lock()
		n := len(srv.m.tabs)
		srv.m.mu.Unlock()
		if n != 0 {
			t.Errorf("%d logins are kept", n)
		}
		_, _, err := tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "released", err)
	})
}

// エージェントの文と、タブの id の無い文は、ログインを残さない。
func TestDBTabOnlyForTheWindow(t *testing.T) {
	conn := dbtest.MySQL(t)
	conn.Agent = connection.DBPermission{Name: "free", Run: connection.DBRunFree, Propose: false, AgentUser: "", ElevateTo: "", ElevateMax: 0}
	srv, _, c := tabServer(t, &conn)
	for _, p := range []map[string]any{
		{"connection": conn.Name, "sql": "SET @x = 2"},
		{"connection": conn.Name, "sql": "SET @x = 2", "tab": "a", "actor": "agent"},
	} {
		if err := c.Call(context.Background(), "db.query", p, nil); err != nil {
			t.Fatal(err)
		}
	}
	srv.m.mu.Lock()
	defer srv.m.mu.Unlock()
	if n := len(srv.m.tabs); n != 0 {
		t.Errorf("%d logins are kept", n)
	}
}

// 残したログインが、使わない時間・権限の変更・DB の側の切断で無くなったら、次の文は実行せずに断る。
func TestDBTabLoginGone(t *testing.T) {
	bothDB(t, func(t *testing.T, conn connection.DBConnection) {
		srv, sock, c := tabServer(t, &conn)
		set, get := tabSQL(conn)
		keep := func() {
			t.Helper()
			if _, kept, err := tabQuery(t, c, conn, "a", set, false); err != nil || !kept {
				t.Fatalf("SET: %v %v", kept, err)
			}
		}

		keep()
		srv.m.mu.Lock()
		held := srv.m.tabs["a"]
		srv.m.mu.Unlock()
		held.turn <- struct{}{}
		held.sess.Close()
		<-held.turn
		_, _, err := tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "the connection is broken", err)
		if _, _, err := tabQuery(t, c, conn, "a", get, false); err != nil {
			t.Errorf("after the refusal: %v", err)
		}

		srv.m.mu.Lock()
		srv.m.tabIdle = 20 * time.Millisecond
		srv.m.mu.Unlock()
		keep()
		time.Sleep(300 * time.Millisecond)
		_, _, err = tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "idle", err)
		srv.m.mu.Lock()
		srv.m.tabIdle = time.Minute
		srv.m.mu.Unlock()

		keep()
		// 別の Window が持ち主になったら、残したログインを使わせない。
		c = helloed(t, sock)
		_, _, err = tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "another owner", err)

		keep()
		conn.Human = connection.DBPermission{Name: "reader", Run: connection.DBRunRead, Propose: false, AgentUser: "", ElevateTo: "", ElevateMax: 0}
		_, _, err = tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "the permission changed", err)
	})
}
