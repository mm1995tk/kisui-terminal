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
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/start"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/cli"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui"
)

// Run shows the folder or the file that args name on in and out until the person
// closes it or in ends, and returns the exit code. What keeps it from starting,
// a mistake in the settings among others, is told on problems, and nothing on
// out.
func Run(args []string, in io.Reader, out, problems io.Writer) int {
	a, err := start.Parse(args)
	if err != nil {
		cfg, _ := core.LoadConfig(".", start.ConfigOptions()) // for the language
		cli.SetLangFrom(cfg)
		fmt.Fprintln(problems, cli.ErrText(err))
		return 2
	}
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
		// The IDE integration and the control socket, which package shj starts for
		// the editor of a terminal, are not here yet: this is their place.
		return core.New(p, dir, a.File, start.Build())
	}
	if err := gui.Serve(open, in, out); err != nil {
		fmt.Fprintln(problems, start.ErrText(err))
		return 1
	}
	return 0
}
