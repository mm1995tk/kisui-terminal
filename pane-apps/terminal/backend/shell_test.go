package backend_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend"
)

// 頼まれたシェルは、実行できるファイルならそれで始め、使えなければ、別のシェルに替えずに理由を付けて断る。
// 覚えていたシェルが使えなければ、このマシンの既定にする。
func TestShellToStart(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/sh")
	file := func(name string, mode os.FileMode) string {
		p := filepath.Join(home, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	one, own, plain := file("one", 0o755), file("own", 0o755), file("plain", 0o644)
	h := newHost(t)
	h.configured = own
	for _, tc := range []struct{ v, want string }{{"", own}, {one, one}, {"~/one", one}} {
		if got, err := h.mgr.AskedShell(tc.v); err != nil || got != tc.want {
			t.Errorf("asked %q: %q, %v, want %q", tc.v, got, err, tc.want)
		}
		if got := h.mgr.RememberedShell(tc.v); got != tc.want {
			t.Errorf("remembered %q: %q, want %q", tc.v, got, tc.want)
		}
	}
	for _, bad := range []string{"~/none", "one", "~", plain, one + " -l"} {
		_, err := h.mgr.AskedShell(bad)
		var data struct{ Reason, Shell string }
		if e, ok := err.(*apphost.Error); ok {
			_ = json.Unmarshal(e.Data, &data)
		}
		if !isCode(err, apphost.CodeInvalidParams) || data.Reason != "shell" || data.Shell == "" {
			t.Errorf("asked %q: %v (%+v)", bad, err, data)
		}
		if got := h.mgr.RememberedShell(bad); got != own {
			t.Errorf("remembered %q: %q, want %q", bad, got, own)
		}
	}
}

// [server] shell が無いファイル・実行できないファイルでも、断らずに、警告を（同じ間違いには 1 度だけ）出して $SHELL で始める。
// Window がその値をそのまま渡したとき（手元のマシン）でも同じ。
func TestConfiguredShellThatCannotRun(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/sh")
	none, plain, own := filepath.Join(home, "none"), filepath.Join(home, "plain"), filepath.Join(home, "own")
	for p, mode := range map[string]os.FileMode{plain: 0o644, own: 0o755} {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), mode); err != nil {
			t.Fatal(err)
		}
	}
	var logs bytes.Buffer
	h := serve(t, slog.New(slog.NewTextHandler(&logs, nil)), backend.Spec())
	asked := func(v, want string) {
		t.Helper()
		if got, err := h.mgr.AskedShell(v); err != nil || got != want {
			t.Errorf("[server] shell %q, asked %q: %q, %v, want %q", h.configured, v, got, err, want)
		}
	}
	warned := func(path string) {
		t.Helper()
		if n := strings.Count(logs.String(), "starting $SHELL instead\" shell="+path); n != 1 {
			t.Errorf("%d warnings of %s: %s", n, path, logs.String())
		}
	}
	h.configured = none
	asked("", "/bin/sh")
	asked("", "/bin/sh")
	asked(none, "/bin/sh")
	asked("~/none", "/bin/sh")
	warned(none)
	h.configured = plain
	asked("", "/bin/sh")
	warned(plain)
	// [server] shell と別の、使えないシェルは断る
	if _, err := h.mgr.AskedShell(none); err == nil {
		t.Error("a shell that is not [server] shell and cannot be run was accepted")
	}
	h.configured = own // 直した
	asked("", own)
}
