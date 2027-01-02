package trust_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
)

// untrusted gives the test a state directory of its own, so that no folder
// is trusted.
func untrusted(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
}

// A path that the list cannot hold as one line is not written.
func TestTrustRefusesALineBreak(t *testing.T) {
	untrusted(t)
	first, second := filepath.Join(t.TempDir(), "p"), t.TempDir() // the two lines of the path
	dir := first + "\n" + second
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Skip(err)
	}
	if err := trust.Add(opts, dir); err == nil {
		t.Fatal("a path with a line break was written")
	}
	if trust.IsTrusted(opts, dir) || trust.IsTrusted(opts, first) || trust.IsTrusted(opts, second) {
		t.Fatal("something was trusted")
	}
}

func TestTrustCoversTheFolderAndItsSubfolders(t *testing.T) {
	untrusted(t)
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	os.Mkdir(sub, 0o755)
	if trust.IsTrusted(opts, dir) {
		t.Fatal("trusted before it was trusted")
	}
	if err := trust.Add(opts, dir); err != nil {
		t.Fatal(err)
	}
	if !trust.IsTrusted(opts, dir) || !trust.IsTrusted(opts, sub) {
		t.Fatal("the folder or its subfolder is not trusted")
	}
	if trust.IsTrusted(opts, filepath.Dir(dir)) || trust.IsTrusted(opts, dir+"x") {
		t.Fatal("a folder outside is trusted")
	}
	// a nightly build keeps a list of its own
	if trust.IsTrusted(settings.Options{DirSuffix: "-nightly", Sections: nil, NoProject: false}, dir) {
		t.Fatal("the nightly build shares the list")
	}
}

// A folder whose name ends with a space is trusted as itself, not as the
// folder without the space.
func TestTrustKeepsSpacesInThePath(t *testing.T) {
	untrusted(t)
	parent := t.TempDir()
	dir := filepath.Join(parent, "p ")
	os.Mkdir(dir, 0o755)
	os.Mkdir(filepath.Join(parent, "p"), 0o755)
	if err := trust.Add(opts, dir); err != nil {
		t.Fatal(err)
	}
	if !trust.IsTrusted(opts, dir) || trust.IsTrusted(opts, filepath.Join(parent, "p")) {
		t.Fatal("the path did not keep its space")
	}
}

// A folder asks for trust when it has settings of the project, or anything in
// the settings of the commands the editor runs there (package extcmd).
func TestNeeded(t *testing.T) {
	untrusted(t)
	root := t.TempDir()
	if trust.Needed(root) {
		t.Error("an empty folder needs trust")
	}
	addProject(t, root)
	if !trust.Needed(root) {
		t.Error("the project's settings need no trust")
	}
	root = t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "filter.f.clean", "cat"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
	}
	if !trust.Needed(root) {
		t.Error("a repository with a filter needs no trust")
	}
}
