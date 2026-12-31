package server

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// ターミナルでないペインも、kisui pane list に種類と一緒に出て、id で閉じられる。文字は読めず、打てない。届くのは、開いた
// ペインからだけ。引き継いだあとも同じ。
func TestPaneCommandsOnExtras(t *testing.T) {
	srv, sock, w, _ := appServer(t)
	first := listWS(t, w.c).find(w.ws).Terms[0]
	dir := workspace.NormalizePath(t.TempDir())
	img := openFile(t, srv, sock, first, filepath.Join(dir, "a.png"))
	r := paneCmdDo(t, sock, appRequestOf(first, termToken(t, srv, first), fakeAppName, filepath.Join(dir, "a.txt")))
	if !r.OK {
		t.Fatalf("open the app: %+v", r)
	}
	w.id = r.ID
	w.open()
	other := createTerm(t, w.c, map[string]any{"workspaceId": w.ws})
	tokens := map[string]string{first: termToken(t, srv, first), other: termToken(t, srv, other)}
	do := func(from, cmd, to string) panecmd.Reply {
		t.Helper()
		var rq panecmd.Request
		rq.Cmd, rq.Pane, rq.Token, rq.To = cmd, from, tokens[from], to
		rq.Text, rq.Keys = "x", []string{"enter"}
		return paneCmdDo(t, sock, rq)
	}
	list := func(from string) []panecmd.PaneInfo {
		t.Helper()
		r := do(from, "list", "")
		if !r.OK {
			t.Fatalf("list: %+v", r)
		}
		return r.Panes
	}
	check := func() {
		t.Helper()
		got := list(first)
		if len(got) != 3 {
			t.Fatalf("list: %+v", got)
		}
		for i, want := range []struct{ id, kind, path string }{
			{first, panecmd.KindTerminal, ""}, {img, "image", filepath.Join(dir, "a.png")}, {w.id, fakeAppName, filepath.Join(dir, "a.txt")},
		} {
			g := got[i]
			if g.ID != want.id || g.Kind != want.kind || g.Path != want.path || !g.Alive || g.Tab != w.ws || (want.path != "" && g.Cwd != dir) {
				t.Errorf("list[%d] = %+v, want %+v", i, g, want)
			}
		}
		if got := list(other); len(got) != 1 || got[0].ID != other {
			t.Errorf("a pane that opened nothing lists %+v", got)
		}
		if r := do(other, "close", img); !outOfReach(r) {
			t.Errorf("closing the image from another pane: %+v", r)
		}
		for cmd, want := range map[string]string{"read": "this pane has no text to read", "send": "this pane does not take text or keys", "keys": "this pane does not take text or keys"} {
			if r := do(first, cmd, img); r.OK || r.Error != want {
				t.Errorf("%s on the image: %+v", cmd, r)
			}
		}
	}
	check()
	handOver(t, w.c, sock)
	w = newAppWindow(t, sock, w.ws, w.id)
	check()

	w.open()
	w.send(unsavedNow(true))
	w.waitReplies(1)
	if r := do(first, "close", w.id); r.OK || len(w.panes()) != 1 {
		t.Errorf("closing an app with unsaved changes: %+v", r)
	}
	if r := do(first, "close", img); !r.OK || r.ID != img {
		t.Errorf("closing the image: %+v", r)
	}
	if got := list(first); len(got) != 2 {
		t.Errorf("after closing the image: %+v", got)
	}
}

// ターミナルでないペインの id の形の名前は付けられない。
func TestNameLikeExtraID(t *testing.T) {
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	_, first := createWS(t, c)
	p, err := srv.panes.Get(first)
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.panes.SetName(p, "x1"); !errors.Is(err, workspace.ErrNameLikeID) {
		t.Errorf("the name x1: %v", err)
	}
}
