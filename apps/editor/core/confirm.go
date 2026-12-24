package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"

// YesNo is a question answered with y or n on the status line.
type YesNo struct {
	Prompt  msg.Msg
	yes, no func() []Effect
}

// confirmKeys are the keys that answer the question, in the order they are shown.
func confirmKeys() []string { return []string{"y", "n"} }

// handleConfirmKey answers the y/n question.
func (a *Core) handleConfirmKey(key string) []Effect {
	c := a.Confirm
	switch key {
	case "y", "Y":
		a.Confirm = nil
		return c.yes()
	case "n", "N", "esc", "ctrl+c":
		a.Confirm = nil
		return c.no()
	}
	return nil // any other key leaves the question open
}

// asked is the question the person has to answer now, on the status line. yesNo
// says that y or n answers it (YesNo); the other question, "press again to
// discard" (closeAsk), is answered with the same key again. ok is false when
// nothing is asked.
func (a *Core) asked() (question msg.Msg, yesNo, ok bool) {
	switch {
	case a.Confirm != nil:
		return a.Confirm.Prompt, true, true
	case (a.closing.quit || a.closing.tab) && !a.Status.Msg.IsZero():
		return a.Status.Msg, false, true
	}
	return msg.Msg{Key: "", Args: nil}, false, false
}
