// Package app is the App of terminals as kisui-terminal takes it in: what runs
// the programs of the panes in "kisui serve".
//
// It is for cmd/kisui, the one program of kisui-terminal that knows its Apps,
// to import.
package app

import (
	"github.com/mm1995tk/kisui-terminal/apps/terminal/core/backend"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// Terminal is the part that runs in "kisui serve": the PTYs, their output and
// the state of their screens.
func Terminal() *apphost.TerminalSpec {
	spec := backend.Spec()
	return &spec
}
