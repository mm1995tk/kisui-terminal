package install_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/install"
)

func pathOf(env []string) string {
	p := ""
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "PATH="); ok {
			p = v
		}
	}
	return p
}

// KISUI_SHJ_DIR の shj は、実行できるときだけ使う。
func TestBundledShjDirFromEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(install.EnvShjDir, dir)
	if got := install.Lookup().Shj; got != "" {
		t.Fatalf("no shj: %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "shj"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := install.Lookup().Shj; got != "" {
		t.Fatalf("non-executable shj used: %q", got)
	}
	if err := os.Chmod(filepath.Join(dir, "shj"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := install.Lookup().Shj; got != dir {
		t.Fatalf("dir %q, want %q", got, dir)
	}
}

// KISUI_SHJ_DIR が無ければ、実行ファイル（シンボリックリンクはたどる）の隣の shj を使う。
func TestBundledShjDirNextToKisui(t *testing.T) {
	t.Setenv(install.EnvShjDir, "")
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe, link := filepath.Join(dir, "kisui-dev"), filepath.Join(t.TempDir(), "kisui-dev")
	if err := os.WriteFile(exe, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(exe, link); err != nil {
		t.Fatal(err)
	}
	useExecutable(t, link)
	if d := install.Lookup().Shj; d != "" {
		t.Fatalf("unexpected dir %q next to %s", d, exe)
	}
	if err := os.WriteFile(filepath.Join(dir, "shj"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if d := install.Lookup().Shj; d != dir {
		t.Fatalf("dir %q, want %q", d, dir)
	}
}
