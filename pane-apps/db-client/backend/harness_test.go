package backend_test

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/server"
	"github.com/mm1995tk/kisui-terminal/app/core/server/servertest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver/dbtest"
)

func TestMain(m *testing.M) {
	code := m.Run()
	dbtest.Stop() // bothDB などが立てた DB のサーバー
	os.Exit(code)
}

// startDB は、opts の DB の裏の処理を差し込んだ serve を動かす。
func startDB(t *testing.T, opts backend.Options) (*server.Server, string) {
	t.Helper()
	return servertest.Start(t, backend.SpecWith(opts), nil)
}

// noKeychain は、何も入っていないキーチェーン。
func noKeychain(context.Context, string, string) (string, bool) { return "", false }

// helloed は、session.hello を済ませた接続（持ち主になる）。
func helloed(t *testing.T, sock string) *servertest.Conn {
	t.Helper()
	c, _ := servertest.Connect(t, sock)
	return c
}

// dbWatch は、DB のサーバーの側から、kisui serve のログインを見る。
type dbWatch struct {
	t    *testing.T
	kind string
	sess driver.Session
	// before は、見始めたときにあったログイン（ほかのテストのもの）。
	before []string
}

func watchDB(t *testing.T, conn connection.DBConnection) *dbWatch {
	t.Helper()
	sess, err := driver.Open(context.Background(), dbtest.Login(conn), dbtest.Password)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(sess.Close)
	w := &dbWatch{t: t, kind: conn.Kind, sess: sess, before: nil}
	w.before = w.logins()
	return w
}

func (w *dbWatch) column(sql string) []string {
	w.t.Helper()
	res, err := w.sess.Query(context.Background(), sql, driver.QueryOptions{MaxRows: 0, Offset: 0, OrderBy: 0, Desc: false, Schema: ""})
	if err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
	var out []string
	for _, r := range res.Rows {
		out = append(out, *r[0])
	}
	return out
}

// logins は、見始めてから増えたログインの id。
func (w *dbWatch) logins() []string {
	w.t.Helper()
	sql := "SELECT pid::text FROM pg_stat_activity WHERE backend_type = 'client backend' AND pid <> pg_backend_pid()"
	if w.kind == connection.DBMySQL {
		sql = "SELECT ID FROM information_schema.PROCESSLIST WHERE ID <> CONNECTION_ID()"
	}
	return slices.DeleteFunc(w.column(sql), func(id string) bool { return slices.Contains(w.before, id) })
}

// wait は、増えたログインが n 個になるまで待つ。
func (w *dbWatch) wait(n int, what string) {
	w.t.Helper()
	servertest.WaitFor(w.t, what, func() bool { return len(w.logins()) == n })
}

// closeAll は、増えたログインを DB の側から切る。
func (w *dbWatch) closeAll() {
	w.t.Helper()
	for _, id := range w.logins() {
		if w.kind == connection.DBMySQL {
			w.column("KILL " + id)
		} else {
			w.column("SELECT pg_terminate_backend(" + id + ")::text")
		}
	}
	w.wait(0, "the logins are closed")
}
