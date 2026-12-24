package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"

// closeAsk is where the questions before losing unsaved changes stand: the
// next quit or close goes ahead when it was already asked once.
type closeAsk struct {
	quit    bool   // quitting was asked about
	tab     bool   // closing the tab was asked about
	refused bool   // quitting or closing was refused, with a message that names the keys that discard
	asked   bool   // tab or refused was set during this key
	outside *YesNo // the question of AskQuit, which is before every other one and takes the keys from everything
	window  bool   // the window asks (AskedInWindow)
	left    bool   // the person has answered, and the program is ending
}

// open reports whether the person is choosing between losing the unsaved changes
// and keeping them, or has chosen to end the program. Auto-save waits for it: what
// is about to be discarded must not reach the file in the meantime.
func (c closeAsk) open() bool {
	return c.quit || c.tab || c.refused || c.outside != nil || c.window || c.left
}

// keep ends the questions that only the next keys answer: the changes are kept.
func (c *closeAsk) keep() { c.tab, c.refused = false, false }

// refuse tells why nothing is closed, in a message that names the keys that discard.
func (a *Core) refuse(why error) {
	a.closing.refused, a.closing.asked = true, true
	a.Status.Fail(why)
}

// Quit ends the program, asking first when files have unsaved changes.
func (a *Core) Quit() []Effect {
	if d := a.dirtyCount(); d > 0 && !a.closing.quit {
		a.closing.quit = true
		a.Status.Msg, a.Status.Err = msg.T("app.quitunsaved", d), true
		return nil
	}
	return a.leave()
}

// AskQuit ends the program for something outside of the editor: the pane it is
// in is being closed. When files have unsaved changes, y and n answer whether to.
// Asking again leaves the question as it is: the person may not have seen it, so
// only an answer in the editor loses the changes.
func (a *Core) AskQuit() []Effect {
	a.closing.quit = false
	n := a.dirtyCount()
	if n == 0 {
		return a.leave()
	}
	question := YesNo{Prompt: msg.T("app.closeask", n), yes: a.leave, no: func() []Effect { return nil }}
	a.closing.outside = &question
	return nil
}

// AskedInWindow says whether the window is asking, by itself, about losing the
// unsaved changes: something larger than the pane (a tab of kisui-terminal) is
// being closed.
func (a *Core) AskedInWindow(on bool) { a.closing.window = on }

// quitChoices is what the keys of confirmKeys do for AskQuit.
func quitChoices() []msg.Msg {
	return []msg.Msg{msg.T("quit.choice.discard"), msg.T("quit.choice.keep")}
}

// leave ends the program and its terminal, whatever is not saved.
func (a *Core) leave() []Effect {
	a.port.TermClose()
	return a.exit()
}

// exit says the program may end (the Port's Exit).
func (a *Core) exit() []Effect {
	a.closing.left = true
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
