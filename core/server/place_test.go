package server

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

func beside(target, dir string) panePlace {
	return panePlace{Target: target, Dir: dir, Replaces: ""}
}

// ペインの数に上限は無い。頼まれた場所は Workspace.places で Window に伝え、並びは持たない。小さすぎるペインは分けられない。
func TestTermSplitPlaces(t *testing.T) {
	_, sock := start(t)
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	places := func() map[string]panePlace { return listWS(t, c).Workspaces[0].Places }
	if x := listWS(t, c).Workspaces[0]; len(x.Places) != 0 || x.Layout != nil {
		t.Fatalf("a new workspace: %+v", x)
	}
	split := func(target, dir string) string {
		return createTerm(t, c, map[string]any{"workspaceId": id, "split": map[string]any{"target": target, "dir": dir}})
	}
	made := map[string]panePlace{}
	for _, dir := range []string{"right", "down", "left", "up"} {
		made[split(first, dir)] = beside(first, dir)
	}
	// split 無しは、場所を Window が決める
	free := createTerm(t, c, map[string]any{"workspaceId": id})
	got := places()
	for p, want := range made {
		if got[p] != want {
			t.Errorf("place of %s: %+v, want %+v", p, got[p], want)
		}
	}
	if p, ok := got[free]; ok {
		t.Errorf("place of a pane without split: %+v", p)
	}
	for range 5 {
		createTerm(t, c, map[string]any{"workspaceId": id})
	}
	if n := len(listWS(t, c).Workspaces[0].Terms); n != 11 {
		t.Errorf("%d panes", n)
	}

	small := createTerm(t, c, map[string]any{"workspaceId": id, "cols": 30, "rows": 8})
	for _, tc := range []struct {
		target, dir string
		code        int
	}{
		{small, "right", rpc.CodeBusy},
		{small, "left", rpc.CodeBusy},
		{small, "down", rpc.CodeBusy},
		{small, "up", rpc.CodeBusy},
		{"t99", "right", rpc.CodeNotFound},
		{first, "sideways", rpc.CodeInvalidParams},
	} {
		err := c.Call(context.Background(), "term.create", map[string]any{"workspaceId": id, "cols": 80, "rows": 24, "shell": "/bin/sh", "split": map[string]any{"target": tc.target, "dir": tc.dir}}, nil)
		if !isCode(err, tc.code) {
			t.Errorf("split %s of %s: %v, want code %d", tc.dir, tc.target, err, tc.code)
		}
	}

	// 閉じたペインの場所は忘れる
	for p := range made {
		if err := c.Call(context.Background(), "term.close", map[string]any{"termId": p}, nil); err != nil {
			t.Fatal(err)
		}
	}
	waitFor(t, "the places of closed panes are forgotten", func() bool { return len(places()) == 0 })
}

// 場所を Window が決めるペイン（kisui open・shj のペイン）は、どのペインも右にも下にも分けられないときだけ断る。
func TestPaneWithoutPlaceNeedsRoom(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	if r, _ := announceShj(t, sock, ctl.PrimaryHello{TermID: first, Socket: "/run/a.sock", PID: 11, Protocol: 0, Root: ""}); !r.OK {
		t.Fatalf("hello: %+v", r)
	}
	png := filepath.Join(t.TempDir(), "a.png")
	if err := os.WriteFile(png, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	resize := func(cols, rows int) {
		if err := c.Call(context.Background(), "term.resize", map[string]any{"termId": first, "cols": cols, "rows": rows}, nil); err != nil {
			t.Fatal(err)
		}
	}
	split := func() ctl.PaneReply { return paneDo(t, sock, shjPane("split", first, 11, "")) }
	resize(39, 9)
	for name, r := range map[string]ctl.PaneReply{"split": split(), "open": paneDo(t, sock, shjPane("open", first, 11, png))} {
		if r.OK || !strings.Contains(r.Error, "too small") {
			t.Errorf("%s in a small tab: %+v", name, r)
		}
	}
	if err := c.Call(context.Background(), "term.create", map[string]any{"workspaceId": id, "cols": 80, "rows": 24, "shell": "/bin/sh"}, nil); !isCode(err, rpc.CodeBusy) {
		t.Errorf("term.create without split in a small tab: %v", err)
	}
	if n := srv.terms.count(); n != 1 {
		t.Errorf("%d terminals", n)
	}
	resize(39, 10) // 下には分けられる
	if r := split(); !r.OK {
		t.Errorf("split when there is room below: %+v", r)
	}
}

// shjPane は、ペイン term で動く shj（pid）の頼み。path は "open" で開くファイル。
func shjPane(op, term string, pid int, path string) ctl.PaneRequest {
	kind := ""
	if op == "open" {
		kind = "image"
	}
	return ctl.PaneRequest{Op: op, TermID: term, PID: pid, ID: "", Cwd: "", Kind: kind, Path: path, URL: "", Env: nil, Text: "", Enter: false, N: 0}
}

// ペインを足す頼みは、並びを持つ Window への頼みなので、Window がつながっていなければ、ペインを作らずに断る。
func TestSplitNeedsWindow(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	if r, _ := announceShj(t, sock, ctl.PrimaryHello{TermID: first, Socket: "/run/a.sock", PID: 11, Protocol: 0, Root: ""}); !r.OK {
		t.Fatalf("hello: %+v", r)
	}
	png := filepath.Join(t.TempDir(), "a.png")
	if err := os.WriteFile(png, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	token := termToken(t, srv, first)
	c.Close()
	waitFor(t, "the window is gone", func() bool { return srv.needWindow() != nil })
	for _, cmd := range []string{"split", "open"} {
		var rq panecmd.Request
		rq.Cmd, rq.Dir, rq.Pane, rq.Token = cmd, "right", first, token
		if cmd == "open" {
			rq.Dir, rq.Target = "", png
		}
		if r := paneCmdDo(t, sock, rq); r.OK || r.Code != panecmd.CodeNoWindow {
			t.Errorf("%s without a window: %+v", cmd, r)
		}
		if r := paneDo(t, sock, shjPane(cmd, first, 11, png)); r.OK || !strings.Contains(r.Error, errNoWindow.Error()) {
			t.Errorf("%s of shj without a window: %+v", cmd, r)
		}
	}
	srv.ws.mu.Lock()
	defer srv.ws.mu.Unlock()
	if x := srv.ws.list[id]; len(x.Terms) != 1 || len(x.Extras) != 0 {
		t.Errorf("panes: %v %v", x.Terms, x.Extras)
	}
}
