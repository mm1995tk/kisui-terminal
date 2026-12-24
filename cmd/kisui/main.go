// Command kisui is the server of kisui-terminal. Its commands are in ui/cli.
package main

import (
	"io"
	"os"

	editor "github.com/mm1995tk/kisui-terminal/apps/editor/app"
	"github.com/mm1995tk/kisui-terminal/core/server"
	"github.com/mm1995tk/kisui-terminal/ui/cli"
)

// apps are the apps that run in a pane, by the name in the window. This is the
// only place of kisui that knows them: an app is one entry here, with the Run
// of its package apps/<name>/app, and one component in the window.
var apps = cli.Apps{
	"editor": func(args []string, in io.Reader, out io.Writer) int {
		return editor.Run(args, in, out, os.Stderr, server.AppUnsavedLine)
	},
}

func main() {
	cli.Main(apps)
}
