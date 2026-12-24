package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/popup"
)

// YesNo is a question answered with y or n on the status line.
type YesNo struct {
	Prompt  msg.Msg
	yes, no func() []Effect
}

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

// ConfirmOverlay is the confirmation now asked, as a popup.Overlay, or nil.
// The question is its Title. A y/n question (YesNo) has the two answers as
// Items; "press again to discard" (closeAsk) has none, as the same key answers
// it. It has no place in a pane, and is drawn over the status line. It changes
// nothing.
func (a *Core) ConfirmOverlay() *popup.Overlay {
	var title msg.Msg
	var items []popup.Item
	switch {
	case a.Confirm != nil:
		title = a.Confirm.Prompt
		items = []popup.Item{{
			Label:   msg.S("y"),
			Detail:  msg.Msg{Key: "", Args: nil},
			Kind:    msg.Msg{Key: "", Args: nil},
			Matched: nil,
			Group:   false,
		}, {
			Label:   msg.S("n"),
			Detail:  msg.Msg{Key: "", Args: nil},
			Kind:    msg.Msg{Key: "", Args: nil},
			Matched: nil,
			Group:   false,
		}}
	case (a.closing.quit || a.closing.tab) && !a.Status.Msg.IsZero():
		title = a.Status.Msg
	default:
		return nil
	}
	ov := popup.Overlay{
		Kind:   popup.OverlayConfirm,
		Pane:   "",
		At:     nil,
		Title:  title,
		Lines:  nil,
		Items:  items,
		Active: 0,
		Field:  nil,
		View:   nil,
		Hint:   msg.Msg{Key: "", Args: nil},
	}
	return &ov
}
