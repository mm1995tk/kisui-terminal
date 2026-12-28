package cli

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sys/unix"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/buildinfo"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/cli/ctlclient"
)

// appName is the name under which kisui-terminal knows the editor as an App
// (package backend).
const appName = "editor"

// runInPane shows the editor in the pane of kisui-terminal this shj runs in, in
// place of the terminal, and waits until it is closed: code is then what to exit
// with, and problem what to print for a failure. ok is false when the editor
// must run in the terminal, as it does everywhere else.
func runInPane(args []string) (code int, problem string, ok bool) {
	if !ownsPane(os.Getenv) || !foreground(os.Stdin) || !foreground(os.Stdout) {
		return 0, "", false
	}
	pane, ok := ctlclient.OpenApp(buildinfo.Suffix(), appName, args)
	if !ok {
		return 0, "", false
	}
	end, killed, ok := waitQuietly(os.Stdin, pane.Wait)
	if killed != 0 { // ending shj cuts the connection, which ends the App
		return 128 + int(killed), "", true
	}
	if !ok {
		setLangFromConfig(".")
		return 1, i18n.ErrText(core.MsgErr("cli.app.lost")), true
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

// waitQuietly runs wait while the terminal tty is quiet (quietInput). A signal
// that would end this process ends the waiting instead, so that the terminal is
// put back first: killed is that signal.
func waitQuietly(tty *os.File, wait func() (core.AppResult, bool)) (end core.AppResult, killed syscall.Signal, ok bool) {
	sigs := make(chan os.Signal, 8)
	signal.Notify(sigs, syscall.SIGCONT)
	for _, s := range []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
		if !signal.Ignored(s) { // Notify would undo what the parent ignores (trap '' INT)
			signal.Notify(sigs, s)
		}
	}
	defer signal.Stop(sigs)
	quieten, restore := quietInput(tty)
	defer restore()
	quieten()

	done := make(chan struct{})
	var got core.AppResult
	var told bool
	go func() {
		got, told = wait()
		close(done)
	}()
	for {
		select {
		case <-done:
			return got, 0, told
		case s := <-sigs:
			if s != syscall.SIGCONT {
				return core.AppResult{Exit: 0, Error: ""}, s.(syscall.Signal), false
			}
			quieten() // the shell put the terminal back while this process was stopped
		}
	}
}

// quietInput is for the time the terminal f is hidden. quieten keeps the keys
// that still reach it from being echoed on its screen, and Ctrl+Z from stopping
// this process: the shell would come back behind the App, and some shells
// (dash) leave the echo off. restore puts the terminal back as it was. Both
// throw away the keys that were not read, so that the shell does not run them,
// and do nothing in the background, where the terminal belongs to the shell.
func quietInput(f *os.File) (quieten, restore func()) {
	fd := int(f.Fd())
	was, err := unix.IoctlGetTermios(fd, getTermios)
	if err != nil {
		return func() {}, func() {}
	}
	quiet := *was
	quiet.Lflag &^= unix.ECHO
	quiet.Cc[unix.VSUSP] = noKey
	set := func(t *unix.Termios) {
		if foreground(f) {
			_ = unix.IoctlSetTermios(fd, setTermiosFlush, t)
		}
	}
	return func() { set(&quiet) }, func() { set(was) }
}

// exitAfterPane ends shj the way the editor in the pane ended.
func exitAfterPane(code int, problem string) {
	if problem != "" {
		fmt.Fprintln(os.Stderr, problem)
	}
	os.Exit(code)
}
