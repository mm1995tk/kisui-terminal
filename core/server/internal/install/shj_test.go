package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	t.Setenv(EnvShjDir, dir)
	if got := bundledShjDir(); got != "" {
		t.Fatalf("no shj: %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "shj"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := bundledShjDir(); got != "" {
		t.Fatalf("non-executable shj used: %q", got)
	}
	if err := os.Chmod(filepath.Join(dir, "shj"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := bundledShjDir(); got != dir {
		t.Fatalf("dir %q, want %q", got, dir)
	}
}

func TestBundledShjDirNextToKisui(t *testing.T) {
	t.Setenv(EnvShjDir, "")
	exe, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	// テストの実行ファイルの隣に shj は無い
	if d := bundledShjDir(); d != "" {
		t.Fatalf("unexpected dir %q next to %s", d, exe)
	}
}
