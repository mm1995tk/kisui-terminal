package backend_test

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
)

func putFile(t *testing.T, h *host, params map[string]any, data string) (string, error) {
	t.Helper()
	params["data"] = base64.StdEncoding.EncodeToString([]byte(data))
	r, err := h.request("term.putFile", params)
	if err != nil {
		return "", err
	}
	return r.(map[string]any)["path"].(string), nil
}

// 分けて送った中身が、元の名前のファイルに順につながる。ほかの利用者には読めない。
func TestPutFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	h := newHost(t)
	h.start(t, "t1")
	file, err := putFile(t, h, map[string]any{"termId": "t1", "name": "画面 1.png", "more": true}, "abc")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(file, tmp) || filepath.Base(file) != "画面 1.png" {
		t.Errorf("path %q", file)
	}
	if again, err := putFile(t, h, map[string]any{"termId": "t1", "path": file}, "def"); err != nil || again != file {
		t.Fatalf("%q, %v", again, err)
	}
	if b, err := os.ReadFile(file); err != nil || string(b) != "abcdef" {
		t.Errorf("%q, %v", b, err)
	}
	if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("%v, %v", fi.Mode(), err)
	}
	// 同じ名前でも、前のものを上書きしない
	if other, err := putFile(t, h, map[string]any{"termId": "t1", "name": "画面 1.png"}, "x"); err != nil || other == file {
		t.Errorf("%q, %v", other, err)
	}
}

// 続きは、同じターミナルの、続きを待っているファイルにだけ書ける。
func TestPutFileWritesOnlyItsUploads(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	h := newHost(t)
	h.start(t, "t1")
	h.start(t, "t2")
	mine := filepath.Join(t.TempDir(), "mine")
	if err := os.WriteFile(mine, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	open, err := putFile(t, h, map[string]any{"termId": "t1", "name": "a", "more": true}, "a")
	if err != nil {
		t.Fatal(err)
	}
	done, err := putFile(t, h, map[string]any{"termId": "t1", "name": "b"}, "b")
	if err != nil {
		t.Fatal(err)
	}
	for _, params := range []map[string]any{
		{"termId": "t1", "path": mine},
		{"termId": "t2", "path": open},
		{"termId": "t1", "path": done},
		{"termId": "none", "name": "c"},
	} {
		if _, err := putFile(t, h, params, "x"); !isCode(err, apphost.CodeNotFound) {
			t.Errorf("%v: %v", params, err)
		}
	}
	if b, _ := os.ReadFile(mine); string(b) != "keep" {
		t.Errorf("mine is %q", b)
	}
}

// 先に作られていた、自分だけのものでない置き場には書かない。
func TestPutFileRefusesSharedFolder(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	h := newHost(t)
	h.start(t, "t1")
	file, err := putFile(t, h, map[string]any{"termId": "t1", "name": "a"}, "a")
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Dir(filepath.Dir(file))
	if err := os.Chmod(base, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := putFile(t, h, map[string]any{"termId": "t1", "name": "a"}, "a"); err == nil {
		t.Error("wrote into a folder others can read")
	}
	if err := os.RemoveAll(base); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), base); err != nil {
		t.Fatal(err)
	}
	if _, err := putFile(t, h, map[string]any{"termId": "t1", "name": "a"}, "a"); err == nil {
		t.Error("wrote through a link")
	}
}

// 次に置くとき、7 日より前に置いたものだけを消す。
func TestPutFileRemovesOldFiles(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	h := newHost(t)
	h.start(t, "t1")
	put := func() string {
		t.Helper()
		file, err := putFile(t, h, map[string]any{"termId": "t1", "name": "a"}, "a")
		if err != nil {
			t.Fatal(err)
		}
		return file
	}
	const week = 7 * 24 * time.Hour
	old, recent := put(), put()
	for file, age := range map[string]time.Duration{old: week + time.Hour, recent: week - time.Hour} {
		at := time.Now().Add(-age)
		if err := os.Chtimes(filepath.Dir(file), at, at); err != nil {
			t.Fatal(err)
		}
	}
	put()
	if _, err := os.Stat(filepath.Dir(old)); !os.IsNotExist(err) {
		t.Errorf("old: %v", err)
	}
	if _, err := os.Stat(recent); err != nil {
		t.Errorf("recent: %v", err)
	}
}

// どんな名前を言われても、置き場の中の 1 つのファイルになる。拡張子は残る。
func TestPutFileName(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	h := newHost(t)
	h.start(t, "t1")
	long := strings.Repeat("あ", 100)
	for in, want := range map[string]string{
		"shot.png":         "shot.png",
		"../../etc/passwd": "passwd",
		"..":               "file",
		"a/":               "file",
		"a\x1b[201~\n.png": "a_[201~_.png",
		long + ".png":      strings.Repeat("あ", 65) + ".png",
	} {
		file, err := putFile(t, h, map[string]any{"termId": "t1", "name": in}, "x")
		if err != nil {
			t.Errorf("%q: %v", in, err)
			continue
		}
		if got := filepath.Base(file); got != want {
			t.Errorf("%q became %q, want %q", in, got, want)
		}
		if b, err := os.ReadFile(file); err != nil || string(b) != "x" {
			t.Errorf("%q: %q, %v", in, b, err)
		}
	}
}
