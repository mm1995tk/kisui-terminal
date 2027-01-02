package backend

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/launch"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/start"
)

// EnvWorkspace is the variable in which the terminal's server names the
// workspace of the pane.
const EnvWorkspace = "KISUI_WORKSPACE"

// Lines are the lines, with their line ends, that an App writes on out for the
// terminal's server and not for the window.
type Lines struct {
	// Unsaved says whether there are changes that closing the pane would lose.
	Unsaved func(on bool) []byte
	// Again asks to start the App again, in the version that is installed by then,
	// once it has ended, and to hand left to it.
	Again func(left []byte) []byte
}

// Refuse tells on problems why the arguments of an editor cannot be read, and returns
// the exit code.
func Refuse(err error, problems io.Writer) int {
	cfg, _ := core.LoadConfig(".", launch.ConfigOptions()) // for the language
	launch.SetLangFrom(cfg)
	fmt.Fprintln(problems, err)
	return 2
}

// Run shows what on in and out until the person closes it or in ends, and returns the
// exit code. What keeps it from starting, a mistake in the settings among others, is
// told on problems, and nothing on out. left is what the editor whose place this one
// takes handed on (Lines.Again), or nil.
func Run(what start.Start, left []byte, in io.Reader, out, problems io.Writer, lines Lines) int {
	root := "" // of an editor of a folder
	open := func(p core.Port) (*core.State, error) {
		switch what := what.(type) {
		case start.File:
			c, err := core.NewSingle(p, what.Path, launch.Build())
			if err == nil && what.Preview {
				c.Preview().Show()
			}
			return c, err
		case start.Folder:
			dir, err := filepath.Abs(what.Dir)
			if err != nil {
				return nil, err
			}
			root = dir
			return core.New(p, dir, "", launch.Build()) // what was open is in left
		}
		panic("backend: nothing to open")
	}
	link := linkIn("", "")
	started := func(c *core.State, send func(any)) func() {
		if root == "" { // as in a terminal, nothing reaches an editor of one file
			return func() {}
		}
		others := launch.Listen(forListeners{c: c}, root, send)
		link = linkIn(os.Getenv(EnvWorkspace), others.Socket)
		link.take()
		stop := link.keep()
		return func() {
			stop()
			link.drop()
			others.Close()
		}
	}
	end := make(chan os.Signal, 1)
	signal.Notify(end, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(end)
	host := Host{Started: started, Focused: func() { link.take() }, Unsaved: lines.Unsaved, Again: lines.Again, Left: left, End: end}
	if err := Serve(open, in, out, host); err != nil {
		fmt.Fprintln(problems, launch.ErrText(err))
		return 1
	}
	return 0
}

// RunField is Run for an editor that is an input field of another App: it edits one
// text, which the window gives it, and the name (such as "query.sql") only decides the
// syntax. It has nothing to lose and nothing to hand on: the window keeps its text.
func RunField(name string, in io.Reader, out, problems io.Writer, lines Lines) int {
	open := func(p core.Port, h core.FieldHost) (*core.State, error) {
		return core.NewField(p, h, name, launch.Build())
	}
	end := make(chan os.Signal, 1)
	signal.Notify(end, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(end)
	started := func(*core.State, func(any)) func() { return func() {} }
	host := Host{Started: started, Focused: func() {}, Unsaved: lines.Unsaved, Again: nil, Left: nil, End: end}
	if err := ServeField(open, in, out, host); err != nil {
		fmt.Fprintln(problems, launch.ErrText(err))
		return 1
	}
	return 0
}

// forListeners is the core as launch.Listen has it.
type forListeners struct{ c *core.State }

func (f forListeners) SetIDE(s *core.IDEServer) { f.c.SetIDE(s) }
func (f forListeners) Fail(err error)           { f.c.StatusLine().Fail(err) }
