package tui

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"

// What listeners.Start, which Run calls, needs of the editor (listeners.Editor): the
// IDE integration and the control socket. Each one passes through to the core.

// SetIDE hands the core the Claude Code IDE server it answers.
func (a *App) SetIDE(s *core.IDEServer) { a.core.SetIDE(s) }

// Fail shows err on the status line.
func (a *App) Fail(err error) { a.core.Fail(err) }

// Info shows the notice of key on the status line.
func (a *App) Info(key string, args ...any) { a.core.Info(key, args...) }
