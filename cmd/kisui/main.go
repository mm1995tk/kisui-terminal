// Command kisui is the server of kisui-terminal. Its commands are in cli.
package main

import (
	"io"
	"os"

	"github.com/mm1995tk/kisui-terminal/app/cli"
	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/cmd/internal/shjargs"
	db "github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend"
	dbcli "github.com/mm1995tk/kisui-terminal/pane-apps/db-client/cli"
	editor "github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend"
	media "github.com/mm1995tk/kisui-terminal/pane-apps/media-viewer/backend"
	terminal "github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend"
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
		Run:      runEditor,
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

// runEditor is the editor in a pane (cli.Program).
func runEditor(args []string, left []byte, in io.Reader, out io.Writer) int {
	lines := editor.Lines{Unsaved: apphost.AppUnsavedLine, Again: apphost.AppAgainLine}
	if name, ok := shjargs.Field(args); ok {
		return editor.RunField(name, in, out, os.Stderr, lines)
	}
	a, err := shjargs.Parse(args)
	if err != nil {
		return editor.Refuse(err, os.Stderr)
	}
	return editor.Run(a.Start, left, in, out, os.Stderr, lines)
}

func main() {
	cli.Main(apps)
}
