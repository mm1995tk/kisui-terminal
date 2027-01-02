// Command shj runs shijimi, a VS Code–style IDE for the terminal. Here are its
// arguments and what it reads of the environment; what it then does is in
// pane-apps/editor/cli.
package main

import (
	"fmt"
	"os"

	"github.com/mm1995tk/kisui-terminal/cmd/internal/shjargs"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli"
)

func main() { os.Exit(run(os.Args[1:])) }

// run does what argv asks for and returns the exit code.
func run(argv []string) int {
	if len(argv) > 0 {
		switch argv[0] {
		case "-v", "--version":
			fmt.Println("shijimi " + cli.Version())
			return 0
		case "-h", "--help":
			fmt.Println(help())
			return 0
		}
		// Matched before file paths; write "./diff" to open a file with the same name.
		if c, ok := subcommands[argv[0]]; ok {
			return c.run(argv[1:])
		}
	}
	a, err := shjargs.Parse(argv)
	if err != nil {
		cli.Text() // for the language of err
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if a.TUI {
		return cli.RunInTerminal(a.Start)
	}
	return cli.Run(a.Start, paneFrom(os.Getenv, os.Environ, argv))
}
