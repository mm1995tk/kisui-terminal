package server

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// kisui pane send / keys / close は、名前か id で指したほかのペイン（別のワークスペースのものでも）に効く。
func TestPaneCmdSendKeysClose(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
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

	// キー。前景のコマンドを Ctrl+C で止める
	if r := do1(panecmd.Request{
		Cmd:        "send",
		To:         "foo",
		Text:       "sleep 30; echo not-stopped",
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
		t.Fatal(r)
	}
	fooTerm, _ := srv.prog(foo)
	waitFor(t, "sleep in the foreground", fooTerm.Busy)
	if r := do1(panecmd.Request{
		Cmd:        "keys",
		To:         "foo",
		Keys:       []string{"ctrl+c"},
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
		t.Fatalf("keys ctrl+c: %+v", r)
	}
	if r := do1(panecmd.Request{
		Cmd:        "send",
		To:         "foo",
		Text:       "echo after-$((3+3))",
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
		t.Fatal(r)
	}
	waitFor(t, "the shell after ctrl+c", func() bool { return strings.Contains(out(), "after-6") })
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
			Cmd:        "send",
			To:         "foo",
			Text:       "a\x1b[201~b",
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
			Cmd:        "send",
			To:         "foo",
			Text:       "a\rb",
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
			Cmd:        "send",
			To:         "foo",
			Text:       strings.Repeat("a", 64<<10+1),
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
			To:         "foo",
			Keys:       slices.Repeat([]string{"esc"}, 64+1),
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
	if _, err := srv.prog(foo); err == nil {
		t.Fatal("the pane is still there")
	}
	if l := listWS(t, c).find(ws2).Terms; !slices.Equal(l, []string{p2}) {
		t.Fatalf("panes after close: %+v", l)
	}
	if _, err := srv.panes.find("foo"); !errors.Is(err, errNoSuchPane) {
		t.Fatalf("the name of a closed pane: %v", err)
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

// bracketed paste を有効にしたプログラムには、文字を貼り付けとして送る。
func TestPaneCmdSendBracketedPaste(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	_, p := createWS(t, c)
	tok := termToken(t, srv, p)
	do := func(rq panecmd.Request) panecmd.Reply {
		rq.Pane, rq.Token = p, tok
		return paneCmdDo(t, sock, rq)
	}
	r := do(panecmd.Request{
		Cmd:        "split",
		Dir:        "right",
		Argv:       []string{"/bin/sh", "-c", `stty -echo; printf '\033[?2004hREADY\n'; exec od -c`},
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
	})
	if !r.OK {
		t.Fatal(r)
	}
	id := r.ID
	waitFor(t, "ready", func() bool { d, _ := nt.output(t, id); return bytes.Contains(d, []byte("READY")) })
	if r := do(panecmd.Request{
		Cmd:        "send",
		To:         id,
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
	}); !r.OK {
		t.Fatal(r)
	}
	if r := do(panecmd.Request{
		Cmd:        "keys",
		To:         id,
		Keys:       []string{"ctrl+d"},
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
		t.Fatal(r)
	}
	// od -c は ESC を 033 と書く。Enter（CR）は端末が改行にする（icrnl）
	waitFor(t, "the paste", func() bool {
		d, _ := nt.output(t, id)
		s := strings.Join(strings.Fields(string(d)), " ")
		return strings.Contains(s, "033 [ 2 0 0 ~ x 033 [ 2 0 1 ~ \\n")
	})
}
