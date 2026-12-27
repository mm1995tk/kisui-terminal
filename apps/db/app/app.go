// Package app is the database App as kisui-terminal takes it in: what
// "kisui serve" does for it, and "kisui db".
//
// It is for cmd/kisui, the one program of kisui-terminal that knows its Apps,
// to import.
package app

import (
	"github.com/mm1995tk/kisui-terminal/apps/db/core/backend"
	"github.com/mm1995tk/kisui-terminal/apps/db/ui/cli"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/ui/cli/subcommand"
)

// Backend is the part that runs in "kisui serve": the connections, the
// passwords, the statements and their history.
func Backend() *apphost.Spec {
	spec := backend.Spec(backend.Options{Connections: nil, Passwords: nil, HistoryDir: ""})
	return &spec
}

// Commands are the commands of the App.
func Commands() []subcommand.Command { return []subcommand.Command{cli.Command} }
