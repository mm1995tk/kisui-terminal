package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// paneCmdDo は欄の中のコマンドが serve に頼むところ（kisui open）。
func paneCmdDo(t *testing.T, sock string, rq panecmd.Request) panecmd.Reply {
	t.Helper()
	c, err := net.Dial("unix", filepath.Join(filepath.Dir(sock), ctl.ServePrimaryName))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	b, _ := json.Marshal(rq)
	c.Write(append(b, '\n'))
	var r panecmd.Reply
	if err := json.NewDecoder(bufio.NewReader(c)).Decode(&r); err != nil {
		t.Fatal(err)
	}
	return r
}

func termToken(t *testing.T, srv *Server, id string) string {
	t.Helper()
	tm, err := srv.terms.get(id)
	if err != nil {
		t.Fatal(err)
	}
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.token
}

// どのターミナルにも、ソケット・id・秘密が渡る。秘密はターミナルごとに違う。
func TestPaneCmdEnv(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	id, first := createWS(t, c)
	var res struct {
		TermID string `json:"termId"`
	}
	if err := c.Call(context.Background(), "term.create", map[string]any{"workspaceId": id, "cols": 80, "rows": 24}, &res); err != nil {
		t.Fatal(err)
	}
	if termToken(t, srv, first) == termToken(t, srv, res.TermID) {
		t.Fatal("each terminal has its own secret")
	}
	socket := filepath.Join(filepath.Dir(sock), ctl.ServePrimaryName)
	for _, term := range []string{first, res.TermID} {
		c.Call(context.Background(), "term.input", map[string]any{"termId": term, "data": b64("echo E=$" + panecmd.EnvSocket + ",$" + panecmd.EnvPane + ",$" + panecmd.EnvToken + ".\n")}, nil)
		want := "E=" + socket + "," + term + "," + termToken(t, srv, term) + "."
		waitFor(t, "env of "+term, func() bool { d, _ := nt.output(t, term); return strings.Contains(string(d), want) })
	}
}

