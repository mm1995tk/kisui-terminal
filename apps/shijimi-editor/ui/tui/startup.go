package tui

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"

// What cmd sets up around the editor after New: the IDE integration, the
// control socket and what kisui-terminal told it. Each one passes through to
// the core; App does not show the rest of the core.

// ShowPreview opens the Markdown preview of the file (shj --preview).
func (a *App) ShowPreview() { a.core.ShowPreview() }

// SetIDE hands the core the Claude Code IDE server it answers.
func (a *App) SetIDE(s *core.IDEServer) { a.core.IDE.SetServer(s) }

// Fail shows err on the status line.
func (a *App) Fail(err error) { a.core.Status.Fail(err) }

// Info shows the notice of key on the status line.
func (a *App) Info(key string, args ...any) { a.core.Status.Info(key, args...) }

// SetTreeHidden says the GUI shows the file tree, so this editor leaves its own out.
func (a *App) SetTreeHidden(on bool) { a.core.SetTreeHidden(on) }

// SetGUIExplorer is how the core asks the GUI to focus its file explorer.
func (a *App) SetGUIExplorer(f func() error) { a.core.GUI.SetFocusExplorer(f) }

// SetGUIChanges is how the core asks the GUI to focus its CHANGES list.
func (a *App) SetGUIChanges(f func() error) { a.core.GUI.SetFocusChanges(f) }

// SetChangesInGUI says the GUI shows the CHANGES of the diff mode against HEAD.
func (a *App) SetChangesInGUI(on bool) { a.core.GUI.SetChanges(on) }

// SetChangesPRInGUI says the GUI shows those against a pull request too.
func (a *App) SetChangesPRInGUI(on bool) { a.core.GUI.SetChangesPR(on) }
