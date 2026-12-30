package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// refuse tells why nothing is closed: why names the keys that discard the
// files with unsaved changes.
func (a *State) refuse(why msg.Msg) {
	a.ask.Refuse(why)
	a.status.Fail(msg.ErrOf(why))
}

// Quit ends the program, asking first when files have unsaved changes.
func (a *State) Quit() []Effect {
	return a.leaveOrAsk(dict.Dict.QuitUnsaved, dict.Dict.ConfirmQuit)
}

// AskQuit ends the program for something outside of the editor: the pane it is
// in is being closed. When files have unsaved changes, y and n answer whether to.
// Asking again leaves the question as it is: the person may not have seen it, so
// only an answer in the editor loses the changes.
func (a *State) AskQuit() []Effect {
	return a.leaveOrAsk(dict.Dict.CloseAsk, dict.Dict.ConfirmClose)
}

// leaveOrAsk ends the program, asking question first when files have unsaved
// changes; discard says what y does.
func (a *State) leaveOrAsk(question func(d dict.Dict, n int) string, discard dict.Sentence) []Effect {
	n := a.dirtyCount()
	if n == 0 {
		return a.leave()
	}
	a.ask.OpenLeaving(Question{Prompt: msg.T1(question, n), Yes: msg.T(discard), No: msg.T(dict.Dict.ConfirmEdit), OnYes: a.leave, OnNo: nothing, Discards: true})
	return nil
}

// AskedInWindow says whether the window is asking, by itself, about losing the
// unsaved changes: something larger than the pane (a tab of kisui-terminal) is
// being closed.
func (a *State) AskedInWindow(on bool) { a.ask.InWindow(on) }

// leave ends the program and its terminal, whatever is not saved.
func (a *State) leave() []Effect {
	a.out.ui.TermClose()
	return a.exit()
}

// exit says the program may end (the Port's Exit).
func (a *State) exit() []Effect {
	a.ask.Leave()
	a.agent.Marks().Flush() // a write of the marks file that has not run yet would be lost
	a.out.ui.Exit()
	return nil
}

// Unsaved reports whether quitting would ask because of unsaved changes.
func (a *State) Unsaved() bool { return a.dirtyCount() > 0 }

// dirtyCount is how many tabs have unsaved changes.
func (a *State) dirtyCount() int {
	if a.embedded != nil { // the App it is in keeps the text
		return 0
	}
	n := 0
	for _, t := range a.tabs.All() {
		if t.dirty() {
			n++
		}
	}
	return n
}