// 欄の中から、shj がいなくても、ファイルの種類と URL に合う欄で開ける。id か秘密が合わなければ断る。
func TestPaneCmdOpen(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	id, first := createWS(t, c)
	token := termToken(t, srv, first)
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	png := write("a.png", "pngdata")
	pdf := write("a.pdf", "%PDF-1.4")
	mp4 := write("a.mp4", "mp4data")
	sniffed := write("noext", "%PDF-1.4\n")
	txt := write("a.txt", "hello")
	open := func(target string) panecmd.Reply {
		return paneCmdDo(t, sock, panecmd.Request{
			Cmd:        "open",
			Pane:       first,
			Token:      token,
			Target:     target,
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
		})
	}

	for _, bad := range []panecmd.Request{
		{
			Cmd:        "open",
			Pane:       first,
			Token:      "wrong",
			Target:     png,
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
		},
		{
			Cmd:        "open",
			Pane:       first,
			Target:     png,
			Token:      "",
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
		},
		{
			Cmd:        "open",
			Pane:       "t99",
			Token:      token,
			Target:     png,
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
		},
	} {
		if r := paneCmdDo(t, sock, bad); r.OK || r.Code != panecmd.CodeNotInPane {
			t.Fatalf("%+v must be refused as not in a pane: %+v", bad, r)
		}
	}
	for _, bad := range []string{txt, dir, "a.png", filepath.Join(dir, "none.png"), "ftp://example.com/", "javascript://x"} {
		if r := open(bad); r.OK || r.Code != "" {
			t.Fatalf("%q must be refused: %+v", bad, r)
		}
	}
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "nope",
		Pane:       first,
		Token:      token,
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
	}); r.OK {
		t.Fatal("an unknown command must be refused")
	}

	want := map[string]string{png: "image", pdf: "pdf", mp4: "video"}
	ids := map[string]string{}
	for target := range want {
		r := open(target)
		if !r.OK || r.ID == "" {
			t.Fatalf("open %q: %+v", target, r)
		}
		ids[target] = r.ID
		waitFor(t, "pane.show of "+target, func() bool {
			for _, m := range nt.all("pane.show") {
				if strings.Contains(string(*m), `"extraId":"`+r.ID+`"`) && strings.Contains(string(*m), `"workspaceId":"`+id+`"`) {
					return true
				}
			}
			return false
		})
	}
	// URL は欄にならず、GUI に browser.open が届く。
	if r := open("https://example.com/a"); !r.OK || r.ID != "" {
		t.Fatalf("open url: %+v", r)
	}
	waitFor(t, "browser.open", func() bool {
		for _, m := range nt.all("browser.open") {
			if strings.Contains(string(*m), `"url":"https://example.com/a"`) && strings.Contains(string(*m), `"workspaceId":"`+id+`"`) {
				return true
			}
		}
		return false
	})
	list := func() []extraPane {
		var l struct {
			Workspaces []wsInfo `json:"workspaces"`
		}
		if err := c.Call(context.Background(), "workspace.list", map[string]any{}, &l); err != nil || len(l.Workspaces) != 1 {
			t.Fatalf("workspace.list: %v %+v", err, l)
		}
		for _, e := range l.Workspaces[0].Extras {
			if !layoutHas(l.Workspaces[0].Layout, e.ID) {
				t.Fatalf("pane %s is not in the layout: %+v", e.ID, l.Workspaces[0].Layout)
			}
		}
		return l.Workspaces[0].Extras
	}
	got := list()
	if len(got) != 3 {
		t.Fatalf("extras: %+v", got)
	}
	for _, e := range got {
		target := e.Path
		if want[target] != e.Kind || ids[target] != e.ID {
			t.Fatalf("extra %+v", e)
		}
	}
	// 拡張子の無いファイルは中身で見分ける。同じ種類の欄は入れ替わる。
	r := open(sniffed)
	if !r.OK {
		t.Fatalf("open sniffed: %+v", r)
	}
	got = list()
	if len(got) != 3 || got[2].ID != r.ID || got[2].Kind != "pdf" || got[2].MIME != "application/pdf" {
		t.Fatalf("extras after the sniffed pdf: %+v", got)
	}

	// shj が開かせた同じ種類の欄とも入れ替わり、shj が終わっても欄の中から開いたものは残る。
	r0, conn := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   first,
		Socket:   "/run/a.sock",
		PID:      11,
		Protocol: 0,
		Root:     "",
	})
	if !r0.OK {
		t.Fatalf("hello: %+v", r0)
	}
	rs := paneDo(t, sock, ctl.PaneRequest{
		Op:     "open",
		Kind:   "image",
		Path:   png,
		TermID: first,
		PID:    11,
		ID:     "",
		Cwd:    "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	if !rs.OK {
		t.Fatalf("shj open: %+v", rs)
	}
	if got = list(); len(got) != 3 || got[2].ID != rs.ID {
		t.Fatalf("extras after the shj's image: %+v", got)
	}
	// shj は、自分が開かせていない欄を閉じられない。
	if r := paneDo(t, sock, ctl.PaneRequest{
		Op:     "close",
		ID:     ids[mp4],
		TermID: first,
		PID:    11,
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	}); r.OK {
		t.Fatal("the shj must not close a pane it did not open")
	}
	conn.Close()
	waitFor(t, "the shj's pane closes with it", func() bool { return len(list()) == 2 })

	// GUI の extra.close で閉じられる。
	if err := c.Call(context.Background(), "extra.close", map[string]any{"workspaceId": id, "id": ids[mp4]}, nil); err != nil {
		t.Fatal(err)
	}
	if got = list(); len(got) != 1 {
		t.Fatalf("extras after extra.close: %+v", got)
	}
}

func TestDetectFileKind(t *testing.T) {
	dir := t.TempDir()
	for name, want := range map[string]string{
		"a.JPG":  "image",
		"a.webm": "video",
		"a.pdf":  "pdf",
		"a.md":   "",
		"png":    "image", // 中身が PNG
	} {
		body := "x"
		if name == "png" {
			body = "\x89PNG\r\n\x1a\n0000"
		}
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, _ := detectFileKind(p); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

// 引き継いだあとも、同じ秘密で頼め、欄の中から開いた欄は残る。
func TestHandoverKeepsPaneCmd(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	wsID, first := createWS(t, c)
	token := termToken(t, srv, first)
	png := filepath.Join(t.TempDir(), "a.png")
	if err := os.WriteFile(png, []byte("pngdata"), 0o644); err != nil {
		t.Fatal(err)
	}
	open := func(target string) panecmd.Reply {
		return paneCmdDo(t, sock, panecmd.Request{
			Cmd:        "open",
			Pane:       first,
			Token:      token,
			Target:     target,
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
		})
	}
	r := open(png)
	if !r.OK {
		t.Fatalf("open: %+v", r)
	}
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "title",
		Pane:       first,
		Token:      token,
		Title:      "build",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK {
		t.Fatalf("title: %+v", r)
	}

	handOver(t, c, sock)
	c2, _ := termClient(t, sock)
	var l struct {
		Workspaces []wsInfo `json:"workspaces"`
	}
	if err := c2.Call(context.Background(), "workspace.list", map[string]any{}, &l); err != nil || len(l.Workspaces) != 1 || l.Workspaces[0].ID != wsID ||
		len(l.Workspaces[0].Extras) != 1 || l.Workspaces[0].Extras[0].ID != r.ID || l.Workspaces[0].Titles[first] != "build" {
		t.Fatalf("workspace.list after handover: %v %+v", err, l)
	}
	if r := open("https://example.com/"); !r.OK {
		t.Fatalf("open after handover: %+v", r)
	}
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "open",
		Pane:       first,
		Token:      "wrong",
		Target:     png,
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
	}); r.OK {
		t.Fatal("a wrong secret must be refused after handover")
	}
}

