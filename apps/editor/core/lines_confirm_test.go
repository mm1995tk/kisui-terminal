package core

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/view"
)

func TestConfirmPopup(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	if ps := a.Popups(testRoom(false)); len(ps) != 0 {
		t.Fatalf("nothing is asked: %+v", ps)
	}
	yesNo := YesNo{Prompt: msg.S("close a.txt? (y/n)"), yes: nil, no: nil}
	a.Confirm = &yesNo
	p := popupNamed(t, a, view.PopupConfirm)
	if len(p.Body) != 1 || p.Title != "close a.txt? (y/n)" {
		t.Fatalf("popup = %+v", p)
	}
	if keys, ok := p.Body[0].(view.List); !ok || len(keys.Items) != 2 || keys.Items[0].Key != "y" || keys.Items[1].Key != "n" {
		t.Errorf("answers = %+v", p.Body[0])
	}
	if !a.StatusOf().Msg.IsZero() {
		t.Error("the question is not a message")
	}
	a.Confirm = nil
	a.closing.quit, a.Status.Msg = true, msg.S("unsaved")
	if p := popupNamed(t, a, view.PopupConfirm); len(p.Body) != 0 || p.Title != "unsaved" {
		t.Fatalf("popup = %+v", p)
	}
	if !a.StatusOf().Msg.IsZero() {
		t.Error("the confirmation is not also a message")
	}
}
