package explorer

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The file explorer keeps its git status for a GUI (ctl.PrimaryFile.Git): the
// letters of git status by absolute path and the ignored paths, and the same
// value while nothing changes.
func TestGitReport(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git := func(a ...string) {
		t.Helper()
		cmd := exec.Command("git", a...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
	git("init", "-q")
	git("config", "user.email", "t@example.com")
	git("config", "user.name", "t")
	os.WriteFile(filepath.Join(root, ".gitignore"), []byte("out/\n"), 0o644)
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644)
	git("add", ".")
	git("commit", "-qm", "init")
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("b\n"), 0o644)
	os.WriteFile(filepath.Join(root, "new.txt"), []byte("n\n"), 0o644)
	os.Mkdir(filepath.Join(root, "out"), 0o755)
	os.WriteFile(filepath.Join(root, "out", "x"), []byte("x\n"), 0o644)

	e := New(root)
	r := e.GitReport()
	if r == nil {
		t.Fatal("no report in a git repository")
	}
	if r.Status[filepath.Join(root, "a.txt")] != " M" || r.Status[filepath.Join(root, "new.txt")] != "??" || len(r.Status) != 2 {
		t.Errorf("status: %v", r.Status)
	}
	if !slices.Equal(r.Ignored, []string{filepath.Join(root, "out")}) {
		t.Errorf("ignored: %v", r.Ignored)
	}
	e.LoadGitStatus()
	if e.GitReport() != r {
		t.Error("a new value while nothing changed")
	}
	os.Remove(filepath.Join(root, "new.txt"))
	e.LoadGitStatus()
	if g := e.GitReport(); g == r || len(g.Status) != 1 {
		t.Errorf("after a change: %v", g)
	}
	if New(t.TempDir()).GitReport() != nil {
		t.Error("a report outside a git repository")
	}
}

// However long the paths are, the report keeps them under maxGitBytes in all,
// so that the line to kisui stays under its limit.
func TestGitReportKeepsUnderTheBytes(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	root := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	long := strings.Repeat("x", 240)
	for i := range 5000 {
		os.WriteFile(filepath.Join(root, fmt.Sprintf("%s%05d", long, i)), nil, 0o644)
	}
	r := New(root).GitReport()
	if r == nil {
		t.Fatal("no report")
	}
	n := 0
	for p := range r.Status {
		n += len(p)
	}
	if n > maxGitBytes || len(r.Status) == 0 || len(r.Status) == 5000 {
		t.Errorf("%d paths, %d bytes", len(r.Status), n)
	}
}

// jsonLen is never less than the length of the JSON string.
func TestJSONLenCoversTheEscapes(t *testing.T) {
	for _, s := range []string{"", "a/b.txt", "<&>", "\x01\x1f", "\"\\", "\xff\xfe", "日本語", " "} {
		b, _ := json.Marshal(s)
		if jsonLen(s) < len(b) {
			t.Errorf("%q: %d < %d", s, jsonLen(s), len(b))
		}
	}
}
