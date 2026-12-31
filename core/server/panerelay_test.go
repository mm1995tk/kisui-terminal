package server

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// --machine の付いた頼みは、確かめてから GUI に pane.relay を通知し、GUI の pane.relayed を待って返す。
func TestPaneCmdRelay(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	_, first := createWS(t, c)
	token := termToken(t, srv, first)
	do := func(rq panecmd.Request) panecmd.Reply {
		rq.Pane, rq.Token = first, token
		return paneCmdDo(t, sock, rq)
	}

	// GUI の役：届いた pane.relay の n 番目（1 から）の中身
	type relayParams struct {
		ID      string         `json:"id"`
		Machine string         `json:"machine"`
		Request map[string]any `json:"request"`
	}
	nth := func(n int) relayParams {
		var p relayParams
		waitFor(t, "pane.relay", func() bool {
			all := nt.all("pane.relay")
			if len(all) < n {
				return false
			}
			_ = json.Unmarshal(*all[n-1], &p)
			return true
		})
		return p
	}

	done := make(chan panecmd.Reply, 1)
	go func() {
		done <- do(panecmd.Request{
			Cmd:        "send",
			Machine:    " local ",
			To:         "foo",
			Text:       "echo hi",
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Argv:       nil,
			Cwd:        "",
			Env:        nil,
			Title:      "",
			Name:       "",
			Keys:       nil,
			Lines:      0,
			Workspace:  "",
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		})
	}()
	p := nth(1)
	if p.ID == "" || p.Machine != "local" || p.Request["cmd"] != "send" || p.Request["to"] != "foo" || p.Request["text"] != "echo hi" {
		t.Fatalf("pane.relay: %+v", p)
	}
	for _, k := range []string{"pane", "token", "machine"} {
		if _, ok := p.Request[k]; ok {
			t.Fatalf("pane.relay passes %q: %+v", k, p.Request)
		}
	}
	if err := c.Notify("pane.relayed", map[string]any{"id": p.ID, "reply": map[string]any{"ok": true, "id": "t7"}}); err != nil {
		t.Fatal(err)
	}
	if r := <-done; !r.OK || r.ID != "t7" {
		t.Fatalf("relayed send: %+v", r)
	}

	// 相手が断れば（マシンが無いなど）、その理由で断る
	go func() {
		done <- do(panecmd.Request{
			Cmd:        "read",
			Machine:    "dev",
			To:         "bar",
			Lines:      3,
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Argv:       nil,
			Cwd:        "",
			Env:        nil,
			Title:      "",
			Name:       "",
			Text:       "",
			Keys:       nil,
			Workspace:  "",
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		})
	}()
	p = nth(2)
	if p.Machine != "dev" || p.Request["cmd"] != "read" || p.Request["lines"] != float64(3) {
		t.Fatalf("pane.relay of read: %+v", p)
	}
	if err := c.Notify("pane.relayed", map[string]any{"id": p.ID, "reply": map[string]any{"error": "no machine is named dev"}}); err != nil {
		t.Fatal(err)
	}
	if r := <-done; r.OK || r.Error != "no machine is named dev" {
		t.Fatalf("refused by the window: %+v", r)
	}

	// kisui pane open は、フォルダとコマンドを相手のマシンのものとして（絶対パスのまま）渡す
	go func() {
		done <- do(panecmd.Request{
			Cmd:        "open-tab",
			Machine:    "dev",
			Workspace:  " review ",
			Name:       "reviewer",
			Cwd:        "/srv/repo",
			Argv:       []string{"/usr/bin/claude", "-c"},
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Env:        nil,
			Title:      "",
			To:         "",
			Text:       "",
			Keys:       nil,
			Lines:      0,
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		})
	}()
	p = nth(3)
	if p.Request["cmd"] != "open-tab" || p.Request["workspace"] != "review" || p.Request["name"] != "reviewer" || p.Request["cwd"] != "/srv/repo" {
		t.Fatalf("pane.relay of open-tab: %+v", p)
	}
	if argv, _ := p.Request["argv"].([]any); len(argv) != 2 || argv[0] != "/usr/bin/claude" {
		t.Fatalf("pane.relay of open-tab: %+v", p)
	}
	if err := c.Notify("pane.relayed", map[string]any{"id": p.ID, "reply": map[string]any{"ok": true, "id": "t1"}}); err != nil {
		t.Fatal(err)
	}
	if r := <-done; !r.OK || r.ID != "t1" {
		t.Fatalf("relayed open-tab: %+v", r)
	}

	// 頼む前に確かめること
	for _, rq := range []panecmd.Request{
		{
			Cmd:        "send",
			Machine:    "  ",
			To:         "foo",
			Text:       "x",
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Argv:       nil,
			Cwd:        "",
			Env:        nil,
			Title:      "",
			Name:       "",
			Keys:       nil,
			Lines:      0,
			Workspace:  "",
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "title",
			Machine:    "dev",
			Title:      "x",
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Argv:       nil,
			Cwd:        "",
			Env:        nil,
			Name:       "",
			To:         "",
			Text:       "",
			Keys:       nil,
			Lines:      0,
			Workspace:  "",
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "split",
			Machine:    "dev",
			Dir:        "right",
			Pane:       "",
			Token:      "",
			Target:     "",
			Argv:       nil,
			Cwd:        "",
			Env:        nil,
			Title:      "",
			Name:       "",
			To:         "",
			Text:       "",
			Keys:       nil,
			Lines:      0,
			Workspace:  "",
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "update",
			Machine:    "dev",
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Argv:       nil,
			Cwd:        "",
			Env:        nil,
			Title:      "",
			Name:       "",
			To:         "",
			Text:       "",
			Keys:       nil,
			Lines:      0,
			Workspace:  "",
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "open-tab",
			Machine:    "dev",
			Workspace:  "",
			Name:       "x",
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Argv:       nil,
			Cwd:        "",
			Env:        nil,
			Title:      "",
			To:         "",
			Text:       "",
			Keys:       nil,
			Lines:      0,
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "open-tab",
			Machine:    "dev",
			Workspace:  "w",
			Name:       "",
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Argv:       nil,
			Cwd:        "",
			Env:        nil,
			Title:      "",
			To:         "",
			Text:       "",
			Keys:       nil,
			Lines:      0,
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "open-tab",
			Machine:    "dev",
			Workspace:  "w",
			Name:       "x",
			Cwd:        "repo",
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Argv:       nil,
			Env:        nil,
			Title:      "",
			To:         "",
			Text:       "",
			Keys:       nil,
			Lines:      0,
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "open-tab",
			Machine:    "dev",
			Workspace:  "w",
			Name:       "x",
			Argv:       []string{"claude"},
			Pane:       "",
			Token:      "",
			Target:     "",
			Dir:        "",
			Cwd:        "",
			Env:        nil,
			Title:      "",
			To:         "",
			Text:       "",
			Keys:       nil,
			Lines:      0,
			New:        false,
			Connection: "",
			Variant:    "",
			SQL:        "",
			MaxRows:    0,
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
	} {
		if r := do(rq); r.OK {
			t.Errorf("%+v: accepted", rq)
		}
	}
	if len(nt.all("pane.relay")) != 3 {
		t.Fatal("asked the window for a bad request")
	}

	// GUI がつながっていなければ断る
	c.Close()
	waitFor(t, "owner gone", func() bool {
		srv.mu.Lock()
		defer srv.mu.Unlock()
		return srv.owner == nil
	})
	if r := do(panecmd.Request{
		Cmd:        "list",
		Machine:    "dev",
		Pane:       "",
		Token:      "",
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); r.OK || !strings.Contains(r.Error, "not connected") {
		t.Fatalf("no window: %+v", r)
	}
}

// pane.run は、別のマシンから GUI が中継した頼みを、このマシンで行う。断るときも返事の error で答える。
func TestPaneRun(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock := startFastAll(t)
	c, _ := termClient(t, sock)
	_, first := createWS(t, c)
	p, err := srv.panes.Get(first)
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.panes.SetName(p, "foo"); err != nil {
		t.Fatal(err)
	}
	run := func(rq map[string]any) panecmd.Reply {
		var r panecmd.Reply
		if err := c.Call(context.Background(), "pane.run", rq, &r); err != nil {
			t.Fatal(err)
		}
		return r
	}

	r := run(map[string]any{"cmd": "list"})
	if !r.OK || len(r.Panes) != 1 || r.Panes[0].ID != first || r.Panes[0].Name != "foo" || r.Panes[0].Self {
		t.Fatalf("list: %+v", r)
	}
	if r := run(map[string]any{"cmd": "send", "to": "foo", "text": "echo hi"}); !r.OK || r.ID != first {
		t.Fatalf("send: %+v", r)
	}
	if r := run(map[string]any{"cmd": "read", "to": "foo"}); !r.OK || r.ID != first {
		t.Fatalf("read: %+v", r)
	}
	for _, rq := range []map[string]any{
		{"cmd": "send", "to": "nope", "text": "x"},
		{"cmd": "split", "dir": "right"},
		{"cmd": "open-tab", "workspace": "w", "name": "x"},
		{"cmd": "title", "title": "x"},
	} {
		if r := run(rq); r.OK || r.Error == "" {
			t.Errorf("%v: %+v", rq, r)
		}
	}
	// 中継の頼みを受けられる印
	var hello HelloResult
	if err := c.Call(context.Background(), "session.hello", map[string]any{"protocol": Protocol, "client": map[string]any{"name": "t"}}, &hello); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(hello.Capabilities, CapPaneRun) {
		t.Fatalf("capabilities: %v", hello.Capabilities)
	}
}

// 別のマシンへの頼みは、Window の前の人が答えるまで待てる。待つのをやめたら（時間切れ・コマンドが切れた）、GUI に取り下げを知らせる。
func TestPaneRelayWaitsAndWithdraws(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	old := paneRelayWait
	paneRelayWait = 300 * time.Millisecond
	t.Cleanup(func() { paneRelayWait = old })
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	_, first := createWS(t, c)
	token := termToken(t, srv, first)
	var hello HelloResult
	if err := c.Call(context.Background(), "session.hello", map[string]any{"protocol": Protocol, "client": map[string]any{"name": "t"}}, &hello); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(hello.Capabilities, CapPaneRelayWait) {
		t.Fatalf("capabilities: %v", hello.Capabilities)
	}
	start := time.Now()
	r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "open-tab",
		Machine:    "local",
		Workspace:  "w",
		Name:       "x",
		Pane:       first,
		Token:      token,
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if r.OK || !strings.Contains(r.Error, "did not answer in time") {
		t.Fatalf("no answer: %+v", r)
	}
	if d := time.Since(start); d < 250*time.Millisecond {
		t.Fatalf("gave up after %v, before the wait", d)
	}
	var relay, cancel struct {
		ID       string             `json:"id"`
		Pane     string             `json:"pane"`
		Ancestry []workspace.Origin `json:"ancestry"`
	}
	waitFor(t, "pane.relayCancel", func() bool {
		rs, cs := nt.all("pane.relay"), nt.all("pane.relayCancel")
		if len(rs) != 1 || len(cs) != 1 {
			return false
		}
		_ = json.Unmarshal(*rs[0], &relay)
		_ = json.Unmarshal(*cs[0], &cancel)
		return true
	})
	if relay.ID == "" || cancel.ID != relay.ID {
		t.Fatalf("withdraws another request: %+v %+v", relay, cancel)
	}
	// 頼んだペインの id と、作るタブに持たせる系譜（自分の serverId 付き）も渡している
	want := []workspace.Origin{{Server: srv.ServerID(), Pane: first}}
	if relay.Pane != first || !slices.Equal(relay.Ancestry, want) {
		t.Fatalf("pane.relay: %+v, want pane %s and ancestry %+v", relay, first, want)
	}
}

// kisui pane list は、このマシンのペインのうち、そのペインを作った側（openedFrom）も返す。
func TestPaneListOpenedFrom(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	_, p1 := createWS(t, c)
	do := func(pane string, rq panecmd.Request) panecmd.Reply {
		rq.Pane, rq.Token = pane, termToken(t, srv, pane)
		return paneCmdDo(t, sock, rq)
	}
	a := do(p1, panecmd.Request{
		Cmd:        "split",
		Dir:        "right",
		Name:       "a",
		Argv:       []string{"/bin/sh"},
		Pane:       "",
		Token:      "",
		Target:     "",
		Cwd:        "",
		Env:        nil,
		Title:      "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if !a.OK {
		t.Fatalf("split a: %+v", a)
	}
	b := do(a.ID, panecmd.Request{
		Cmd:        "split",
		Dir:        "down",
		Name:       "b",
		Argv:       []string{"/bin/sh"},
		Pane:       "",
		Token:      "",
		Target:     "",
		Cwd:        "",
		Env:        nil,
		Title:      "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if !b.OK {
		t.Fatalf("split b: %+v", b)
	}
	got := map[string][]string{}
	for _, p := range do(p1, panecmd.Request{
		Cmd:        "list",
		Pane:       "",
		Token:      "",
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}).Panes {
		got[p.ID] = p.OpenedFrom
	}
	if len(got[p1]) != 0 || !slices.Equal(got[a.ID], []string{p1}) || !slices.Equal(got[b.ID], []string{p1, a.ID}) {
		t.Fatalf("openedFrom: %v", got)
	}
}
