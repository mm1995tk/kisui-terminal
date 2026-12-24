package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"

// closeAsk is where the questions before losing unsaved changes stand: the
// next quit or close goes ahead when it was already asked once.
type closeAsk struct {
	quit  bool // quitting was asked about
	tab   bool // closing the tab was asked about
	asked bool // CloseTab asked the question during this key
}

// Quit ends the program, asking first when files have unsaved changes.
func (a *Core) Quit() []Effect {
	if d := a.dirtyCount(); d > 0 && !a.closing.quit {
		a.closing.quit = true
		a.Status.Msg, a.Status.Err = msg.T("app.quitunsaved", d), true
		return nil
	}
	a.port.TermClose()
	return a.exit()
}

// exit says the program may end (the Port's Exit).
func (a *Core) exit() []Effect {
	a.Agent.Marks.Flush() // a write of the marks file that has not run yet would be lost
	a.port.Exit()
	return nil
}

// Unsaved reports whether quitting would ask because of unsaved changes.
func (a *Core) Unsaved() bool { return a.dirtyCount() > 0 }

// dirtyCount is how many tabs have unsaved changes.
func (a *Core) dirtyCount() int {
	n := 0
	for _, t := range a.Tabs.All() {
		if t.dirty() {
			n++
		}
	}
	return n
}
