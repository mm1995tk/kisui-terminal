package server

import (
	"context"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/config"
	"github.com/mm1995tk/kisui-terminal/core/db"
	"github.com/mm1995tk/kisui-terminal/core/db/dbtest"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

// tabServer は、conns（ポインタの先を後から変えられる）を設定に書いたことにした serve と、持ち主の接続。
func tabServer(t *testing.T, conn *config.DBConnection) (*Server, string, *rpc.Conn) {
	t.Helper()
	srv, sock := startWith(t, func(o *Options) {
		o.DBConnections = func() ([]config.DBConnection, []config.Problem) { return []config.DBConnection{*conn}, nil }
		o.DBPasswords = &db.Passwords{
			Keychain: func(context.Context, config.DBLogin) (string, bool) { return "", false },
			File:     func(config.DBLogin) (string, bool) { return dbtest.Password, true },
		}
	})
	return srv, sock, helloed(t, sock)
}

// tabQuery は、タブ tab で sql を実行して、1 列目の値と loginKept を返す。
func tabQuery(t *testing.T, c *rpc.Conn, conn config.DBConnection, tab, sql string, kept bool) ([]string, bool, error) {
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
func tabSQL(conn config.DBConnection) (set, get string) {
	if conn.Kind == config.DBMySQL {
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
	if code, data := dbErr(t, err); code != rpc.CodeDBError || data["kind"] != string(db.KindLoginClosed) {
		t.Errorf("%s: %v", what, err)
	}
}

// SET の変数は、同じタブの次の文に続き、ほかのタブには渡らない。
func TestDBTabKeepsTheLoginAfterSet(t *testing.T) {
	bothDB(t, func(t *testing.T, conn config.DBConnection) {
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
		srv.db.mu.Lock()
		n := len(srv.db.tabs)
		srv.db.mu.Unlock()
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
	conn.Agent = config.DBPermission{Name: "free", Run: config.DBRunFree, Propose: false, AgentUser: "", ElevateTo: "", ElevateMax: 0}
	srv, _, c := tabServer(t, &conn)
	for _, p := range []map[string]any{
		{"connection": conn.Name, "sql": "SET @x = 2"},
		{"connection": conn.Name, "sql": "SET @x = 2", "tab": "a", "actor": "agent"},
	} {
		if err := c.Call(context.Background(), "db.query", p, nil); err != nil {
			t.Fatal(err)
		}
	}
	srv.db.mu.Lock()
	defer srv.db.mu.Unlock()
	if n := len(srv.db.tabs); n != 0 {
		t.Errorf("%d logins are kept", n)
	}
}

// 残したログインが、使わない時間・権限の変更・DB の側の切断で無くなったら、次の文は実行せずに断る。
func TestDBTabLoginGone(t *testing.T) {
	bothDB(t, func(t *testing.T, conn config.DBConnection) {
		srv, sock, c := tabServer(t, &conn)
		set, get := tabSQL(conn)
		keep := func() {
			t.Helper()
			if _, kept, err := tabQuery(t, c, conn, "a", set, false); err != nil || !kept {
				t.Fatalf("SET: %v %v", kept, err)
			}
		}

		keep()
		srv.db.mu.Lock()
		held := srv.db.tabs["a"]
		srv.db.mu.Unlock()
		held.turn <- struct{}{}
		held.sess.Close()
		<-held.turn
		_, _, err := tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "the connection is broken", err)
		if _, _, err := tabQuery(t, c, conn, "a", get, false); err != nil {
			t.Errorf("after the refusal: %v", err)
		}

		srv.db.mu.Lock()
		srv.db.tabIdle = 20 * time.Millisecond
		srv.db.mu.Unlock()
		keep()
		time.Sleep(300 * time.Millisecond)
		_, _, err = tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "idle", err)
		srv.db.mu.Lock()
		srv.db.tabIdle = time.Minute
		srv.db.mu.Unlock()

		keep()
		// 別の Window が持ち主になったら、残したログインを使わせない。
		c = helloed(t, sock)
		_, _, err = tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "another owner", err)

		keep()
		conn.Human = config.DBPermission{Name: "reader", Run: config.DBRunRead, Propose: false, AgentUser: "", ElevateTo: "", ElevateMax: 0}
		_, _, err = tabQuery(t, c, conn, "a", get, true)
		wantClosed(t, "the permission changed", err)
	})
}
