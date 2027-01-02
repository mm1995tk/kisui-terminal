package formatter_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/formatter"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
)

// The text goes in and comes out, in the folder, with the name of the file in
// the arguments.
func TestRun(t *testing.T) {
	root := t.TempDir()
	f := settings.Formatter{Command: "sh", Args: []string{"-c", `pwd; echo "$1"; cat`, "sh", "<%{buffer_name}>"}}
	got, err := formatter.Run(&f, root, "sub/a.txt", "one\n")
	if want := root + "\n<sub/a.txt>\none\n"; err != nil || got != want {
		t.Errorf("got %q (%v), want %q", got, err, want)
	}
}

// A command that fails gives the first line it wrote to its standard error, or
// how it failed, and none of its output.
func TestRunFails(t *testing.T) {
	for _, c := range []struct{ script, want string }{
		{script: "echo garbage; echo >&2; echo ' boom' >&2; echo more >&2; exit 3", want: "boom"},
		{script: "echo garbage; exit 3", want: "exit status 3"},
	} {
		f := settings.Formatter{Command: "sh", Args: []string{"-c", c.script}}
		got, err := formatter.Run(&f, t.TempDir(), "a.txt", "one\n")
		if got != "" || err == nil || err.Error() != c.want {
			t.Errorf("%s: %q, %v; want the error %q", c.script, got, err, c.want)
		}
	}
}
