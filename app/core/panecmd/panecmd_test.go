package panecmd_test

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/ctl"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
)

func TestHasScheme(t *testing.T) {
	for s, want := range map[string]bool{
		"https://example.com": true,
		"http://x":            true,
		"ftp://x":             true,
		"a.png":               false,
		"./a://b":             false,
		"/tmp/x://y":          false,
		"a.b://c":             false,
		"://x":                false,
	} {
		if got := panecmd.HasScheme(s); got != want {
			t.Errorf("HasScheme(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv(panecmd.EnvSocket, "/s")
	t.Setenv(panecmd.EnvPane, "t1")
	t.Setenv(panecmd.EnvToken, "")
	if _, err := panecmd.FromEnv(); err != panecmd.ErrNotInPane {
		t.Fatalf("without a secret: %v", err)
	}
	t.Setenv(panecmd.EnvToken, "x")
	if p, err := panecmd.FromEnv(); err != nil || p != (panecmd.Pane{Socket: "/s", ID: "t1", Token: "x"}) {
		t.Fatalf("%+v %v", p, err)
	}
}

// When the socket does not answer, the error is ErrNoServer and its text is the
// one of the dial only (the message around it says that kisui serve is not running).
func TestDoWithoutServer(t *testing.T) {
	dir := socketDir(t)
	for _, sock := range []string{
		filepath.Join(dir, "none.rpc"),         // no socket in the directory
		filepath.Join(dir, "gone", "none.rpc"), // no directory
	} {
		p := panecmd.Pane{Socket: sock, ID: "t1", Token: "x"}
		_, err := p.Do(panecmd.Request{
			Cmd:        "open",
			Target:     "https://example.com/",
			Pane:       "",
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
		})
		if !errors.Is(err, panecmd.ErrNoServer) || strings.Contains(err.Error(), panecmd.ErrNoServer.Error()) {
			t.Fatalf("%s: err: %v", sock, err)
		}
	}
}

// socketDir is a private (0700) folder with a short path: the path of a Unix
// socket may be at most about 100 bytes, and t.TempDir can be longer.
func socketDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "kp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

// serveOnce listens on sock and answers every request with reply. The channel
// gets the requests that came.
func serveOnce(t *testing.T, sock string, reply panecmd.Reply) <-chan panecmd.Request {
	t.Helper()
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	got := make(chan panecmd.Request, 8)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			var rq panecmd.Request
			if json.NewDecoder(c).Decode(&rq) == nil {
				got <- rq
				_ = json.NewEncoder(c).Encode(reply)
			}
			c.Close()
		}
	}()
	return got
}

// In a private directory of this user, Do sends the request with the id and
// the secret of the pane and returns the reply.
func TestDoInPrivateDir(t *testing.T) {
	sock := filepath.Join(socketDir(t), "serve-primary.rpc")
	got := serveOnce(t, sock, panecmd.Reply{
		OK:     true,
		ID:     "t7",
		Error:  "",
		Code:   "",
		Update: nil,
		Panes:  nil,
		Text:   "",
		DB:     nil,
		Result: nil,
	})
	r, err := panecmd.Pane{Socket: sock, ID: "t1", Token: "x"}.Do(panecmd.Request{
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
	if err != nil || r.ID != "t7" {
		t.Fatalf("reply %+v, err %v", r, err)
	}
	if rq := <-got; rq.Cmd != "split" || rq.Pane != "t1" || rq.Token != "x" {
		t.Fatalf("request %+v", rq)
	}
}

// Do connects to nothing when the directory of the socket is not a private
// directory of this user: the secret of the pane is not sent to a socket that
// another user may have put there.
func TestDoRefusesOtherSocketDir(t *testing.T) {
	t.Run("permission", func(t *testing.T) {
		dir := socketDir(t)
		sock := filepath.Join(dir, "serve-primary.rpc")
		got := serveOnce(t, sock, panecmd.Reply{
			OK:     true,
			Error:  "",
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		wantRefused(t, sock, got, ctl.SocketDirMode)
	})
	t.Run("symlink", func(t *testing.T) {
		dir := socketDir(t)
		got := serveOnce(t, filepath.Join(dir, "serve-primary.rpc"), panecmd.Reply{
			OK:     true,
			Error:  "",
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		link := filepath.Join(socketDir(t), "link")
		if err := os.Symlink(dir, link); err != nil {
			t.Fatal(err)
		}
		wantRefused(t, filepath.Join(link, "serve-primary.rpc"), got, ctl.SocketDirSymlink)
	})
	t.Run("file", func(t *testing.T) {
		file := filepath.Join(socketDir(t), "file")
		if err := os.WriteFile(file, nil, 0o700); err != nil {
			t.Fatal(err)
		}
		wantRefused(t, filepath.Join(file, "serve-primary.rpc"), nil, ctl.SocketDirNotDir)
	})
}

// wantRefused fails unless Do on sock is refused for problem, is not taken
// for a server that is not running, and no request reached got.
func wantRefused(t *testing.T, sock string, got <-chan panecmd.Request, problem string) {
	t.Helper()
	_, err := panecmd.Pane{Socket: sock, ID: "t1", Token: "x"}.Do(panecmd.Request{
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
	var de *ctl.SocketDirError
	if !errors.As(err, &de) || de.Problem != problem || de.Dir != filepath.Dir(sock) {
		t.Fatalf("err = %v, want %s", err, problem)
	}
	if errors.Is(err, panecmd.ErrNoServer) {
		t.Fatalf("taken for a server that is not running: %v", err)
	}
	select {
	case rq := <-got:
		t.Fatalf("a request was sent: %+v", rq)
	default:
	}
}
