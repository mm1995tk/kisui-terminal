package ctlclient_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli/ctlclient"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// only is the target outside of kisui-terminal and herdr.
var only = ctlclient.Target{Workspace: "", Otherwise: ctlclient.Only{}}

// isolate points the socket directory at a fresh place, and clears the variables
// that say to an editor where to link its socket.
func isolate(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	for _, k := range []string{core.EnvHerdr, core.EnvHerdrWorkspace, core.EnvHerdrPane} {
		t.Setenv(k, "")
	}
	dir, err := core.SocketDir(buildinfo.Suffix(), true)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func listen(t *testing.T, path string) *core.CtlServer {
	t.Helper()
	srv, err := core.ListenCtl(path, func(core.CtlRequest) core.CtlResponse { return core.CtlResponse{OK: true, Error: "", Message: ""} })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	return srv
}

func TestFindSocketUsesTheOnlyEditor(t *testing.T) {
	dir := isolate(t)
	if _, err := ctlclient.FindSocket(only); err == nil {
		t.Fatal("nothing running: expected error")
	}
	// A socket left behind by a killed editor, and a stray file, are skipped.
	if err := os.WriteFile(filepath.Join(dir, "7.sock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ctlclient.FindSocket(only); err == nil {
		t.Fatal("only a dead socket: expected error")
	}
	one := listen(t, filepath.Join(dir, "1.sock"))
	if got, err := ctlclient.FindSocket(only); err != nil || got != one.Path {
		t.Fatalf("got %q, %v; want %q", got, err, one.Path)
	}
	two := listen(t, filepath.Join(dir, "2.sock"))
	if _, err := ctlclient.FindSocket(only); err == nil || !strings.Contains(err.Error(), "2 ") {
		t.Fatalf("two running: got %v", err)
	}
	two.Close()
	if got, err := ctlclient.FindSocket(only); err != nil || got != one.Path {
		t.Fatalf("after close: got %q, %v", got, err)
	}
}

func TestHerdrLink(t *testing.T) {
	dir := isolate(t)
	t.Setenv(core.EnvHerdr, "1")
	t.Setenv(core.EnvHerdrWorkspace, "w1")
	t.Setenv(core.EnvHerdrPane, "w1:p2")
	srv := listen(t, filepath.Join(dir, "1.sock"))
	find := func(ws, pane string) (string, error) {
		return ctlclient.FindSocket(ctlclient.Target{Workspace: "", Otherwise: ctlclient.Herdr{Workspace: ws, Pane: pane}})
	}
	link := filepath.Join(dir, "herdr-w1", "w1_p2.sock")
	if target, err := os.Readlink(link); err != nil || target != srv.Path {
		t.Fatalf("link = %q, %v; want %q", target, err, srv.Path)
	}
	// shj in the same pane, without SHIJIMI_SOCKET, reaches the editor.
	if got, err := find("w1", "w1:p2"); err != nil || got != link {
		t.Fatalf("same pane: got %q, %v", got, err)
	}
	// Another pane of the workspace without an editor still reaches the only one.
	if got, err := find("w1", "w1:p9"); err != nil || got != link {
		t.Fatalf("other pane: got %q, %v", got, err)
	}
	if got, err := find("w1", ""); err != nil || got != link {
		t.Fatalf("no pane: got %q, %v", got, err)
	}
	// Another workspace does not see it, even though it is the only editor.
	if _, err := find("w2", ""); err == nil {
		t.Fatal("other workspace: expected error")
	}
	// A second editor in the workspace makes the choice ambiguous.
	t.Setenv(core.EnvHerdrPane, "w1:p3")
	second := listen(t, filepath.Join(dir, "2.sock"))
	if got, err := find("w1", "w1:p3"); err != nil || got != filepath.Join(dir, "herdr-w1", "w1_p3.sock") {
		t.Fatalf("own pane with two editors: got %q, %v", got, err)
	}
	if _, err := find("w1", ""); err == nil {
		t.Fatal("two editors in the workspace: expected error")
	}
	// Quitting removes the link; a dead link left by a kill is skipped.
	second.Close()
	if _, err := os.Lstat(filepath.Join(dir, "herdr-w1", "w1_p3.sock")); !os.IsNotExist(err) {
		t.Fatalf("link not removed: %v", err)
	}
	if err := os.Symlink(filepath.Join(dir, "gone.sock"), filepath.Join(dir, "herdr-w1", "dead.sock")); err != nil {
		t.Fatal(err)
	}
	if got, err := find("w1", ""); err != nil || got != link {
		t.Fatalf("with a dead link: got %q, %v", got, err)
	}
	srv.Close()
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("link not removed: %v", err)
	}
}

func TestHerdrLinkWithoutPane(t *testing.T) {
	dir := isolate(t)
	t.Setenv(core.EnvHerdr, "1")
	t.Setenv(core.EnvHerdrWorkspace, "w1")
	listen(t, filepath.Join(dir, "1.sock"))
	entries, err := os.ReadDir(filepath.Join(dir, "herdr-w1"))
	if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "pid-") {
		t.Fatalf("entries = %v, %v", entries, err)
	}
}

func TestNoHerdrLinkOutsideHerdr(t *testing.T) {
	dir := isolate(t)
	t.Setenv(core.EnvHerdrWorkspace, "w1")
	listen(t, filepath.Join(dir, "1.sock"))
	if _, err := os.Stat(filepath.Join(dir, "herdr-w1")); !os.IsNotExist(err) {
		t.Fatalf("link made outside herdr: %v", err)
	}
}

// GUI のワークスペースのターミナルは、プライマリの shj のリンクがあればそこへ届く。
// 無ければ（shj が動いていない）SHIJIMI_SOCKET の serve へ、今まで通り。
func TestFindSocketGUIWorkspaceLink(t *testing.T) {
	dir := isolate(t)
	serve := filepath.Join(dir, "serve.sock") // 環境変数が指す serve の代わり
	shj := filepath.Join(dir, "1.sock")
	listen(t, serve)
	listen(t, shj)
	in := func(ws string) ctlclient.Target {
		return ctlclient.Target{Workspace: ws, Otherwise: ctlclient.Socket{Path: serve}}
	}

	// まだ shj がいない。ターミナルは先に開いている。
	if got, err := ctlclient.FindSocket(in("w1")); err != nil || got != serve {
		t.Fatalf("no link: %q %v", got, err)
	}

	// あとから shj が起動してリンクが置かれる。
	link := core.GUILinkPath(dir, "w1")
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(shj, link); err != nil {
		t.Fatal(err)
	}
	if got, err := ctlclient.FindSocket(in("w1")); err != nil || got != link {
		t.Fatalf("link: %q %v", got, err)
	}
	if said, err := ctlclient.Diff(in("w1"), ""); err != nil || said != "" {
		t.Fatalf("a request through the link: %q %v", said, err)
	}

	// 別のワークスペースのリンクは使わない。
	if got, _ := ctlclient.FindSocket(in("w2")); got != serve {
		t.Fatalf("other workspace: %q", got)
	}

	// shj が落ちてリンクだけ残っても、serve へ戻る。
	dead := core.GUILinkPath(dir, "w3")
	os.MkdirAll(filepath.Dir(dead), 0o700)
	os.Symlink(filepath.Join(dir, "gone.sock"), dead)
	if got, _ := ctlclient.FindSocket(in("w3")); got != serve {
		t.Fatalf("dangling: %q", got)
	}
}
