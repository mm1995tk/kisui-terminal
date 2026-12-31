// Command kisui is the server of kisui-terminal. Its commands are in ui/cli.
package main

import (
	"io"
	"os"

	db "github.com/mm1995tk/kisui-terminal/apps/db/app"
	editor "github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/backend"
	media "github.com/mm1995tk/kisui-terminal/apps/media/app"
	terminal "github.com/mm1995tk/kisui-terminal/apps/terminal/app"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/ui/cli"
)

// apps are the Apps of kisui, by the name in the window. This is the only place
// of kisui that knows them: an App is one entry here, with what its package
// apps/<name>/app (of the editor, apps/editor/ui/gui/backend) gives, and one
// component in the window.
var apps = cli.Apps{
	"db": {
		Run:      nil,
		Backend:  db.Backend(),
		Terminal: nil,
		Commands: db.Commands(),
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
		Backend:  media.Backend(),
		Terminal: nil,
		Commands: nil,
	},
	"terminal": {
		Run:      nil,
		Backend:  nil,
		Terminal: terminal.Terminal(),
		Commands: nil,
	},
}

func main() {
	cli.Main(apps)
}
