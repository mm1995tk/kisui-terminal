package trust

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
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
