package ctl_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// socketDirIn makes base the directory the socket directory goes under, by
// XDG_RUNTIME_DIR or (xdg false) by TMPDIR, and returns the path SocketDir
// uses there.
func socketDirIn(t *testing.T, base string, xdg bool) string {
	t.Helper()
	if xdg {
		t.Setenv("XDG_RUNTIME_DIR", base)
	} else {
		t.Setenv("XDG_RUNTIME_DIR", "")
		t.Setenv("TMPDIR", base)
	}
	return filepath.Join(base, fmt.Sprintf("shijimi-%d", os.Getuid()))
}

func wantKey(t *testing.T, err error, want any) {
	t.Helper()
	var e *msg.Error
	if !errors.As(err, &e) || !dicttest.Is(e.Msg, want) {
		t.Fatalf("err = %v", err)
	}
}

// The directory is made 0700 when it is missing, and used again when it is there.
func TestSocketDirMakesAndReuses(t *testing.T) {
	for _, xdg := range []bool{true, false} {
		want := socketDirIn(t, t.TempDir(), xdg)
		for i := range 2 {
			dir, err := ctl.SocketDir("", true)
			if err != nil || dir != want {
				t.Fatalf("xdg=%v, call %d: %s, %v", xdg, i, dir, err)
			}
			fi, err := os.Stat(dir)
			if err != nil || fi.Mode().Perm() != 0o700 {
				t.Fatalf("stat = %v, %v", fi, err)
			}
		}
	}
}

// A directory that XDG_RUNTIME_DIR names but that is not there is made too.
func TestSocketDirMakesTheDirectoryAbove(t *testing.T) {
	want := socketDirIn(t, filepath.Join(t.TempDir(), "run", "user"), true)
	if dir, err := ctl.SocketDir("", true); err != nil || dir != want {
		t.Fatalf("SocketDir = %s, %v", dir, err)
	}
}

// What is already at the path is used only when it is this user's own
// private directory, and nothing about it is changed.
func TestSocketDirRefusesWhatIsThere(t *testing.T) {
	t.Run("symlink", func(t *testing.T) {
		dir := socketDirIn(t, t.TempDir(), false)
		target := t.TempDir()
		os.Chmod(target, 0o700)
		if err := os.Symlink(target, dir); err != nil {
			t.Fatal(err)
		}
		_, err := ctl.SocketDir("", true)
		wantKey(t, err, dict.Dict.SocketDirSymlink)
	})
	t.Run("file", func(t *testing.T) {
		dir := socketDirIn(t, t.TempDir(), false)
		if err := os.WriteFile(dir, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := ctl.SocketDir("", true)
		wantKey(t, err, dict.Dict.SocketDirNotDir)
	})
	t.Run("mode", func(t *testing.T) {
		dir := socketDirIn(t, t.TempDir(), false)
		if err := os.Mkdir(dir, 0o777); err != nil {
			t.Fatal(err)
		}
		os.Chmod(dir, 0o777)
		_, err := ctl.SocketDir("", true)
		wantKey(t, err, dict.Dict.SocketDirMode)
		if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o777 {
			t.Fatalf("permission was changed to %04o", fi.Mode().Perm())
		}
	})
}

// A directory of another user is refused. Only root can make one, so the
// test runs only as root.
func TestCheckSocketDirOwner(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root to give a directory to another user")
	}
	dir := filepath.Join(t.TempDir(), "d")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(dir, 12345, 12345); err != nil {
		t.Fatal(err)
	}
	wantKey(t, ctl.CheckSocketDir(dir), dict.Dict.SocketDirOwner)
}
