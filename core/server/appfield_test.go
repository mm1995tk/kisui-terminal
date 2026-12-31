package server

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/apps"
)

// openField は、欄 w.id を開く。
func (w *appWindow) openField(name string) (r apps.OpenResult, err error) {
	p := map[string]any{"workspaceId": "", "id": w.id, "field": map[string]any{"app": fakeAppName, "name": name}}
	err = w.c.Call(context.Background(), "app.open", p, &r)
	return r, err
}

// 欄の App は、ペイン無しで動き、見るのをやめるか、接続が切れると終わる。
func TestAppField(t *testing.T) {
	srv, sock, first, _ := appServer(t)
	w := newAppWindow(t, sock, "", "field-1")
	if w.trySend(echo(1)) == nil {
		t.Error("sent to a field that is not open")
	}
	if err := w.c.Call(context.Background(), "app.open", map[string]any{"workspaceId": "", "id": w.id}, nil); !isCode(err, rpc.CodeInvalidParams) {
		t.Errorf("app.open with neither a workspace nor a field: %v", err)
	}
	for _, name := range []string{"", "../query.sql", "-x"} {
		if _, err := w.openField(name); !isCode(err, rpc.CodeInvalidParams) {
			t.Errorf("a field named %q: %v", name, err)
		}
	}
	r, err := w.openField("query.sql")
	if err != nil {
		t.Fatal(err)
	}
	w.send(echo(5), envAsk(apphost.EnvAppWorkspace))
	got := w.waitReplies(2)
	if got[0].Echo != 5 || got[0].Cwd != string(filepath.Separator) || got[1].Env != apphost.EnvAppWorkspace+"=" {
		t.Errorf("replies: %+v", got)
	}
	if x, err := srv.apps.Collect(new(unixsock.FDList), []string{apps.AcceptsApps}); err != nil || len(x.Apps) != 0 {
		t.Errorf("a field is one of the %d apps that are handed over (%v)", len(x.Apps), err)
	}
	a := srv.apps.Get(w.id)
	if again, err := w.openField("query.sql"); err != nil || again.PID != r.PID {
		t.Errorf("opened again: %+v %v, want pid %d", again, err, r.PID)
	} else if err := w.c.Notify("app.leave", map[string]any{"workspaceId": "", "id": w.id, "view": again.View}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the end of the field that was left", func() bool { return a.ProgressForTest(t).Done })
	if srv.apps.Get(w.id) != nil {
		t.Error("the field that was left is still there")
	}

	w.id, w.seq = "field-2", 0
	if _, err := w.openField("query.sql"); err != nil {
		t.Fatal(err)
	}
	b := srv.apps.Get(w.id)
	w.c.Close()
	waitFor(t, "the end of the field whose window is gone", func() bool { return b.ProgressForTest(t).Done })
	_ = first
}

// 自分で落ちた欄の App は、Window に知らせる。
func TestAppFieldFails(t *testing.T) {
	_, sock, _, _ := appServer(t)
	w := newAppWindow(t, sock, "", "field-1")
	if _, err := w.openField("query.sql"); err != nil {
		t.Fatal(err)
	}
	w.send(exitWith(3))
	if e := w.waitExit(); e.Code != 3 || !strings.Contains(e.Error, "leaving") {
		t.Errorf("app.exit: %+v", e)
	}
	if _, err := w.openField("query.sql"); err != nil {
		t.Errorf("starting it again: %v", err)
	}
}
