package editor

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"

// YesNo is a question answered with y or n on the status line. Yes and No say
// what the answers do.
type YesNo struct {
	Prompt  msg.Msg
	Yes, No msg.Msg
	yes, no func() []Effect

	discards bool // yes loses unsaved changes of open files (mayDiscard)
}

// nothing is the n of a question that leaves everything as it is.
func nothing() []Effect { return nil }

// confirmKeys are the keys that answer the question, in the order they are shown.
func confirmKeys() []string { return []string{"y", "n"} }

// yesNo is the y/n question the person has to answer now, or nil.
func (a *State) yesNo() *YesNo {
	if a.leaving != nil {
		return a.leaving
	}
	return a.Confirm
}

// answered takes away the question that yesNo gives.
func (a *State) answered() {
	if a.leaving != nil {
		a.leaving = nil
		return
	}
	a.Confirm = nil
}

// handleConfirmKey answers the y/n question.
func (a *State) handleConfirmKey(key string) []Effect {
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
