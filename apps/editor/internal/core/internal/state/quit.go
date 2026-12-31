package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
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
	for _, t := range a.desk.TakeWritten() { // no round comes that would settle them
		a.link.SettleMarks(t)
	}
	a.link.Agent().Marks().Flush() // a write of the marks file that has not run yet would be lost
	a.out.ui.Exit()
	return nil
}

// dirtyCount is how many tabs have unsaved changes.
func (a *State) dirtyCount() int {
	if a.embedded != nil { // the App it is in keeps the text
		return 0
	}
	return a.desk.Unsaved(nil)
}

// leaveCommand carries out the ":" command c, which ends the program.
func (a *State) leaveCommand(c excmd.Leave) []Effect {
	switch c.Do {
	case excmd.Quit:
		if d := a.dirtyCount(); d > 0 && !c.Force {
			a.refuse(msg.T1(dict.Dict.ExQuitUnsaved, d))
			return nil
		}
		return a.exit()
	case excmd.SaveQuit:
		return a.saveAndQuit(c.Force)
	case excmd.SaveAllQuit:
		return a.saveAllAndQuit()
	}
	return nil
}

// saveAndQuit saves the current file and ends the editor, unless the file was not
// written, or another has unsaved changes and force is off.
func (a *State) saveAndQuit(force bool) []Effect {
	if effs, err := a.save(); err != nil {
		return effs // asking for the name of a text that has none
	}
	if d := a.dirtyCount(); d > 0 && !force {
		a.status.Fail(msg.Err1(dict.Dict.ExMoreUnsaved, d))
		return nil
	}
	return a.exit()
}

// saveAllAndQuit saves every changed file and ends the editor, unless one was not
// written.
func (a *State) saveAllAndQuit() []Effect {
	if err := a.files().SaveAll(); err != nil {
		return nil
	}
	if d := a.dirtyCount(); d > 0 { // they have no file name to be saved under
		a.status.Fail(msg.Err1(dict.Dict.ExUnnamedUnsaved, d))
		return nil
	}
	return a.exit()
}
