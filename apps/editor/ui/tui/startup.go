package tui

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"

// What cmd sets up around the editor after New: the IDE integration, and the
// control socket. Each one passes through to
// the core; App does not show the rest of the core.

// ShowPreview opens the Markdown preview of the file (shj --preview).
func (a *App) ShowPreview() { a.core.ShowPreview() }

// SetIDE hands the core the Claude Code IDE server it answers.
func (a *App) SetIDE(s *core.IDEServer) { a.core.IDE.SetServer(s) }

// Fail shows err on the status line.
func (a *App) Fail(err error) { a.core.Status.Fail(err) }

// Info shows the notice of key on the status line.
func (a *App) Info(key string, args ...any) { a.core.Status.Info(key, args...) }
