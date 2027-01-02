// Package cli is what the shj command does, once its arguments and its environment are
// read (cmd/shj): which UI an editor starts in, and the sentences of the command. The
// subcommands that ask a running editor are in ctlclient.
package cli

import (
	"fmt"
	"os"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/launch"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/start"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui"
)

// The environment variables that the command reads.
const (
	EnvSocket         = core.EnvSocket
	EnvGUIPrimary     = core.EnvGUIPrimary
	EnvGUIWorkspace   = core.EnvGUIWorkspace
	EnvHerdrWorkspace = core.EnvHerdrWorkspace
	EnvHerdrPane      = core.EnvHerdrPane
)

// Run shows s in the pane of kisui-terminal this process is a program of, in place of
// the terminal, and otherwise in the terminal. It returns the exit code. pane is nil
// when there is no such pane.
func Run(s start.Start, pane *Pane) int {
	if pane != nil {
		if code, problem, ok := runInPane(*pane); ok {
			if problem != "" {
				fmt.Fprintln(os.Stderr, problem)
			}
			return code
		}
	}
	return RunInTerminal(s)
}

// RunInTerminal shows s in the terminal of this process and returns the exit code.
func RunInTerminal(s start.Start) int {
	o := tui.Options{Dir: ".", File: "", Single: false, Preview: false, Build: launch.Build()}
	switch s := s.(type) {
	case start.Folder:
		o.Dir = s.Dir
	case start.File:
		o.File, o.Single, o.Preview = s.Path, true, s.Preview
	}
	if err := tui.Run(o); err != nil {
		fmt.Fprintln(os.Stderr, launch.ErrText(err)) // a mistake in a configuration file is listed with every file, line and reason
		return 1
	}
	return 0
}

// Version is the version as --version prints it.
func Version() string { return launch.Version() }

// Text is the sentences of the command in the language of the settings, which it
// selects for the errors too. It is for what needs nothing else from the settings. A
// mistake in the files is not reported here: the commands that run the editor report
// it, and the others work without settings.
func Text() dict.Dict {
	cfg, _ := core.LoadConfig(".", launch.ConfigOptions())
	launch.SetLangFrom(cfg)
	return dict.Current()
}
