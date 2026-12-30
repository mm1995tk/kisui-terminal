package state

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
)

// A press on an item of a popup chooses it, and one on what is not there does
// nothing.
func TestPressItem(t *testing.T) {
	press := func(a *State, name view.PopupName, list, row int) {
		a.Apply(func() []Effect { return a.PressItem(name, list, row) })
	}

	a := newCoreWithText(t, "one\ntwo\nthree\n")
	a.editKeys.Mode = editkeys.Insert
	openers()[view.PopupCompletion](a)
	press(a, view.PopupCompletion, 0, 99)
	if !a.Completing() {
		t.Fatal("a press on no candidate closed the list")
	}
	want := a.lspUI.Completion().Items[1].Label
	press(a, view.PopupCompletion, 0, 1)
	if text := a.CurText().Buf.Text(); a.Completing() || !strings.HasPrefix(text, want) {
		t.Errorf("a press on the candidate %q made %q", want, text)
	}

	picked := -1
	a.pal.Pick(msg.S("which"), []palette.Item{{Label: msg.S("a"), Detail: msg.S(""), About: nil}, {Label: msg.S("b"), Detail: msg.S(""), About: nil}}, func(i int) []Effect { picked = i; return nil })
	a.fitPalette()
	press(a, view.PopupPalette, 0, 2)
	if !a.pal.Open || picked != -1 {
		t.Error("a press on no row closed the palette")
	}
	press(a, view.PopupPalette, 0, 1)
	if a.pal.Open || picked != 1 {
		t.Errorf("a press on a row of the palette picked %d", picked)
	}
}

func TestPressItemOfSearch(t *testing.T) {
	a := newCoreWithText(t, "needle\nx\nneedle\n")
	press := func(list, row int) []Effect {
		return a.Apply(func() []Effect { return a.PressItem(view.PopupSearch, list, row) })
	}
	for _, e := range a.OpenSearchArgs("needle", false) {
		a.HandleEvent(e.(RunSearch).Run())
	}
	press(0, 0)
	if !a.search.CaseSens {
		t.Error("a press on the first condition does not switch it")
	}
	press(1, 1)
	if !a.search.Open || a.search.Cursor != 1 {
		t.Fatalf("a press on a line: open %v, line %d", a.search.Open, a.search.Cursor)
	}
	press(1, 7)
	press(1, 1)
	if a.search.Open || a.CurText().Buf.Cur.Row != 2 {
		t.Errorf("a press on the selected line: open %v, row %d", a.search.Open, a.CurText().Buf.Cur.Row)
	}
}

func TestPressItemOfConfirm(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	for row, want := range []string{"yes", "no"} {
		got := ""
		answer := func(s string) func() []Effect { return func() []Effect { got = s; return nil } }
		question := YesNo{Prompt: msg.S("really?"), Yes: msg.S("Do"), No: msg.S("Keep"), yes: answer("yes"), no: answer("no"), discards: false}
		a.confirm = &question
		a.PressItem(view.PopupConfirm, 0, 2)
		a.PressItem(view.PopupConfirm, 0, row)
		if got != want || a.confirm != nil {
			t.Errorf("a press on answer %d said %q, want %q", row, got, want)
		}
	}
}
