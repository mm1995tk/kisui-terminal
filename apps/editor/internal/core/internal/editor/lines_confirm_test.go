package editor

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/view"
)

func TestConfirmPopup(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	if ps := a.Popups(testRoom(false)); len(ps) != 0 {
		t.Fatalf("nothing is asked: %+v", ps)
	}
	yesNo := YesNo{Prompt: msg.S("close a.txt?"), Yes: msg.S("Close"), No: msg.S("Keep"), yes: nil, no: nil, discards: false}
	a.confirm = &yesNo
	p := popupNamed(t, a, view.PopupConfirm)
	if len(p.Body) != 1 || p.Title != "close a.txt?" {
		t.Fatalf("popup = %+v", p)
	}
	if got := answers(p); !slices.Equal(got, []string{"y Close", "n Keep"}) {
		t.Errorf("answers = %q", got)
	}
	if !a.StatusOf().Msg.IsZero() {
		t.Error("the question is not a message")
	}
}
