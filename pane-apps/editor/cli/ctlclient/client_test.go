package ctlclient_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli/ctlclient"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

func TestIsSubcommand(t *testing.T) {
	for _, s := range []string{"diff", "exec", "point", "tour", "skill"} {
		if !ctlclient.IsSubcommand(s) {
			t.Errorf("%s should be a subcommand", s)
		}
	}
	for _, s := range []string{"./diff", "main.go", "open", "status", ""} {
		if ctlclient.IsSubcommand(s) {
			t.Errorf("%q should not be a subcommand", s)
		}
	}
}

func TestCallWithoutSocket(t *testing.T) {
	isolate(t)
	if _, err := ctlclient.Call(core.CtlRequest{
		Cmd:   "diff",
		Op:    "",
		Path:  "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); err == nil {
		t.Fatal("expected error")
	}
}

func TestSkillInstall(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "x", "shijimi")
	var out, errOut []string
	code := ctlclient.Run([]string{"skill", "install", dir},
		nil, func(s string) { out = append(out, s) }, func(s string) { errOut = append(errOut, s) })
	if code != 0 {
		t.Fatalf("code=%d err=%v", code, errOut)
	}
	b, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil || !strings.HasPrefix(string(b), "---\nname: shijimi\n") {
		t.Fatalf("bad SKILL.md: %v %q", err, b)
	}
	if ctlclient.Run([]string{"skill"}, nil, func(string) {}, func(string) {}) != 2 {
		t.Fatal("skill without install should be a usage error")
	}
}

