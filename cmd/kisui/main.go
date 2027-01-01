// Command kisui is the server of kisui-terminal. Its commands are in cli.
package main

import (
	"io"
	"os"

	db "github.com/mm1995tk/kisui-terminal/apps/db-client/backend"
	dbcli "github.com/mm1995tk/kisui-terminal/apps/db-client/cli"
	editor "github.com/mm1995tk/kisui-terminal/apps/editor/gui/backend"
	media "github.com/mm1995tk/kisui-terminal/apps/media-viewer/backend"
	terminal "github.com/mm1995tk/kisui-terminal/apps/terminal/backend"
	"github.com/mm1995tk/kisui-terminal/cli"
	"github.com/mm1995tk/kisui-terminal/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// apps are the Apps of kisui, by the name in the window. This is the only place
// of kisui that knows them: an App is one entry here, with what its packages
// give (backend: what runs in "kisui serve", or the editor itself; cli: its
// commands), and one component in the window.
var apps = cli.Apps{
	"db": {
		Run:      nil,
		Backend:  new(db.Spec()),
		Terminal: nil,
		Commands: []subcommand.Command{dbcli.Command},
	},
	"editor": {
		Run: func(args []string, left []byte, in io.Reader, out io.Writer) int {
			return editor.Run(args, left, in, out, os.Stderr, editor.Lines{Unsaved: apphost.AppUnsavedLine, Again: apphost.AppAgainLine})
		},
		Backend:  nil,
		Terminal: nil,
		Commands: nil,
	},
	"media": {
		Run:      nil,
		Backend:  new(media.Spec()),
		Terminal: nil,
		Commands: nil,
	},
	"terminal": {
		Run:      nil,
		Backend:  nil,
		Terminal: new(terminal.Spec()),
		Commands: nil,
	},
}

func main() {
	cli.Main(apps)
}
