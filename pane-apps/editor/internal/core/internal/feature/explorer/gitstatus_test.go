package explorer_test

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
)

// The tree has a letter for each changed file and knows the ignored paths.
func TestLoadGitStatus(t *testing.T) {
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
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	git("config", "user.email", "t@example.com")
	git("config", "user.name", "t")
	write(".gitignore", "out/\n")
	write("a.txt", "a\n")
	git("add", ".")
	git("commit", "-qm", "init")
	write("a.txt", "b\n")
	write("new.txt", "n\n")
	if err := os.Mkdir(filepath.Join(root, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	write("out/x", "x\n")

	e := explorer.New(root)
	for name, want := range map[string]string{"a.txt": "M", "new.txt": "U", ".gitignore": "", "out": ""} {
		if got := e.Git()[filepath.Join(root, name)]; got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	e.Reveal(filepath.Join(root, "out", "x"))
	ignored := map[string]bool{}
	for _, n := range e.Flat() {
		ignored[n.Name] = e.IsIgnored(n)
	}
	if want := map[string]bool{"out": true, "x": true, ".gitignore": false, "a.txt": false, "new.txt": false}; !maps.Equal(ignored, want) {
		t.Errorf("ignored: %v, want %v", ignored, want)
	}
	if err := os.Remove(filepath.Join(root, "new.txt")); err != nil {
		t.Fatal(err)
	}
	e.LoadGitStatus()
	if got := e.Git()[filepath.Join(root, "new.txt")]; got != "" {
		t.Errorf("after a change: %q", got)
	}
}