func TestRunExec(t *testing.T) {
	dir, err := os.MkdirTemp("", "ghe")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	sock := filepath.Join(dir, "s.sock")
	var got string
	srv, err := core.ListenCtl(sock, func(r core.CtlRequest) core.CtlResponse {
		got = r.Cmd + "|" + r.Line
		if r.Line == ":bad" {
			return core.CtlResponse{Error: "no", OK: false, Message: ""}
		}
		return core.CtlResponse{OK: true, Message: "done", Error: ""}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	t.Setenv(core.EnvSocket, sock)
	var out, errOut []string
	o := func(s string) { out = append(out, s) }
	e := func(s string) { errOut = append(errOut, s) }
	if ctlclient.Run([]string{"exec", ":grep", "foo"}, nil, o, e) != 0 || got != "exec|:grep foo" || len(out) != 1 || out[0] != "done" {
		t.Fatalf("got=%q out=%v err=%v", got, out, errOut)
	}
	if ctlclient.Run([]string{"exec", ":bad"}, nil, o, e) != 1 {
		t.Fatal("error reply should exit 1")
	}
	if ctlclient.Run([]string{"exec"}, nil, o, e) != 2 {
		t.Fatal("exec without a command is a usage error")
	}
}

// isolate points the socket directory at a fresh place and clears the
// variables that FindSocket reads, so that an editor running around the tests
// is not found.
func isolate(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	for _, k := range []string{core.EnvSocket, core.EnvHerdr, core.EnvHerdrWorkspace, core.EnvHerdrPane, core.EnvGUIWorkspace} {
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

func TestFindSocketPrefersEnv(t *testing.T) {
	dir := isolate(t)
	listen(t, filepath.Join(dir, "1.sock"))
	t.Setenv(core.EnvSocket, "/nowhere/x.sock")
	if got, err := ctlclient.FindSocket(); err != nil || got != "/nowhere/x.sock" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestFindSocketUsesTheOnlyEditor(t *testing.T) {
	dir := isolate(t)
	if _, err := ctlclient.FindSocket(); err == nil {
		t.Fatal("nothing running: expected error")
	}
	// A socket left behind by a killed editor, and a stray file, are skipped.
	if err := os.WriteFile(filepath.Join(dir, "7.sock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ctlclient.FindSocket(); err == nil {
		t.Fatal("only a dead socket: expected error")
	}
	one := listen(t, filepath.Join(dir, "1.sock"))
	if got, err := ctlclient.FindSocket(); err != nil || got != one.Path {
		t.Fatalf("got %q, %v; want %q", got, err, one.Path)
	}
	two := listen(t, filepath.Join(dir, "2.sock"))
	if _, err := ctlclient.FindSocket(); err == nil || !strings.Contains(err.Error(), "2 ") {
		t.Fatalf("two running: got %v", err)
	}
	two.Close()
	if got, err := ctlclient.FindSocket(); err != nil || got != one.Path {
		t.Fatalf("after close: got %q, %v", got, err)
	}
}

func TestHerdrLink(t *testing.T) {
	dir := isolate(t)
	t.Setenv(core.EnvHerdr, "1")
	t.Setenv(core.EnvHerdrWorkspace, "w1")
	t.Setenv(core.EnvHerdrPane, "w1:p2")
	srv := listen(t, filepath.Join(dir, "1.sock"))
	link := filepath.Join(dir, "herdr-w1", "w1_p2.sock")
	if target, err := os.Readlink(link); err != nil || target != srv.Path {
		t.Fatalf("link = %q, %v; want %q", target, err, srv.Path)
	}
	// shj in the same pane, without SHIJIMI_SOCKET, reaches the editor.
	if got, err := ctlclient.FindSocket(); err != nil || got != link {
		t.Fatalf("same pane: got %q, %v", got, err)
	}
	// Another pane of the workspace without an editor still reaches the only one.
	t.Setenv(core.EnvHerdrPane, "w1:p9")
	if got, err := ctlclient.FindSocket(); err != nil || got != link {
		t.Fatalf("other pane: got %q, %v", got, err)
	}
	t.Setenv(core.EnvHerdrPane, "")
	if got, err := ctlclient.FindSocket(); err != nil || got != link {
		t.Fatalf("no pane: got %q, %v", got, err)
	}
	// Another workspace does not see it, even though it is the only editor.
	t.Setenv(core.EnvHerdrWorkspace, "w2")
	if _, err := ctlclient.FindSocket(); err == nil {
		t.Fatal("other workspace: expected error")
	}
	// A second editor in the workspace makes the choice ambiguous.
	t.Setenv(core.EnvHerdrWorkspace, "w1")
	t.Setenv(core.EnvHerdrPane, "w1:p3")
	second := listen(t, filepath.Join(dir, "2.sock"))
	if got, err := ctlclient.FindSocket(); err != nil || got != filepath.Join(dir, "herdr-w1", "w1_p3.sock") {
		t.Fatalf("own pane with two editors: got %q, %v", got, err)
	}
	t.Setenv(core.EnvHerdrPane, "")
	if _, err := ctlclient.FindSocket(); err == nil {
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
	if got, err := ctlclient.FindSocket(); err != nil || got != link {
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
	t.Setenv(core.EnvSocket, serve)
	t.Setenv(core.EnvGUIWorkspace, "w1")

	// まだ shj がいない。ターミナルは先に開いている。
	if got, err := ctlclient.FindSocket(); err != nil || got != serve {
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
	if got, err := ctlclient.FindSocket(); err != nil || got != link {
		t.Fatalf("link: %q %v", got, err)
	}
	if resp, err := ctlclient.Call(core.CtlRequest{
		Cmd:   "diff",
		Op:    "",
		Path:  "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); err != nil || !resp.OK {
		t.Fatalf("call through the link: %+v %v", resp, err)
	}

	// 別のワークスペースのリンクは使わない。
	t.Setenv(core.EnvGUIWorkspace, "w2")
	if got, _ := ctlclient.FindSocket(); got != serve {
		t.Fatalf("other workspace: %q", got)
	}

	// shj が落ちてリンクだけ残っても、serve へ戻る。
	t.Setenv(core.EnvGUIWorkspace, "w3")
	dead := core.GUILinkPath(dir, "w3")
	os.MkdirAll(filepath.Dir(dead), 0o700)
	os.Symlink(filepath.Join(dir, "gone.sock"), dead)
	if got, _ := ctlclient.FindSocket(); got != serve {
		t.Fatalf("dangling: %q", got)
	}
}

func TestRunPoint(t *testing.T) {
	dir, err := os.MkdirTemp("", "ghp")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	sock := filepath.Join(dir, "s.sock")
	var got core.CtlRequest
	srv, err := core.ListenCtl(sock, func(r core.CtlRequest) core.CtlResponse {
		got = r
		if r.Line == "99" {
			return core.CtlResponse{Error: "outside", OK: false, Message: ""}
		}
		return core.CtlResponse{OK: true, Error: "", Message: ""}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	t.Setenv(core.EnvSocket, sock)
	var out, errOut []string
	o := func(s string) { out = append(out, s) }
	e := func(s string) { errOut = append(errOut, s) }
	if ctlclient.Run([]string{"point", "a.go", "3-5", "the", "words"}, nil, o, e) != 0 || len(out) != 0 {
		t.Fatalf("out=%v err=%v", out, errOut)
	}
	abs, _ := filepath.Abs("a.go")
	if !reflect.DeepEqual(got, core.CtlRequest{
		Cmd:   "point",
		Path:  abs,
		Line:  "3-5",
		Text:  "the words",
		Op:    "",
		Stops: nil,
	}) {
		t.Errorf("request = %+v", got)
	}
	if ctlclient.Run([]string{"point", "a.go", "4"}, nil, o, e) != 0 || got.Text != "" {
		t.Errorf("without text: %+v", got)
	}
	if ctlclient.Run([]string{"point", "a.go", "99", "x"}, nil, o, e) != 1 || errOut[len(errOut)-1] != "outside" {
		t.Errorf("error reply: %v", errOut)
	}
	if ctlclient.Run([]string{"point", "a.go"}, nil, o, e) != 2 {
		t.Error("a missing line should be a usage error")
	}
}

func TestRunTour(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "s.sock")
	var got core.CtlRequest
	srv, err := core.ListenCtl(sock, func(r core.CtlRequest) core.CtlResponse {
		got = r
		return core.CtlResponse{OK: true, Error: "", Message: ""}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	t.Setenv(core.EnvSocket, sock)
	var out, errOut []string
	o := func(s string) { out = append(out, s) }
	e := func(s string) { errOut = append(errOut, s) }

	f := filepath.Join(dir, "tour.json")
	os.WriteFile(f, []byte(`[{"path": "a.go", "line": "35-37", "text": "the words"}, {"path": "/abs/b.go", "line": 12}]`), 0o644)
	if ctlclient.Run([]string{"tour", f}, nil, o, e) != 0 || len(out) != 0 {
		t.Fatalf("out=%v err=%v", out, errOut)
	}
	abs, _ := filepath.Abs("a.go")
	want := core.CtlRequest{Cmd: "tour", Stops: []core.TourStop{
		{Path: abs, Line: "35-37", Text: "the words"},
		{Path: "/abs/b.go", Line: "12", Text: ""},
	},
		Op:   "",
		Path: "",
		Line: "",
		Text: "",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("request = %+v", got)
	}

	// - reads standard input
	if ctlclient.Run([]string{"tour", "-"}, strings.NewReader(`[{"path": "c.go", "line": "1"}]`), o, e) != 0 || len(got.Stops) != 1 || got.Stops[0].Path != filepath.Join(filepath.Dir(abs), "c.go") {
		t.Errorf("stdin: %+v, err=%v", got, errOut)
	}

	for _, bad := range []string{`{"path": "a.go"}`, `not json`, `[{"line": "3"}]`} {
		os.WriteFile(f, []byte(bad), 0o644)
		got = core.CtlRequest{
			Cmd:   "",
			Op:    "",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}
		if ctlclient.Run([]string{"tour", f}, nil, o, e) != 1 || got.Cmd != "" {
			t.Errorf("%s: should fail before sending", bad)
		}
	}
	if ctlclient.Run([]string{"tour"}, nil, o, e) != 2 || ctlclient.Run([]string{"tour", "a", "b"}, nil, o, e) != 2 {
		t.Error("a missing or extra argument should be a usage error")
	}
}
