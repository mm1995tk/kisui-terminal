package tui

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"

// What launch.Listen, which Run calls, needs of the editor (launch.ListeningEditor): the
// IDE integration and the control socket. Each one passes through to the core.

// SetIDE hands the core the Claude Code IDE server it answers.
func (a *App) SetIDE(s *core.IDEServer) { a.core.SetIDE(s) }

// Fail shows err on the status line.
func (a *App) Fail(err error) { a.core.StatusLine().Fail(err) }
