package state

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
)

// A press on an item of a popup chooses it, and one on what is not there does
// nothing.
func TestPressItem(t *testing.T) {
	press := func(a *State, name view.PopupName, list, row int) {
		a.Apply(func() []event.Effect { return a.PressItem(name, list, row) })
	}

	a := newCoreWithText(t, "one\ntwo\nthree\n")
	a.editKeys.StartInsert()
	openers()[view.PopupCompletion](a)
	press(a, view.PopupCompletion, 0, 99)
	if !a.lang.Completing(&a.desk) {
		t.Fatal("a press on no candidate closed the list")
	}
	want := a.lang.Popups().Completion().Items()[1].Label
	press(a, view.PopupCompletion, 0, 1)
	if text := a.desk.CurText().Buf.Text(); a.lang.Completing(&a.desk) || !strings.HasPrefix(text, want) {
		t.Errorf("a press on the candidate %q made %q", want, text)
	}

	picked := -1
	a.pal.Pick(msg.S("which"), []palette.Item{{Label: msg.S("a"), Detail: msg.S(""), About: nil}, {Label: msg.S("b"), Detail: msg.S(""), About: nil}}, func(i int) []event.Effect { picked = i; return nil })
	a.pal.FitIn(a.regions.Sizes(), a.settings.commands)
	press(a, view.PopupPalette, 0, 2)
	if !a.pal.Open() || picked != -1 {
		t.Error("a press on no row closed the palette")
	}
	press(a, view.PopupPalette, 0, 1)
	if a.pal.Open() || picked != 1 {
		t.Errorf("a press on a row of the palette picked %d", picked)
	}
}

func TestPressItemOfSearch(t *testing.T) {
	a := newCoreWithText(t, "needle\nx\nneedle\n")
	press := func(list, row int) []event.Effect {
		return a.Apply(func() []event.Effect { return a.PressItem(view.PopupSearch, list, row) })
	}
	for _, e := range a.SearchWindow().OpenArgs("needle", false) {
		a.HandleEvent(e.(event.RunSearch).Run())
	}
	press(0, 0)
	if !a.search.CaseSens() {
		t.Error("a press on the first condition does not switch it")
	}
	press(1, 1)
	if !a.search.Open() || a.search.Cursor() != 1 {
		t.Fatalf("a press on a line: open %v, line %d", a.search.Open(), a.search.Cursor())
	}
	press(1, 7)
	press(1, 1)
	if a.search.Open() || a.desk.CurText().Buf.Cur.Row != 2 {
		t.Errorf("a press on the selected line: open %v, row %d", a.search.Open(), a.desk.CurText().Buf.Cur.Row)
	}
}

func TestPressItemOfConfirm(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	for row, want := range []string{"yes", "no"} {
		got := ""
		answer := func(s string) func() []event.Effect { return func() []event.Effect { got = s; return nil } }
		a.ask.Open(ops.Question{Prompt: msg.S("really?"), Yes: msg.S("Do"), No: msg.S("Keep"), OnYes: answer("yes"), OnNo: answer("no"), Discards: false})
		a.PressItem(view.PopupConfirm, 0, 2)
		a.PressItem(view.PopupConfirm, 0, row)
		if got != want || a.ask.Asking() {
			t.Errorf("a press on answer %d said %q, want %q", row, got, want)
		}
	}
}
