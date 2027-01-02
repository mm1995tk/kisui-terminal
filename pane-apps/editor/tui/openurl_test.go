package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// opener stands in for the command that opens a URL in the browser of this machine
// (xdg-open, open).
type opener struct {
	t   *testing.T
	dir string
}

// newOpener puts an opener that opens everything on the PATH, on a machine that nobody
// uses over SSH.
func newOpener(t *testing.T) opener {
	t.Helper()
	o := opener{t: t, dir: t.TempDir()}
	for _, name := range []string{"xdg-open", "open"} {
		o.write(name, "#!/bin/sh\ncd "+o.dir+"\necho \"$1\" >opened\nif [ -e failure ]; then cat failure >&2; exit 1; fi\n")
	}
	t.Setenv("PATH", o.dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SSH_CONNECTION", "")
	t.Setenv("SSH_TTY", "")
	return o
}

func (o opener) write(name, text string) {
	o.t.Helper()
	if err := os.WriteFile(filepath.Join(o.dir, name), []byte(text), 0o755); err != nil {
		o.t.Fatal(err)
	}
}

// fail makes it open nothing from now on, for the reason why.
func (o opener) fail(why string) { o.write("failure", why) }

// opened is the URL it was given last, "" for none since forget.
func (o opener) opened() string {
	b, _ := os.ReadFile(filepath.Join(o.dir, "opened"))
	return strings.TrimSpace(string(b))
}

func (o opener) forget() { os.Remove(filepath.Join(o.dir, "opened")) }

func TestOpenURLRunsOpener(t *testing.T) {
	a, o := newTestApp(t, "x\n"), newOpener(t)
	a.OpenURL(core.URLToOpen{URL: "https://a.example", CopyIfNot: false})
	drive(a, a.settle())
	if o.opened() != "https://a.example" || inside(a).Status.Bad() {
		t.Fatalf("opened %q err %v", o.opened(), inside(a).Status.Bad())
	}
}

func TestOpenURLOpenerFailureShown(t *testing.T) {
	a, o := newTestApp(t, "x\n"), newOpener(t)
	o.fail("no browser")
	a.OpenURL(core.URLToOpen{URL: "https://a.example", CopyIfNot: false})
	drive(a, a.settle())
	if !inside(a).Status.Bad() || !strings.Contains(a.statusRow(), "no browser") {
		t.Fatalf("opener failure must be shown as error, msg %q", inside(a).Status.Msg())
	}
}

// Over SSH the TUI does not run the opener: the browser would not appear on the
// user's screen.
func TestOpenURLOverSSHNotOpened(t *testing.T) {
	a, o := newTestApp(t, "x\n"), newOpener(t)
	t.Setenv("SSH_CONNECTION", "1")
	a.OpenURL(core.URLToOpen{URL: "https://a.example", CopyIfNot: false})
	drive(a, a.settle())
	if o.opened() != "" || !inside(a).Status.Bad() {
		t.Fatalf("opened %q; expected an error, msg %q", o.opened(), inside(a).Status.Msg())
	}
}
