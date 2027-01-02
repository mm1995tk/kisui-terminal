package backend_test

import (
	"context"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/server/servertest"
	"github.com/mm1995tk/kisui-terminal/app/core/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver/dbtest"
)

// tabServer は、conn（ポインタの先を後から変えられる）を設定に書いたことにした serve のソケットと、持ち主の接続。
// idle は、残したログインを持っておく時間（0 なら本物のまま）。
func tabServer(t *testing.T, conn *connection.DBConnection, idle time.Duration) (string, *servertest.Conn) {
	t.Helper()
	_, sock := startDB(t, backend.Options{
		Connections: func() ([]connection.DBConnection, []settings.Problem) { return []connection.DBConnection{*conn}, nil },
		Passwords: &driver.Passwords{
			Keychain: noKeychain,
			File:     func(connection.DBLogin) (string, bool) { return dbtest.Password, true },
		},
		HistoryDir:  t.TempDir(),
		TabIdle:     idle,
		ProposeWait: 0,
	})
	return sock, helloed(t, sock)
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
		w := watchDB(t, conn)
		_, c := tabServer(t, &conn, 0)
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
		w.wait(1, "only the login of the tab is open")
		if err := c.Call(context.Background(), "db.releaseLogin", map[string]any{"tab": "a"}, nil); err != nil {
			t.Fatal(err)
		}
		w.wait(0, "the login of the tab is closed")
		_, _, err := tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "released", err)
	})
}

// エージェントの文と、タブの id の無い文は、ログインを残さない。
func TestDBTabOnlyForTheWindow(t *testing.T) {
	conn := dbtest.MySQL(t)
	conn.Agent = connection.DBPermission{Name: "free", Run: connection.DBRunFree, Propose: false, AgentUser: "", ElevateTo: "", ElevateMax: 0}
	w := watchDB(t, conn)
	_, c := tabServer(t, &conn, 0)
	for _, p := range []map[string]any{
		{"connection": conn.Name, "sql": "SET @x = 2"},
		{"connection": conn.Name, "sql": "SET @x = 2", "tab": "a", "actor": "agent"},
	} {
		if err := c.Call(context.Background(), "db.query", p, nil); err != nil {
			t.Fatal(err)
		}
	}
	w.wait(0, "no login is kept")
}

// 残したログインが、DB の側の切断・持ち主の入れ替わり・権限の変更で無くなったら、次の文は実行せずに断る。
func TestDBTabLoginGone(t *testing.T) {
	bothDB(t, func(t *testing.T, conn connection.DBConnection) {
		w := watchDB(t, conn)
		sock, c := tabServer(t, &conn, 0)
		set, get := tabSQL(conn)
		keep := func() {
			t.Helper()
			if _, kept, err := tabQuery(t, c, conn, "a", set, false); err != nil || !kept {
				t.Fatalf("SET: %v %v", kept, err)
			}
		}

		keep()
		w.wait(1, "the login of the tab is open")
		w.closeAll()
		_, _, err := tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "the connection is broken", err)
		if _, _, err := tabQuery(t, c, conn, "a", get, false); err != nil {
			t.Errorf("after the refusal: %v", err)
		}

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

// 残したログインは、使わないまま決めた時間が過ぎたら切る。次の文は実行せずに断る。
func TestDBTabLoginIdle(t *testing.T) {
	bothDB(t, func(t *testing.T, conn connection.DBConnection) {
		w := watchDB(t, conn)
		_, c := tabServer(t, &conn, 20*time.Millisecond)
		set, get := tabSQL(conn)
		if _, kept, err := tabQuery(t, c, conn, "a", set, false); err != nil || !kept {
			t.Fatalf("SET: %v %v", kept, err)
		}
		w.wait(0, "the login is closed")
		_, _, err := tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "idle", err)
	})
}
