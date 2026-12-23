package extcmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/paths"
)

// The top of a repository whose folder's name ends in a space is the folder
// itself.
func TestRepoTopKeepsTrailingSpaces(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	root := filepath.Join(t.TempDir(), "project ")
	os.Mkdir(root, 0o755)
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	sub := filepath.Join(root, "sub")
	os.Mkdir(sub, 0o755)
	if got, want := repoTop(sub), paths.Canonical(root); got != want {
		t.Fatalf("repoTop = %q, want %q", got, want)
	}
}
