package server_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// kisui pane send / keys / close は、名前か id で指したほかのペイン（別のワークスペースのものでも）に効く。
func TestPaneCmdSendKeysClose(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock := startFastAll(t)
	c, nt := termClient(t, sock)
	_, p1 := createWS(t, c)
	ws2, p2 := createWS(t, c)
	tok1, tok2 := termToken(t, srv, p1), termToken(t, srv, p2)
	do1 := func(rq panecmd.Request) panecmd.Reply {
		rq.Pane, rq.Token = p1, tok1
		return paneCmdDo(t, sock, rq)
	}
	r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "split",
		Dir:        "right",
		Name:       "foo",
		Argv:       []string{"/bin/sh"},
		Pane:       p2,
		Token:      tok2,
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
	if !r.OK {
		t.Fatalf("split --name foo: %+v", r)
	}
	foo := r.ID
	out := func() string { d, _ := nt.output(t, foo); return string(d) }
	waitFor(t, "pane.show of the split", func() bool { return len(nt.all("pane.show")) == 1 })
	focusBefore := 1

	// 文字と Enter。別のワークスペースのペインから、名前で指す
	if r := do1(panecmd.Request{
		Cmd:        "send",
		To:         "foo",
		Text:       "echo hi-$((40+2))",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK || r.ID != foo {
		t.Fatalf("send: %+v", r)
	}
	waitFor(t, "the output of the sent command", func() bool { return strings.Contains(out(), "hi-42") })
	// id でも指せる。改行は Enter になる
	if r := do1(panecmd.Request{
		Cmd:        "send",
		To:         foo,
		Text:       "echo a-$((1+1))\necho b-$((2+2))",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK {
		t.Fatalf("send by id: %+v", r)
	}
	waitFor(t, "two lines", func() bool { return strings.Contains(out(), "a-2") && strings.Contains(out(), "b-4") })
	// CRLF の改行も改行として受ける
	if r := do1(panecmd.Request{
		Cmd:        "send",
		To:         foo,
		Text:       "echo c-$((5+5))\r\necho d-$((6+6))",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !r.OK {
		t.Fatalf("send with CRLF: %+v", r)
	}
	waitFor(t, "two lines by CRLF", func() bool { return strings.Contains(out(), "c-10") && strings.Contains(out(), "d-12") })

	// キー
	if r := do1(panecmd.Request{
		Cmd:        "keys",
		To:         "foo",
		Keys:       []string{"esc", "ctrl+c"},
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
		t.Fatalf("keys: %+v", r)
	}
	if got := srv.fake(foo).pressed(); !slices.Equal(got, []string{"esc", "ctrl+c"}) {
		t.Fatalf("pressed %q", got)
	}
	if n := len(nt.all("pane.show")); n != focusBefore {
		t.Fatalf("sending must not move the focus: pane.show %d -> %d", focusBefore, n)
	}

	for _, bad := range []panecmd.Request{
		{
			Cmd:        "send",
			To:         "nope",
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
			Machine:    "",
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
			Program:    "",
		},
		{
			Cmd:        "keys",
			To:         "foo",
			Keys:       []string{"esc", "hyper+x"},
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
			Cmd:        "keys",
			To:         "nope",
			Keys:       []string{"esc"},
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
			Cmd:        "close",
			To:         "nope",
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
		if r := do1(bad); r.OK || r.Error == "" {
			t.Fatalf("%+v must be refused with a reason: %+v", bad, r)
		}
	}
	if r := do1(panecmd.Request{
		Cmd:        "send",
		To:         "nope",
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); !strings.Contains(r.Error, "no pane") {
		t.Fatalf("the reason for no pane: %+v", r)
	}

	// 閉じる
	if r := do1(panecmd.Request{
		Cmd:        "close",
		To:         "foo",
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
	}); !r.OK || r.ID != foo {
		t.Fatalf("close: %+v", r)
	}
	if listTerms(t, c)[foo] != nil || srv.fake(foo) != nil {
		t.Fatal("the pane is still there")
	}
	if l := listWS(t, c).find(ws2).Terms; !slices.Equal(l, []string{p2}) {
		t.Fatalf("panes after close: %+v", l)
	}
	if slices.ContainsFunc(runPanes(t, c, p2), func(p panecmd.PaneInfo) bool { return p.Name == "foo" }) {
		t.Fatal("the name of a closed pane is still there")
	}
	// どのペインも閉じられる。タブの最後のペインを閉じると、タブ（ワークスペース）も閉じる
	if r := do1(panecmd.Request{
		Cmd:        "close",
		To:         p2,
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
	}); !r.OK || r.ID != p2 {
		t.Fatalf("close the last pane of a tab: %+v", r)
	}
	if listWS(t, c).find(ws2) != nil {
		t.Fatal("the tab is still there after its last pane was closed")
	}
}
