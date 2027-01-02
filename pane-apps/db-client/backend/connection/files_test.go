package connection_test

import (
	"os"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/settings"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// userDir makes an empty configuration directory of kisui for the test and
// returns its path.
func userDir(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir, _ := settings.UserDir("")
	os.MkdirAll(dir, 0o755)
	return dir
}

// says reports whether the reason of p is want.
func says(p settings.Problem, want dict.Sentence) bool {
	d := dict.New(dict.En)
	return p.Reason(d) == want(d)
}
