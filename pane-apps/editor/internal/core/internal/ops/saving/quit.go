package saving

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Leaving ends the program, so that nothing that is not saved is lost without the person
// agreeing to it.
type Leaving struct {
	desk   *desk.State
	saves  Saves
	ask    *ask.State[func() []event.Effect]
	link   *agentlink.State // the marks, written down before the end
	status *statusline.State
	ui     leavingUI
	field  bool // a field of another App, which keeps the text
}

// NewLeaving is what ends the program.
func NewLeaving(
	desk *desk.State, saves Saves, ask *ask.State[func() []event.Effect], link *agentlink.State,
	status *statusline.State, ui leavingUI, field bool,
) Leaving {
	return Leaving{desk: desk, saves: saves, ask: ask, link: link, status: status, ui: ui, field: field}
}

// leavingUI is the part of the Port that ends the program.
type leavingUI interface {
	TermClose()
	Exit()
}

// refuse tells why nothing is closed: why names the keys that discard the
// files with unsaved changes.
func (l Leaving) refuse(why msg.Msg) {
	l.ask.Refuse(why)
	l.status.Fail(msg.ErrOf(why))
}

// Quit ends the program, asking first when files have unsaved changes.
func (l Leaving) Quit() []event.Effect {
	return l.leaveOrAsk(dict.Dict.QuitUnsaved, dict.Dict.ConfirmQuit)
}

// AskQuit ends the program for something outside of the editor: the pane it is
// in is being closed. When files have unsaved changes, y and n answer whether to.
// Asking again leaves the question as it is: the person may not have seen it, so
// only an answer in the editor loses the changes.
func (l Leaving) AskQuit() []event.Effect {
	return l.leaveOrAsk(dict.Dict.CloseAsk, dict.Dict.ConfirmClose)
}

// leaveOrAsk ends the program, asking question first when files have unsaved
// changes; discard says what y does.
func (l Leaving) leaveOrAsk(question func(d dict.Dict, n int) string, discard dict.Sentence) []event.Effect {
	n := l.Unsaved()
	if n == 0 {
		return l.leave()
	}
	l.ask.OpenLeaving(ops.Question{Prompt: msg.T1(question, n), Yes: msg.T(discard), No: msg.T(dict.Dict.ConfirmEdit), OnYes: l.leave, OnNo: ops.Nothing, Discards: true})
	return nil
}

// AskedInWindow says whether the window is asking, by itself, about losing the
// unsaved changes: something larger than the pane (a tab of kisui-terminal) is
// being closed.
func (l Leaving) AskedInWindow(on bool) { l.ask.InWindow(on) }

// leave ends the program and its terminal, whatever is not saved.
func (l Leaving) leave() []event.Effect {
	l.ui.TermClose()
	return l.exit()
}

// exit says the program may end (the Port's Exit).
func (l Leaving) exit() []event.Effect {
	l.ask.Leave()
	for _, t := range l.desk.TakeWritten() { // no round comes that would settle them
		l.link.SettleMarks(t)
	}
	l.link.Agent().Marks().Flush() // a write of the marks file that has not run yet would be lost
	l.ui.Exit()
	return nil
}

// Unsaved is how many tabs have unsaved changes.
func (l Leaving) Unsaved() int {
	if l.field { // the App it is in keeps the text
		return 0
	}
	return l.desk.Unsaved(nil)
}

// Command carries out the ":" command c, which ends the program.
func (l Leaving) Command(c excmd.Leave) []event.Effect {
	switch c.Do {
	case excmd.Quit:
		if d := l.Unsaved(); d > 0 && !c.Force {
			l.refuse(msg.T1(dict.Dict.ExQuitUnsaved, d))
			return nil
		}
		return l.exit()
	case excmd.SaveQuit:
		return l.saveAndQuit(c.Force)
	case excmd.SaveAllQuit:
		return l.saveAllAndQuit()
	}
	return nil
}

// saveAndQuit saves the current file and ends the editor, unless the file was not
// written, or another has unsaved changes and force is off.
func (l Leaving) saveAndQuit(force bool) []event.Effect {
	if effs, err := l.saves.Save(); err != nil {
		return effs // asking for the name of a text that has none
	}
	if d := l.Unsaved(); d > 0 && !force {
		l.status.Fail(msg.Err1(dict.Dict.ExMoreUnsaved, d))
		return nil
	}
	return l.exit()
}

// saveAllAndQuit saves every changed file and ends the editor, unless one was not
// written.
func (l Leaving) saveAllAndQuit() []event.Effect {
	if err := l.saves.disk.SaveAll(); err != nil {
		return nil
	}
	if d := l.Unsaved(); d > 0 { // they have no file name to be saved under
		l.status.Fail(msg.Err1(dict.Dict.ExUnnamedUnsaved, d))
		return nil
	}
	return l.exit()
}
