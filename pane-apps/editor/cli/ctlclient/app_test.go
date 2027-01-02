package ctlclient_test

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli/ctlclient"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// serveApps makes this process run in the terminal t1 of a "kisui serve" that
// answers one AppRequest: it sends lines, and closes. got is what was asked.
func serveApps(t *testing.T, lines ...string) (got <-chan core.AppRequest) {
	t.Helper()
	isolate(t)
	t.Setenv(core.EnvGUIPrimary, "t1")
	path, err := core.ServePrimarySocketPath(buildinfo.Suffix())
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	asked := make(chan core.AppRequest, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		b, _ := bufio.NewReader(c).ReadBytes('\n')
		var rq core.AppRequest
		_ = json.Unmarshal(b, &rq)
		asked <- rq
		for _, l := range lines {
			_, _ = c.Write([]byte(l + "\n"))
		}
	}()
	return asked
}

func openEditor(args ...string) (*ctlclient.AppPane, bool) {
	return ctlclient.OpenApp(buildinfo.Suffix(), "editor", args)
}

func TestOpenApp(t *testing.T) {
	got := serveApps(t, `{"ok":true}`, `{"exit":3,"error":"why"}`)
	t.Setenv("A", "b")
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	p, ok := openEditor("--preview", "a.md")
	if !ok {
		t.Fatal("refused")
	}
	rq := <-got
	if rq.Op != "app" || rq.TermID != "t1" || rq.App != "editor" || !slices.Equal(rq.Args, []string{"--preview", "a.md"}) || rq.Cwd != cwd {
		t.Errorf("the request: %+v", rq)
	}
	// the App is not a program of this terminal
	if !slices.Contains(rq.Env, "A=b") || slices.ContainsFunc(rq.Env, func(kv string) bool { return strings.HasPrefix(kv, core.EnvGUIPrimary+"=") }) {
		t.Errorf("the environment: %q", rq.Env)
	}
	if end, ok := p.Wait(); !ok || end.Exit != 3 || end.Error != "why" {
		t.Errorf("the end: %+v, %v", end, ok)
	}

	serveApps(t, `{"ok":true}`)
	if p, ok = openEditor(); !ok {
		t.Fatal("refused")
	}
	if _, ok := p.Wait(); ok {
		t.Error("a connection that is cut is taken for the end of the editor")
	}
}

// The editor stays in the terminal when kisui refuses, does not know the request
// (it answers with the reply of a pane request), or is not there.
func TestOpenAppRefused(t *testing.T) {
	for _, line := range []string{`{"ok":false,"error":"no window"}`, `{"ok":false,"error":"unknown op: \"app\""}`, `not json`, ``} {
		serveApps(t, line)
		if _, ok := openEditor(); ok {
			t.Errorf("%q was taken for a yes", line)
		}
	}
	isolate(t)
	if _, ok := openEditor(); ok {
		t.Error("no socket was taken for a yes")
	}
	serveApps(t, `{"ok":true}`)
	t.Setenv(core.EnvGUIPrimary, "")
	if _, ok := openEditor(); ok {
		t.Error("outside of kisui-terminal")
	}
}

// An argument, a folder or a variable that is not UTF-8 would arrive as another
// text, so the editor stays in the terminal, which takes the bytes as they are.
func TestOpenAppNotUTF8(t *testing.T) {
	const eucJP = "\xa4\xa2"
	refused := func(t *testing.T, args ...string) {
		t.Helper()
		got := serveApps(t, `{"ok":true}`)
		if _, ok := openEditor(args...); ok {
			t.Errorf("asked for %+v", <-got)
		}
	}
	t.Run("an argument", func(t *testing.T) { refused(t, "--preview", eucJP+".md") })
	t.Run("the folder", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), eucJP)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Skip("this file system has no such name:", err)
		}
		t.Chdir(dir)
		refused(t, "あ.txt")
	})
	t.Run("a variable", func(t *testing.T) {
		t.Setenv("NAME", eucJP)
		refused(t, "あ.txt")
	})
}
