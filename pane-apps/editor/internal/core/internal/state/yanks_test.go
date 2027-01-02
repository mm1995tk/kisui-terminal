package state_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// yankKey is the key code held with mod.
func yankKey(code rune, mod keys.Mod) keys.Key {
	return keys.Key{Code: code, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: mod, Repeat: false}
}

func yankPopup(t *testing.T, a *editor) (list view.List, text view.Text, p view.Popup) {
	t.Helper()
	inside(a).Pal.FitIn(inside(a).Regions.Sizes(), *inside(a).Commands)
	p = popupNamed(t, a, view.PopupPalette)
	return p.Body[0].(view.List), p.Body[1].(view.Text), p
}

func TestYankHistory(t *testing.T) {
	a := popupCore(t)
	b := a.Facts().Cur.Text().Buf
	inside(a).EditKeys.BackToNormal()
	pressKeys(a, " ", "r")
	if inside(a).Pal.Open() || !dicttest.Is(inside(a).Status.Msg(), dict.Dict.YankNone) {
		t.Fatalf("with no history: open %v, status %v", inside(a).Pal.Open(), inside(a).Status.Msg())
	}
	pressKeys(a, "x", "y")
	b.SetCursor(1, 0, false)
	pressKeys(a, "x", "d", " ", "r")
	list, text, p := yankPopup(t, a)
	if len(list.Items) != 2 || spansText(list.Items[0].Label) != "two" || spansText(list.Items[1].Label) != "one" {
		t.Fatalf("list = %+v", list.Items)
	}
	if at := list.Items[0].About; at.Path != "a.txt" || at.Line != 2 || !at.Code || at.When == "" {
		t.Errorf("about = %+v", at)
	}
	if len(text.Lines) != 1 || spansText(text.Lines[0].Spans) != "two" || len(p.Keys) != 4 {
		t.Errorf("text = %+v, keys = %+v", text.Lines, p.Keys)
	}

	a.HandleKey(yankKey(keys.KeyDown, 0))
	if _, text, _ = yankPopup(t, a); spansText(text.Lines[0].Spans) != "one" {
		t.Errorf("after down the text is %+v", text.Lines)
	}
	a.HandleKey(yankKey(keys.KeyEnter, keys.ModShift))
	if got := b.Text(); got != "one\none\nthree\n" || inside(a).EditKeys.Register() != "one\n" || inside(a).Pal.Open() {
		t.Errorf("pasted before: %q, register %q, open %v", got, inside(a).EditKeys.Register(), inside(a).Pal.Open())
	}

	pressKeys(a, " ", "r")
	if first := inside(a).Pal.Yanks().All()[0].Text; first != "two\n" {
		t.Errorf("pasting moved the history: %q is first", first)
	}
	inside(a).Pal.FitIn(inside(a).Regions.Sizes(), *inside(a).Commands)
	a.HandleKey(yankKey(keys.KeyEnter, 0))
	if got := b.Text(); got != "one\none\ntwo\nthree\n" {
		t.Errorf("pasted after: %q", got)
	}

	pressKeys(a, " ", "r")
	inside(a).Pal.FitIn(inside(a).Regions.Sizes(), *inside(a).Commands)
	before := b.Text()
	a.HandleKey(yankKey('y', keys.ModCtrl))
	if inside(a).Pal.Open() || b.Text() != before || inside(a).EditKeys.Register() != "two\n" || !dicttest.Is(inside(a).Status.Msg(), dict.Dict.EditingCopied) {
		t.Errorf("copied: open %v, register %q, status %v", inside(a).Pal.Open(), inside(a).EditKeys.Register(), inside(a).Status.Msg())
	}
}

// What Ctrl+C copies in the insert mode tells where it was, as a yank does.
func TestInsertCopyKeepsItsPlace(t *testing.T) {
	a := popupCore(t)
	b := a.Facts().Cur.Text().Buf
	b.SetCursor(1, 2, false)
	pressKeys(a, "ctrl+c")
	b.SetCursor(2, 1, false)
	b.SetCursor(2, 3, true)
	pressKeys(a, "ctrl+c")
	register := inside(a).EditKeys.Register()
	a.YankPicker().Pick()
	all := inside(a).Pal.Yanks().All()
	if len(all) != 2 || all[1].Text != "two\n" || all[1].Path != b.Path || all[1].Line != 2 {
		t.Fatalf("the copied line: %+v", all)
	}
	if all[0].Text != "hr" || all[0].Path != b.Path || all[0].Line != 3 || register != "hr" {
		t.Errorf("the copied selection: %+v, register %q", all[0], register)
	}
}

// A text that is longer than its place scrolls, and only then its keys are shown.
func TestLongYankScrolls(t *testing.T) {
	a := popupCore(t)
	inside(a).EditKeys.BackToNormal()
	a.Copies().Text(strings.Repeat("x\n", 30))
	pressKeys(a, " ", "r")
	_, text, p := yankPopup(t, a)
	if len(p.Keys) != 5 || text.View.Total != 30 || len(text.Lines) >= 30 {
		t.Fatalf("keys %+v, %d of %d lines", p.Keys, len(text.Lines), text.View.Total)
	}
	a.HandleKey(yankKey(keys.KeyPgDown, 0))
	if _, text, _ = yankPopup(t, a); text.View.Top != text.View.Rows {
		t.Errorf("a page down: top %d of %d rows", text.View.Top, text.View.Rows)
	}
	a.PopupPointer().Scroll(view.PopupPalette, 100)
	if _, text, _ = yankPopup(t, a); text.View.Top != 30-text.View.Rows {
		t.Errorf("at the end: top %d", text.View.Top)
	}
	a.HandleKey(yankKey(keys.KeyEscape, 0))
}
