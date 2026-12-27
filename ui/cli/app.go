package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/mm1995tk/kisui-terminal/core/server"
	"github.com/mm1995tk/kisui-terminal/dict"
)

// App is a program that runs in a pane without a terminal: it reads messages
// from in and writes messages to out, one JSON value a line, which "kisui serve"
// passes on between it and the window (docs/design/gui-protocol.md). args is
// the path it opens. When in ends, the pane is closed or "kisui serve" is gone,
// and the app returns soon. It returns the exit code; 0 closes the pane, unless
// the app asked to be started again (server.AppAgainLine): left is what the one
// before it handed on by that, nil when there was none.
type App = func(args []string, left []byte, in io.Reader, out io.Writer) int

// Apps are the apps of this kisui, by name.
type Apps map[string]App

// installed is what Main was given.
var installed Apps

// runApp is "kisui app [--resume] <name> <path>", which "kisui serve" starts for
// a pane of kind "app". It is not in the help: it is not for people.
func runApp(args []string) int {
	resumes := args[0] == server.AppResumeFlag && len(args) > 1
	if resumes {
		args = args[1:]
	}
	name, args := args[0], args[1:]
	app, ok := installed[name]
	if !ok {
		fmt.Fprintln(os.Stderr, dict.Current().AppUnknown(name))
		return 1
	}
	// Without this, writing after "kisui serve" has crashed would kill the
	// process before the app can save anything.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	null, err := os.Open(os.DevNull)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer null.Close()
	// Only the app itself talks to "kisui serve": what else prints goes to
	// stderr, and a child process given os.Stdin does not hold the connection.
	in, out := bufio.NewReader(os.Stdin), os.Stdout
	os.Stdin, os.Stdout = null, os.Stderr
	var left []byte
	if resumes {
		left, _ = in.ReadBytes('\n') // when it ends here, the app sees the end too
	}
	code := app(args, left, in, out)
	_, _ = io.WriteString(out, server.AppExitLine(code))
	return code
}
