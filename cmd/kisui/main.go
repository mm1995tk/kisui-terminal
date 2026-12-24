// Command kisui is the server of kisui-terminal. Its commands are in ui/cli.
package main

import "github.com/mm1995tk/kisui-terminal/ui/cli"

// apps are the apps that run in a pane, by the name in the window. This is the
// only place of kisui that knows them: an app is one entry here, with the Run
// of its package apps/<name>/app, and one component in the window.
var apps = cli.Apps{}

func main() {
	cli.Main(apps)
}
