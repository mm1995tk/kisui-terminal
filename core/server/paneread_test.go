package server

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// kisui pane read は、名前か id で指したペイン（別のワークスペースのものでも）の画面を字で返す。色は入らず、
// --lines で scrollback を遡る。
func TestPaneCmdRead(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFastAll(t)
	c, _ := termClient(t, sock)
	_, p1 := createWS(t, c)
	_, p2 := createWS(t, c)
	tok1, tok2 := termToken(t, srv, p1), termToken(t, srv, p2)
	do1 := func(rq panecmd.Request) panecmd.Reply {
		rq.Pane, rq.Token = p1, tok1
		return paneCmdDo(t, sock, rq)
	}
	do2 := func(rq panecmd.Request) panecmd.Reply {
		rq.Pane, rq.Token = p2, tok2
		return paneCmdDo(t, sock, rq)
	}

	// 24 行のペインに 40 行と、色の付いた行（行末に空白）を出す
	script := `i=1; while [ $i -le 40 ]; do echo line$i; i=$((i+1)); done; printf '\033[31mred\033[0m   \n'; sleep 30`
	r := do1(panecmd.Request{
		Cmd:        "split",
		Dir:        "right",
		Name:       "worker",
		Argv:       []string{"/bin/sh", "-c", script},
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
	if !r.OK {
		t.Fatalf("split: %+v", r)
	}
	worker := r.ID
	var screen panecmd.Reply
	waitFor(t, "the output on the screen", func() bool {
		screen = do2(panecmd.Request{
			Cmd:        "read",
			To:         "worker",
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
		})
		return screen.OK && strings.Contains(screen.Text, "red")
	})
	if screen.ID != worker {
		t.Errorf("the id of the pane read: %q, want %q", screen.ID, worker)
	}
	if !strings.HasSuffix(screen.Text, "line40\nred\n") || strings.Contains(screen.Text, "\x1b") {
		t.Errorf("the screen: %q", screen.Text)
	}
	if strings.Contains(screen.Text, "line1\n") {
		t.Errorf("the screen without --lines has the scrollback: %q", screen.Text)
	}

	// --lines で scrollback を遡る（id でも指せる）
	all := do2(panecmd.Request{
		Cmd:        "read",
		To:         worker,
		Lines:      100,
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if !all.OK || !strings.HasPrefix(all.Text, "line1\nline2\n") || !strings.HasSuffix(all.Text, "line40\nred\n") {
		t.Errorf("read --lines 100: %+v", all)
	}
	some := do2(panecmd.Request{
		Cmd:        "read",
		To:         worker,
		Lines:      2,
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if n := strings.Count(some.Text, "\n") - strings.Count(screen.Text, "\n"); !some.OK || n != 2 {
		t.Errorf("read --lines 2 has %d more lines than the screen: %+v", n, some)
	}

	if r := do2(panecmd.Request{
		Cmd:        "read",
		To:         "nobody",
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
	}); r.OK || !strings.Contains(r.Error, "no pane") {
		t.Errorf("a name that no pane has: %+v", r)
	}
	if r := do2(panecmd.Request{
		Cmd:        "read",
		To:         "worker",
		Lines:      -1,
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
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); r.OK || !strings.Contains(r.Error, "negative") {
		t.Errorf("negative lines: %+v", r)
	}
}
