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
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/args"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/reach"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui"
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

// Run shows the folder or the file that argv names on in and out until the person
// closes it or in ends, and returns the exit code. What keeps it from starting,
// a mistake in the settings among others, is told on problems, and nothing on
// out. left is what the editor whose place this one takes handed on (Lines.Again),
// or nil.
func Run(argv []string, left []byte, in io.Reader, out, problems io.Writer, lines Lines) int {
	if len(argv) == 2 && argv[0] == FieldFlag {
		return runField(argv[1], in, out, problems, lines)
	}
	a, err := args.Parse(argv)
	if err != nil {
		cfg, _ := core.LoadConfig(".", config.ConfigOptions()) // for the language
		config.SetLangFrom(cfg)
		fmt.Fprintln(problems, i18n.ErrText(err))
		return 2
	}
	root := ""
	open := func(p core.Port) (*core.Core, error) {
		if a.Single {
			c, err := core.NewSingle(p, a.File, config.Build())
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
		file := a.File
		if left != nil {
			file = "" // what was open is in left
		}
		return core.New(p, dir, file, config.Build())
	}
	link := linkIn("", "")
	started := func(c *core.Core, send func(any)) func() {
		if a.Single { // as in a terminal, nothing reaches an editor of one file
			return func() {}
		}
		others := reach.Listen(reached{c: c}, root, send)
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
	host := gui.Host{Started: started, Focused: func() { link.take() }, Unsaved: lines.Unsaved, Again: lines.Again, Left: left, End: end}
	if err := gui.Serve(open, in, out, host); err != nil {
		fmt.Fprintln(problems, config.ErrText(err))
		return 1
	}
	return 0
}

// FieldFlag comes before a file name (such as "query.sql") in the arguments of an
// editor that is an input field of another App: it edits one text, which the window
// gives it, and the name only decides the syntax.
const FieldFlag = "--field"

// runField is Run for a field. It has nothing to lose and nothing to hand on: the
// window keeps its text.
func runField(name string, in io.Reader, out, problems io.Writer, lines Lines) int {
	open := func(p core.Port, h core.FieldHost) (*core.Core, error) {
		return core.NewField(p, h, name, config.Build())
	}
	end := make(chan os.Signal, 1)
	signal.Notify(end, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(end)
	started := func(*core.Core, func(any)) func() { return func() {} }
	host := gui.Host{Started: started, Focused: func() {}, Unsaved: lines.Unsaved, Again: nil, Left: nil, End: end}
	if err := gui.ServeField(open, in, out, host); err != nil {
		fmt.Fprintln(problems, config.ErrText(err))
		return 1
	}
	return 0
}

// reached is the core as reach.Listen has it.
type reached struct{ c *core.Core }

func (r reached) SetIDE(s *core.IDEServer) { r.c.IDE.SetServer(s) }
func (r reached) Fail(err error)           { r.c.Status.Fail(err) }
