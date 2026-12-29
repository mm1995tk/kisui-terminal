package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// closeAsk is where the person stands before losing unsaved changes, besides the
// y/n questions (yesNo).
type closeAsk struct {
	refused msg.Msg // the message that refused to quit or to close and names the keys that discard; empty = none, or it is over (settleRefusal)
	window  bool    // the window asks (AskedInWindow)
	left    bool    // the person has answered, and the program is ending
}

// mayDiscard reports whether the person is choosing between losing the unsaved
// changes and keeping them, or has chosen to end the program. Auto-save waits for
// it: what is about to be discarded must not reach the file in the meantime.
func (a *State) mayDiscard() bool {
	q := a.yesNo()
	return q != nil && q.discards || !a.closing.refused.IsZero() || a.closing.window || a.closing.left
}

// refuse tells why nothing is closed: why names the keys that discard the
// files with unsaved changes.
func (a *State) refuse(why msg.Msg) {
	a.closing.refused = why
	a.status.Fail(msg.ErrOf(why))
}

// settleRefusal ends a refusal whose message is gone from the status line,
// whatever took it away (a key, a paste, the mouse, an agent, a language server):
// the person is no longer told how to discard. The Space tree is waited for,
// because the keys that discard start with Space, which takes the message away.
func (a *State) settleRefusal() {
	if !a.status.Msg.Same(a.closing.refused) && !a.editKeys.InSpaceTree() {
		a.closing.refused = msg.S("")
	}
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
	yesNo := YesNo{Prompt: msg.T1(question, n), Yes: msg.T(discard), No: msg.T(dict.Dict.ConfirmEdit), yes: a.leave, no: nothing, discards: true}
	a.leaving = &yesNo
	return nil
}

// AskedInWindow says whether the window is asking, by itself, about losing the
// unsaved changes: something larger than the pane (a tab of kisui-terminal) is
// being closed.
func (a *State) AskedInWindow(on bool) { a.closing.window = on }

// leave ends the program and its terminal, whatever is not saved.
func (a *State) leave() []Effect {
	a.out.ui.TermClose()
	return a.exit()
}

// exit says the program may end (the Port's Exit).
func (a *State) exit() []Effect {
	a.closing.left = true
	a.agent.Marks.Flush() // a write of the marks file that has not run yet would be lost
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
