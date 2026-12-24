// Package app is the editor as an App of kisui-terminal: the process that runs in
// a pane of its window. It is started with the arguments of shj, and talks to the
// window on its standard input and output (package gui).
//
// It is for the one program of kisui-terminal that knows its Apps to import; nothing
// in the editor knows kisui-terminal.
package app

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/start"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/cli"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui"
)

// EnvWorkspace is the variable in which the terminal's server names the
// workspace of the pane.
const EnvWorkspace = "KISUI_WORKSPACE"

// Run shows the folder or the file that args name on in and out until the person
// closes it or in ends, and returns the exit code. What keeps it from starting,
// a mistake in the settings among others, is told on problems, and nothing on
// out. unsaved is the line of out that says whether there are changes that
// closing the pane would lose.
func Run(args []string, in io.Reader, out, problems io.Writer, unsaved func(on bool) []byte) int {
	a, err := start.Parse(args)
	if err != nil {
		cfg, _ := core.LoadConfig(".", start.ConfigOptions()) // for the language
		cli.SetLangFrom(cfg)
		fmt.Fprintln(problems, cli.ErrText(err))
		return 2
	}
	root := ""
	open := func(p core.Port) (*core.Core, error) {
		if a.Single {
			c, err := core.NewSingle(p, a.File, start.Build())
			if err == nil && a.Preview {
				c.ShowPreview()
			}
			return c, err
		}
		dir, err := filepath.Abs(a.Dir)
		if err != nil {
			return nil, err
		}
		root = dir
		return core.New(p, dir, a.File, start.Build())
	}
	link := linkIn("", "")
	started := func(c *core.Core, send func(any)) func() {
		if a.Single { // as in a terminal, nothing reaches an editor of one file
			return func() {}
		}
		reach := start.Listen(reached{c: c}, root, send)
		link = linkIn(os.Getenv(EnvWorkspace), reach.Socket)
		link.take()
		stop := link.keep()
		return func() {
			stop()
			link.drop()
			reach.Close()
		}
	}
	end := make(chan os.Signal, 1)
	signal.Notify(end, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(end)
	host := gui.Host{Started: started, Focused: func() { link.take() }, Unsaved: unsaved, End: end}
	if err := gui.Serve(open, in, out, host); err != nil {
		fmt.Fprintln(problems, start.ErrText(err))
		return 1
	}
	return 0
}

// reached is the core as start.Listen has it.
type reached struct{ c *core.Core }

func (r reached) SetIDE(s *core.IDEServer) { r.c.IDE.SetServer(s) }
func (r reached) Fail(err error)           { r.c.Status.Fail(err) }
