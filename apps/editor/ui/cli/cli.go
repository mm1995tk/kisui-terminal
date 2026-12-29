// Package cli is the shj command: its arguments, and which UI they start. The
// subcommands that ask a running editor are in ctlclient.
// The entries, cmd/shj and cmd/shijimi of the repository, only call Main.
package cli

import (
	"fmt"
	"os"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/args"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/cli/ctlclient"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui"
)

// Main runs shijimi with the command-line arguments in os.Args.
func Main() {
	dir, file := ".", ""
	single, preview, inTerminal := false, false, false
	if len(os.Args) > 1 {
		arg := os.Args[1]
		if arg == "-v" || arg == "--version" {
			printVersion()
			return
		}
		if arg == "-h" || arg == "--help" {
			setLangFromConfig(dir)
			printHelp()
			return
		}
		if ctlclient.IsSubcommand(arg) {
			setLangFromConfig(dir)
			os.Exit(ctlclient.Run(os.Args[1:],
				func(s string) { fmt.Println(s) },
				func(s string) { fmt.Fprintln(os.Stderr, s) }))
		}
		sa, err := args.Parse(os.Args[1:])
		if err != nil {
			setLangFromConfig(dir)
			fmt.Fprintln(os.Stderr, dict.ErrText(err))
			os.Exit(2)
		}
		dir, file, single, preview, inTerminal = sa.Dir, sa.File, sa.Single, sa.Preview, sa.TUI
	}
	if !inTerminal {
		// In a pane of kisui-terminal, its window draws the editor instead.
		if code, problem, ok := runInPane(os.Args[1:]); ok {
			exitAfterPane(code, problem)
		}
	}
	if err := tui.Run(tui.Options{Dir: dir, File: file, Single: single, Preview: preview, Build: config.Build()}); err != nil {
		fmt.Fprintln(os.Stderr, config.ErrText(err)) // a mistake in a configuration file is listed with every file, line and reason
		os.Exit(1)
	}
}

// setLangFromConfig sets the UI language from dir's settings, for the commands
// that need nothing else from them. A mistake in the files is not reported
// here: the commands that run the editor report it, and the others work
// without settings.
func setLangFromConfig(dir string) {
	cfg, _ := core.LoadConfig(dir, config.ConfigOptions())
	config.SetLangFrom(cfg)
}
