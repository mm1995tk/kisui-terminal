package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"

// Quit ends the program, asking first when files have unsaved changes.
func (a *Core) Quit() []Effect {
	return a.leaveOrAsk("app.quitunsaved", "confirm.quit")
}

// AskQuit ends the program for something outside of the editor: the pane it is
// in is being closed. When files have unsaved changes, y and n answer whether to.
// Asking again leaves the question as it is: the person may not have seen it, so
// only an answer in the editor loses the changes.
func (a *Core) AskQuit() []Effect {
	return a.leaveOrAsk("app.closeask", "confirm.close")
}

// leaveOrAsk ends the program, asking question first when files have unsaved
// changes; discard says what y does.
func (a *Core) leaveOrAsk(question, discard string) []Effect {
	n := a.dirtyCount()
	if n == 0 {
		return a.leave()
	}
	yesNo := YesNo{Prompt: msg.T(question, n), Yes: msg.T(discard), No: msg.T("confirm.edit"), yes: a.leave, no: nothing}
	a.leaving = &yesNo
	return nil
}

// leave ends the program and its terminal, whatever is not saved.
func (a *Core) leave() []Effect {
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
