package shj

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/cli"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/cli/ctlclient"
)

// appName is the name under which kisui-terminal knows the editor as an App
// (package app).
const appName = "editor"

// runInPane shows the editor in the pane of kisui-terminal this shj runs in, in
// place of the terminal, and waits until it is closed: code is then what to exit
// with, and problem what to print for a failure. ok is false when the editor
// must run in the terminal, as it does everywhere else.
func runInPane(args []string) (code int, problem string, ok bool) {
	if !ownsPane(os.Getenv) || !foreground(os.Stdin) || !foreground(os.Stdout) {
		return 0, "", false
	}
	pane, ok := ctlclient.OpenApp(cli.Suffix(), appName, args)
	if !ok {
		return 0, "", false
	}
	restore := quietInput(os.Stdin)
	end, ok := pane.Wait()
	restore()
	if !ok {
		setLangFromConfig(".")
		return 1, cli.ErrText(core.MsgErr("cli.app.lost")), true
	}
	if end.Exit < 0 || end.Exit > 255 { // killed after kisui serve was replaced: the code is not known
		end.Exit = 1
	}
	return end.Exit, end.Error, true
}

// ownsPane is whether the terminal this process runs in is a pane of
// kisui-terminal itself, and not one that a multiplexer inside of it draws: the
// pane has the other terminals of the multiplexer in it too.
func ownsPane(getenv func(string) string) bool {
	for _, k := range []string{"TMUX", "STY", "ZELLIJ", "HERDR_ENV"} {
		if getenv(k) != "" {
			return false
		}
	}
	return true
}

// foreground is whether f is the terminal this process may read the keys of: not
// a pipe or a file, and the process is not in the background.
func foreground(f *os.File) bool {
	pgrp, err := unix.IoctlGetInt(int(f.Fd()), unix.TIOCGPGRP)
	return err == nil && pgrp == unix.Getpgrp()
}

// quietInput keeps the keys that still reach the hidden terminal from being
// echoed on its screen, until restore is called. restore also throws them away,
// so that the shell does not run them.
func quietInput(f *os.File) (restore func()) {
	fd := int(f.Fd())
	was, err := unix.IoctlGetTermios(fd, getTermios)
	if err != nil {
		return func() {}
	}
	quiet := *was
	quiet.Lflag &^= unix.ECHO
	_ = unix.IoctlSetTermios(fd, setTermiosFlush, &quiet)
	return func() { _ = unix.IoctlSetTermios(fd, setTermiosFlush, was) }
}

// exitAfterPane ends shj the way the editor in the pane ended.
func exitAfterPane(code int, problem string) {
	if problem != "" {
		fmt.Fprintln(os.Stderr, problem)
	}
	os.Exit(code)
}
