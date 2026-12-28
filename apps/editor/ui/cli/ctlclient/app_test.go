package ctlclient

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

// serveApps answers one AppRequest on a socket of its own: it sends lines, and
// closes. got is what was asked.
func serveApps(t *testing.T, lines ...string) (path string, got <-chan core.AppRequest) {
	t.Helper()
	path = filepath.Join(t.TempDir(), core.ServePrimaryName)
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
	return path, asked
}

func request(args ...string) core.AppRequest {
	return core.AppRequest{Op: core.OpApp, TermID: "t1", App: "editor", Args: args, Cwd: "/x", Env: []string{"A=b"}}
}

func TestOpenApp(t *testing.T) {
	path, got := serveApps(t, `{"ok":true}`, `{"exit":3,"error":"why"}`)
	p, ok := openApp(path, request("--preview", "a.md"))
	if !ok {
		t.Fatal("refused")
	}
	if rq := <-got; rq.Op != "app" || rq.TermID != "t1" || rq.App != "editor" || !slices.Equal(rq.Args, []string{"--preview", "a.md"}) || rq.Cwd != "/x" {
		t.Errorf("the request: %+v", rq)
	}
	if end, ok := p.Wait(); !ok || end.Exit != 3 || end.Error != "why" {
		t.Errorf("the end: %+v, %v", end, ok)
	}

	path, _ = serveApps(t, `{"ok":true}`)
	if p, ok = openApp(path, request()); !ok {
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
		path, _ := serveApps(t, line)
		if _, ok := openApp(path, request()); ok {
			t.Errorf("%q was taken for a yes", line)
		}
	}
	if _, ok := openApp(filepath.Join(t.TempDir(), "none"), request()); ok {
		t.Error("no socket was taken for a yes")
	}
	os.Unsetenv(core.EnvGUIPrimary)
	if _, ok := OpenApp("", "editor", nil); ok {
		t.Error("outside of kisui-terminal")
	}
}

// An argument, a folder or a variable that is not UTF-8 would arrive as another
// text, so the editor stays in the terminal, which takes the bytes as they are.
func TestOpenAppNotUTF8(t *testing.T) {
	const eucJP = "\xa4\xa2"
	for what, change := range map[string]func(*core.AppRequest){
		"an argument": func(rq *core.AppRequest) { rq.Args = []string{"--preview", eucJP + ".md"} },
		"the folder":  func(rq *core.AppRequest) { rq.Cwd = "/" + eucJP },
		"a variable":  func(rq *core.AppRequest) { rq.Env = append(rq.Env, "NAME="+eucJP) },
	} {
		path, got := serveApps(t, `{"ok":true}`)
		rq := request("あ.txt")
		change(&rq)
		if _, ok := openApp(path, rq); ok {
			t.Errorf("%s: asked for %+v", what, <-got)
		}
	}
}
