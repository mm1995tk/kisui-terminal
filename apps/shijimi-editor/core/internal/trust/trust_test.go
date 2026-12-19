package trust

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/config"
)

// untrusted gives the test a state directory of its own, so that no folder
// is trusted.
func untrusted(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
}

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
	if got, want := repoTop(sub), Canonical(root); got != want {
		t.Fatalf("repoTop = %q, want %q", got, want)
	}
}

// A path that the list cannot hold as one line is not written.
func TestTrustRefusesALineBreak(t *testing.T) {
	untrusted(t)
	o := config.Options{DirSuffix: "", Sections: nil, NoProject: false}
	dir := filepath.Join(t.TempDir(), "p\n"+t.TempDir())
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Skip(err)
	}
	if err := Add(o, dir); err == nil {
		t.Fatal("a path with a line break was written")
	}
	if len(trustedFolders(o)) != 0 {
		t.Fatal("something was trusted")
	}
}