// kisui pane split は打った欄を分け、コマンドがあれば新しい欄で動かす。小さすぎる欄は断る。
// kisui pane title は欄に名前を付け、GUI（workspace.list）に出る。
func TestPaneCmdSplitAndTitle(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	id, first := createWS(t, c)
	token := termToken(t, srv, first)
	do := func(rq panecmd.Request) panecmd.Reply {
		rq.Pane, rq.Token = first, token
		return paneCmdDo(t, sock, rq)
	}
	ws := func() wsInfo { return listWS(t, c).Workspaces[0] }

	for _, bad := range []panecmd.Request{
		{
			Cmd:        "split",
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
		},
		{
			Cmd:        "split",
			Dir:        "diagonal",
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
			Machine:    "",
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "split",
			Dir:        "right",
			Argv:       []string{"sh"},
			Pane:       "",
			Token:      "",
			Target:     "",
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
		},
		{
			Cmd:        "split",
			Dir:        "right",
			Env:        []string{"NOEQUALS"},
			Pane:       "",
			Token:      "",
			Target:     "",
			Argv:       nil,
			Cwd:        "",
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
		},
		{
			Cmd:        "title",
			Title:      "a\nb",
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
			Machine:    "",
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "title",
			Title:      strings.Repeat("あ", maxPaneName+1),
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
			Machine:    "",
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
	} {
		if r := do(bad); r.OK || r.Code != "" {
			t.Fatalf("%+v must be refused: %+v", bad, r)
		}
	}
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "split",
		Dir:        "right",
		Pane:       first,
		Token:      "wrong",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); r.OK || r.Code != panecmd.CodeNotInPane {
		t.Fatalf("a wrong secret: %+v", r)
	}

	// 右に分ける（シェル）。新しい欄が右に入る
	r := do(panecmd.Request{
		Cmd:        "split",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if !r.OK || r.ID == "" {
		t.Fatalf("split right: %+v", r)
	}
	if l := ws().Layout; l.Dir != "right" || l.A.Pane != first || l.B.Pane != r.ID {
		t.Fatalf("layout after split right: %+v", l)
	}
	waitFor(t, "pane.show of the new pane", func() bool {
		for _, m := range nt.all("pane.show") {
			if strings.Contains(string(*m), `"termId":"`+r.ID+`"`) {
				return true
			}
		}
		return false
	})

	// 下に分ける（コマンド）。打った欄の下に入り、コマンドの出力が出る
	r2 := do(panecmd.Request{
		Cmd:        "split",
		Dir:        "down",
		Argv:       []string{"/bin/sh", "-c", "echo from-$X; sleep 30"},
		Env:        []string{"X=cmd"},
		Cwd:        t.TempDir(),
		Pane:       "",
		Token:      "",
		Target:     "",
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
	})
	if !r2.OK {
		t.Fatalf("split down: %+v", r2)
	}
	if l := ws().Layout; l.A.Dir != "down" || l.A.A.Pane != first || l.A.B.Pane != r2.ID {
		t.Fatalf("layout after split down: %+v", l)
	}
	waitFor(t, "output of the command", func() bool { d, _ := nt.output(t, r2.ID); return strings.Contains(string(d), "from-cmd") })

	// 左に分ける。新しい欄が打った欄の左（A）に入る
	r3 := do(panecmd.Request{
		Cmd:        "split",
		Dir:        "left",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if !r3.OK {
		t.Fatalf("split left: %+v", r3)
	}
	if l := ws().Layout; l.A.A.Dir != "right" || l.A.A.A.Pane != r3.ID || l.A.A.B.Pane != first {
		t.Fatalf("layout after split left: %+v", l)
	}

	// 小さい欄は分けない
	small := createTerm(t, c, map[string]any{"workspaceId": id, "cols": 30, "rows": 8})
	smallToken := termToken(t, srv, small)
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "split",
		Dir:        "right",
		Pane:       small,
		Token:      smallToken,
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); r.OK || !strings.Contains(r.Error, "too narrow") {
		t.Fatalf("a small pane must not split: %+v", r)
	}

	// 名前
	if r := do(panecmd.Request{
		Cmd:        "title",
		Title:      "  build ",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK {
		t.Fatalf("title: %+v", r)
	}
	if got := ws().Titles; len(got) != 1 || got[first] != "build" {
		t.Fatalf("titles: %+v", got)
	}
	if r := do(panecmd.Request{
		Cmd:        "title",
		Title:      "",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK {
		t.Fatalf("clear the title: %+v", r)
	}
	if got := ws().Titles; len(got) != 0 {
		t.Fatalf("titles after clearing: %+v", got)
	}
}

// kisui update は GUI に update.check を通知し、GUI の update.result を待って返す。
func TestPaneCmdUpdate(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	_, first := createWS(t, c)
	token := termToken(t, srv, first)

	done := make(chan panecmd.Reply, 1)
	go func() {
		done <- paneCmdDo(t, sock, panecmd.Request{
			Cmd:        "update",
			Pane:       first,
			Token:      token,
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
		})
	}()
	var id string
	waitFor(t, "update.check", func() bool {
		for _, m := range nt.all("update.check") {
			var p struct{ ID string }
			_ = json.Unmarshal(*m, &p)
			id = p.ID
		}
		return id != ""
	})
	if err := c.Notify("update.result", map[string]any{"id": id, "status": "available", "current": "0.1.0", "version": "0.2.0"}); err != nil {
		t.Fatal(err)
	}
	r := <-done
	if !r.OK || r.Update == nil || r.Update.Status != panecmd.UpdateAvailable || r.Update.Version != "0.2.0" || r.Update.Current != "0.1.0" {
		t.Fatalf("update: %+v", r)
	}

	// 欄の外からは頼めない
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "update",
		Pane:       first,
		Token:      "wrong",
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
	}); r.OK || r.Code != panecmd.CodeNotInPane {
		t.Fatalf("a wrong secret: %+v", r)
	}
	// GUI がつながっていなければ断る
	c.Close()
	waitFor(t, "owner gone", func() bool {
		srv.mu.Lock()
		defer srv.mu.Unlock()
		return srv.owner == nil
	})
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "update",
		Pane:       first,
		Token:      token,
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
	}); r.OK || !strings.Contains(r.Error, "not connected") {
		t.Fatalf("no window: %+v", r)
	}
}

// 名前はマシン（serve）の中で重ならない。kisui pane title も split --name も、ほかのペインの名前と id の形は断る。
// list は全部のワークスペースのペインを出し、find は名前か id でペインを 1 つに決める。
func TestPaneCmdNamesAndList(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFastAll(t)
	c, _ := termClient(t, sock)
	ws1, p1 := createWS(t, c)
	ws2, p2 := createWS(t, c)
	tok1, tok2 := termToken(t, srv, p1), termToken(t, srv, p2)
	do1 := func(rq panecmd.Request) panecmd.Reply {
		rq.Pane, rq.Token = p1, tok1
		return paneCmdDo(t, sock, rq)
	}
	do2 := func(rq panecmd.Request) panecmd.Reply {
		rq.Pane, rq.Token = p2, tok2
		return paneCmdDo(t, sock, rq)
	}

	if r := do1(panecmd.Request{
		Cmd:        "title",
		Title:      "foo",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK {
		t.Fatalf("title: %+v", r)
	}
	if r := do1(panecmd.Request{
		Cmd:        "title",
		Title:      " foo ",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK {
		t.Fatalf("the own name again: %+v", r)
	}
	// 別のワークスペースのペインでも、同じ名前は断る
	if r := do2(panecmd.Request{
		Cmd:        "title",
		Title:      "foo",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); r.OK || !strings.Contains(r.Error, "already used") || !strings.Contains(r.Error, p1) {
		t.Fatalf("a name that another pane has: %+v", r)
	}
	if r := do2(panecmd.Request{
		Cmd:        "title",
		Title:      "t42",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); r.OK || !strings.Contains(r.Error, "id") {
		t.Fatalf("a name like an id: %+v", r)
	}
	before := len(srv.terms.all())
	for _, name := range []string{"foo", "t1", "a\nb"} {
		if r := do2(panecmd.Request{
			Cmd:        "split",
			Dir:        "right",
			Name:       name,
			Pane:       "",
			Token:      "",
			Target:     "",
			Argv:       nil,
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
		}); r.OK {
			t.Fatalf("split --name %q must be refused: %+v", name, r)
		}
	}
	if n := len(srv.terms.all()); n != before {
		t.Fatalf("a refused split must not make a pane: %d -> %d", before, n)
	}
	r := do2(panecmd.Request{
		Cmd:        "split",
		Dir:        "right",
		Name:       " bar ",
		Pane:       "",
		Token:      "",
		Target:     "",
		Argv:       nil,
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
	if !r.OK {
		t.Fatalf("split --name bar: %+v", r)
	}
	bar := r.ID
	if got := listWS(t, c).find(ws2).Titles; got[bar] != "bar" {
		t.Fatalf("the titles of the new pane: %+v", got)
	}
	if r := do1(panecmd.Request{
		Cmd:        "title",
		Title:      "bar",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); r.OK {
		t.Fatalf("the name of the split pane is taken: %+v", r)
	}
	// 名前を外せば、ほかのペインが使える
	if r := do1(panecmd.Request{
		Cmd:        "title",
		Title:      "",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK {
		t.Fatal(r)
	}
	if r := do2(panecmd.Request{
		Cmd:        "title",
		Title:      "foo",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK {
		t.Fatalf("a name that was taken away: %+v", r)
	}

	l := do2(panecmd.Request{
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
	})
	if !l.OK || len(l.Panes) != 3 {
		t.Fatalf("list: %+v", l)
	}
	want := []panecmd.PaneInfo{
		{
			ID:            p1,
			Tab:           ws1,
			Alive:         true,
			Name:          "",
			Workspace:     "",
			WorkspaceName: "",
			TabName:       "",
			Cwd:           "",
			Title:         "",
			Self:          false,
			OpenedFrom:    nil,
		},
		{
			ID:            p2,
			Name:          "foo",
			Tab:           ws2,
			Alive:         true,
			Self:          true,
			Workspace:     "",
			WorkspaceName: "",
			TabName:       "",
			Cwd:           "",
			Title:         "",
			OpenedFrom:    nil,
		},
		{
			ID:            bar,
			Name:          "bar",
			Tab:           ws2,
			Alive:         true,
			Workspace:     "",
			WorkspaceName: "",
			TabName:       "",
			Cwd:           "",
			Title:         "",
			Self:          false,
			OpenedFrom:    nil,
		},
	}
	for i, w := range want {
		g := l.Panes[i]
		if g.ID != w.ID || g.Name != w.Name || g.Tab != w.Tab || g.Alive != w.Alive || g.Self != w.Self || g.Cwd == "" || g.TabName == "" {
			t.Errorf("list[%d] = %+v, want %+v", i, g, w)
		}
	}

	for target, want := range map[string]string{"foo": p2, "bar": bar, p1: p1} {
		if got, err := srv.terms.find(target); err != nil || got.id != want {
			t.Errorf("find(%q) = %v %v, want %s", target, got, err, want)
		}
	}
	if _, err := srv.terms.find("nope"); !errors.Is(err, errNoSuchPane) {
		t.Errorf("find of no pane: %v", err)
	}
	// 引き継ぎで受け取った名前は重なっていることがある。そのときは決めない
	tm, _ := srv.terms.get(p1)
	tm.mu.Lock()
	tm.name = "bar"
	tm.mu.Unlock()
	if _, err := srv.terms.find("bar"); !errors.Is(err, errPaneAmbiguous) {
		t.Errorf("find of a name that two panes have: %v", err)
	}
	tm.mu.Lock()
	tm.name = bar // 古い版が付けた、別のペインの id の形の名前
	tm.mu.Unlock()
	if _, err := srv.terms.find(bar); !errors.Is(err, errPaneAmbiguous) {
		t.Errorf("find of a name that is the id of another pane: %v", err)
	}
}
