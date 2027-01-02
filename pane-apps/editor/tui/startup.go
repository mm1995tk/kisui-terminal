package tui

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"

// listened is the editor as launch.Listen, which Run calls, needs it
// (launch.ListeningEditor): the IDE integration and the control socket.
type listened struct{ *core.State }

// Fail shows err on the status line.
func (l listened) Fail(err error) { l.StatusLine().Fail(err) }
