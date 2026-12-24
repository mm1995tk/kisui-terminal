package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"

// YesNo is a question answered with y or n on the status line.
type YesNo struct {
	Prompt  msg.Msg
	yes, no func() []Effect
}

// confirmKeys are the keys that answer the question, in the order they are shown.
func confirmKeys() []string { return []string{"y", "n"} }

// yesNo is the y/n question the person has to answer now, or nil.
func (a *Core) yesNo() *YesNo {
	if a.closing.outside != nil {
		return a.closing.outside
	}
	return a.Confirm
}

// answered takes away the question that yesNo gives.
func (a *Core) answered() {
	if a.closing.outside != nil {
		a.closing.outside = nil
		return
	}
	a.Confirm = nil
}

// handleConfirmKey answers the y/n question.
func (a *Core) handleConfirmKey(key string) []Effect {
	c := a.yesNo()
	switch key {
	case "y", "Y":
		a.answered()
		return c.yes()
	case "n", "N", "esc", "ctrl+c":
		a.answered()
		return c.no()
	}
	return nil // any other key leaves the question open
}

// asked is the question the person has to answer now, on the status line. yesNo
// says that y or n answers it (YesNo); the other question, "press again to
// discard" (closeAsk), is answered with the same key again. ok is false when
// nothing is asked.
func (a *Core) asked() (question msg.Msg, yesNo, ok bool) {
	switch c := a.yesNo(); {
	case c != nil:
		return c.Prompt, true, true
	case (a.closing.quit || a.closing.tab) && !a.Status.Msg.IsZero():
		return a.Status.Msg, false, true
	}
	return msg.Msg{Key: "", Args: nil}, false, false
}
