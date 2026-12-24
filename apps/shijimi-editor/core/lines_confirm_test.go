package core

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/popup"
)

func TestConfirmOverlay(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	if a.ConfirmOverlay() != nil {
		t.Fatal("no confirmation asked")
	}
	yesNo := YesNo{Prompt: msg.S("close a.txt? (y/n)"), yes: nil, no: nil}
	a.Confirm = &yesNo
	ov := a.ConfirmOverlay()
	if ov == nil || ov.Kind != popup.OverlayConfirm || ov.Pane != "" || ov.At != nil || len(ov.Items) != 2 || tt(ov.Title) != "close a.txt? (y/n)" {
		t.Fatalf("overlay = %+v", ov)
	}
	if !a.StatusOf().Msg.IsZero() {
		t.Error("the question is not a message")
	}
	a.Confirm = nil
	a.closing.quit, a.Status.Msg = true, msg.S("unsaved")
	ov = a.ConfirmOverlay()
	if ov == nil || len(ov.Items) != 0 || tt(ov.Title) != "unsaved" {
		t.Fatalf("overlay = %+v", ov)
	}
	if !a.StatusOf().Msg.IsZero() {
		t.Error("the confirmation is not also a message")
	}
}
