package tui

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

// runLater runs what the app queued (the result of Port.OpenURL) and feeds the
// messages back into the app.
func runLater(a *App) {
	cmds := a.later
	a.later = nil
	for _, c := range cmds {
		runCmd(a, c)
	}
}

func TestOpenURLRunsOpener(t *testing.T) {
	a := newTestApp(t, "x\n")
	oldSSH := isRemoteSession
	isRemoteSession = func() bool { return false }
	defer func() { isRemoteSession = oldSSH }()
	var opened string
	old := openExternal
	openExternal = func(u string) error { opened = u; return nil }
	defer func() { openExternal = old }()

	a.OpenURL(core.URLToOpen{URL: "https://a.example", CopyIfNot: false})
	runLater(a)
	if opened != "https://a.example" || inside(a).Status.Bad() {
		t.Fatalf("opened %q err %v", opened, inside(a).Status.Bad())
	}
}

func TestOpenURLOpenerFailureShown(t *testing.T) {
	a := newTestApp(t, "x\n")
	oldSSH := isRemoteSession
	isRemoteSession = func() bool { return false }
	defer func() { isRemoteSession = oldSSH }()
	old := openExternal
	openExternal = func(string) error { return errors.New("xdg-open が失敗しました") }
	defer func() { openExternal = old }()

	a.OpenURL(core.URLToOpen{URL: "https://a.example", CopyIfNot: false})
	runLater(a)
	if !inside(a).Status.Bad() {
		t.Fatalf("opener failure must be shown as error, msg %q", inside(a).Status.Msg())
	}
}

// Over SSH the TUI does not run the opener: the browser would not appear on the
// user's screen.
func TestOpenURLOverSSHNotOpened(t *testing.T) {
	a := newTestApp(t, "x\n")
	oldOpen, oldSSH := openExternal, isRemoteSession
	defer func() { openExternal, isRemoteSession = oldOpen, oldSSH }()
	openExternal = func(u string) error { t.Fatalf("opened %q over SSH", u); return nil }
	isRemoteSession = func() bool { return true }

	a.OpenURL(core.URLToOpen{URL: "https://a.example", CopyIfNot: false})
	runLater(a)
	if !inside(a).Status.Bad() {
		t.Fatalf("expected an error, msg %q", inside(a).Status.Msg())
	}
}

// runCmd executes cmd and feeds its message back into the app.
func runCmd(a *App, cmd tea.Cmd) {
	if cmd != nil {
		a.Update(cmd())
	}
}
