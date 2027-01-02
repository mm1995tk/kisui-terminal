package install_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/install"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// fakeVersion は、版ごとのフォルダ（~/.cache/kisui-terminal/<版>/ のような）に、名前を出すだけの kisui と shj を作る。
func fakeVersion(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"kisui", "shj"} {
		script := "#!/bin/sh\necho " + name + " " + tool + ` "$@"` + "\n"
		if err := os.WriteFile(filepath.Join(dir, tool), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// useExecutable は、この kisui の実行ファイルを path に見せる。
func useExecutable(t *testing.T, path string) {
	t.Helper()
	install.SetExecutableForTest(t, func() (string, error) { return path, nil })
}

// isolateCache は、キャッシュのフォルダをテスト用にする（macOS は $HOME/Library/Caches、Linux は XDG_CACHE_HOME）。
func isolateCache(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv(install.EnvShjDir, "")
	t.Setenv("PATH", "/usr/bin:/bin")
}

// 版を上げて serve が引き継いだあと、前から開いていたシェルの shj と kisui は新しい版を起動する。
// 古い版のフォルダが消されても動く。
func TestCurrentFollowsNewVersion(t *testing.T) {
	isolateCache(t)
	v1, v2 := fakeVersion(t, "v1"), fakeVersion(t, "v2")

	useExecutable(t, filepath.Join(v1, "kisui"))
	dirs := install.Lookup() // 古い版の serve が始めたシェルに渡したもの
	env := dirs.WithPath(nil)
	cur := dirs.Kisui
	if cur == "" || strings.Contains(cur, v1) {
		t.Fatalf("dir = %q, want a folder independent of the version", cur)
	}
	if dirs.Shj != cur || dirs.KisuiExe != filepath.Join(cur, "kisui") {
		t.Fatalf("dirs = %+v", dirs)
	}
	if p := pathOf(env); strings.Contains(p, v1) || !strings.HasPrefix(p, cur+":") {
		t.Fatalf("PATH = %q", p)
	}
	if fi, err := os.Stat(cur); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("current dir: %v %v", fi, err)
	}

	run := func() string {
		t.Helper()
		cmd := exec.Command("/bin/sh", "-c", "shj; kisui open")
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return string(out)
	}
	if got, want := run(), "v1 shj\nv1 kisui open\n"; got != want {
		t.Fatalf("before handover: %q, want %q", got, want)
	}

	// 新しい版の serve が引き継いで始まる（Serve が向け直す）。古い版のフォルダは消される
	useExecutable(t, filepath.Join(v2, "kisui"))
	if _, err := install.PointCurrent(); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(v1); err != nil {
		t.Fatal(err)
	}
	if got, want := run(), "v2 shj\nv2 kisui open\n"; got != want {
		t.Fatalf("after handover: %q, want %q", got, want)
	}
	// 向け直しの一時的な名前は残らない
	ents, err := os.ReadDir(cur)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	if strings.Join(names, " ") != "kisui shj" {
		t.Fatalf("current dir has %v", names)
	}

	// 新しい版に同梱の shj が無ければ、shj のリンクを消す（PATH のほかの shj を使う）
	if err := os.Remove(filepath.Join(v2, "shj")); err != nil {
		t.Fatal(err)
	}
	if _, err := install.PointCurrent(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(cur, "shj")); !os.IsNotExist(err) {
		t.Fatalf("shj link left: %v", err)
	}
}

// ターミナルの中のコマンド（シェルでないもの）の PATH にも、版によらないフォルダを足す。
func TestWithKisuiPathUsesCurrent(t *testing.T) {
	isolateCache(t)
	v1 := fakeVersion(t, "v1")
	useExecutable(t, filepath.Join(v1, "kisui"))
	cur, err := install.PointCurrent()
	if err != nil {
		t.Fatal(err)
	}
	if p := pathOf(install.Lookup().WithPath(nil)); p != cur+":/usr/bin:/bin" {
		t.Fatalf("PATH = %q", p)
	}
}

// ほかのユーザーが書き換えられるフォルダなら版によらないフォルダを使わず、今まで通り版ごとのフォルダを渡す。
func TestCurrentRefusesUnsafeDir(t *testing.T) {
	v1 := fakeVersion(t, "v1")
	for _, tc := range []struct {
		name  string
		spoil func(t *testing.T, parent, cur string)
	}{
		{"cache dir writable by others", func(t *testing.T, parent, cur string) {
			if err := os.Chmod(filepath.Dir(parent), 0o777); err != nil {
				t.Fatal(err)
			}
		}},
		{"kisui-terminal is a symlink", func(t *testing.T, parent, cur string) {
			if err := os.RemoveAll(parent); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(t.TempDir(), parent); err != nil {
				t.Fatal(err)
			}
		}},
		{"current is a symlink", func(t *testing.T, parent, cur string) {
			if err := os.RemoveAll(cur); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(t.TempDir(), cur); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateCache(t)
			useExecutable(t, filepath.Join(v1, "kisui"))
			cur, err := install.PointCurrent()
			if err != nil {
				t.Fatal(err)
			}
			tc.spoil(t, filepath.Dir(cur), cur)
			if _, err := install.PointCurrent(); err == nil {
				t.Fatal("unsafe dir accepted")
			}
			if d := install.Lookup(); d.Kisui != v1 || d.Shj != v1 || d.KisuiExe != filepath.Join(v1, "kisui") {
				t.Fatalf("dirs = %+v, want those of %q", d, v1)
			}
		})
	}
}

// 実行ファイルが kisui でないとき（go test・go run）は、版によらないフォルダに触らない。
func TestCurrentSkippedWhenNotKisui(t *testing.T) {
	isolateCache(t)
	useExecutable(t, filepath.Join(t.TempDir(), "server.test"))
	if cur, err := install.PointCurrent(); err != nil || cur != "" {
		t.Fatalf("PointCurrent = %q, %v", cur, err)
	}
}

// umask 002 のホスト（Ubuntu の既定など）では kisui-terminal や current がグループに書ける許可で作られる。
// 本人のフォルダなら、グループとほかの人の書き込みを落として使う。
func TestCurrentFixesGroupWritableDir(t *testing.T) {
	isolateCache(t)
	v1 := fakeVersion(t, "v1")
	useExecutable(t, filepath.Join(v1, "kisui"))
	cur, err := install.PointCurrent()
	if err != nil {
		t.Fatal(err)
	}
	parent := filepath.Dir(cur)
	if err := os.Chmod(parent, 0o775); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(cur, 0o777); err != nil {
		t.Fatal(err)
	}
	got, err := install.PointCurrent()
	if err != nil || got != cur {
		t.Fatalf("PointCurrent = %q, %v; want %q", got, err, cur)
	}
	for p, want := range map[string]os.FileMode{parent: 0o755, cur: 0o755} {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != want {
			t.Fatalf("%s: %v, want %v", p, fi.Mode().Perm(), want)
		}
	}
	if d := install.Lookup(); d.Kisui != cur || d.Shj != cur {
		t.Fatalf("dirs = %+v, want %q", d, cur)
	}
}

// キャッシュのフォルダをほかのユーザーが書けるなら、その中に何も作らない（確かめてから作る）。
func TestCurrentChecksBeforeCreating(t *testing.T) {
	isolateCache(t)
	v1 := fakeVersion(t, "v1")
	useExecutable(t, filepath.Join(v1, "kisui"))
	base, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(base, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := install.PointCurrent(); err == nil {
		t.Fatal("unsafe cache dir accepted")
	}
	if _, err := os.Lstat(filepath.Join(base, "kisui-terminal")); !os.IsNotExist(err) {
		t.Fatalf("kisui-terminal created in an unsafe cache dir: %v", err)
	}
}

// 安定版と nightly は別のフォルダを使い、互いのリンクを書き換えない。
func TestCurrentSeparatesChannels(t *testing.T) {
	isolateCache(t)
	stable, nightly := fakeVersion(t, "stable"), fakeVersion(t, "nightly")

	buildinfo.SetForTest(t, "")
	useExecutable(t, filepath.Join(stable, "kisui"))
	cs, err := install.PointCurrent()
	if err != nil {
		t.Fatal(err)
	}
	buildinfo.SetForTest(t, buildinfo.Nightly)
	useExecutable(t, filepath.Join(nightly, "kisui"))
	cn, err := install.PointCurrent()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(cs) != "current" || filepath.Base(cn) != "current-nightly" || filepath.Dir(cs) != filepath.Dir(cn) {
		t.Fatalf("stable %q, nightly %q", cs, cn)
	}
	for dir, want := range map[string]string{cs: stable, cn: nightly} {
		for _, tool := range []string{"kisui", "shj"} {
			if got, err := os.Readlink(filepath.Join(dir, tool)); err != nil || got != filepath.Join(want, tool) {
				t.Fatalf("%s/%s -> %q, %v; want %q", dir, tool, got, err, filepath.Join(want, tool))
			}
		}
	}
}
