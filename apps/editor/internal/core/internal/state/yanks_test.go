package state

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// yankKey is the key code held with mod.
func yankKey(code rune, mod keys.Mod) keys.Key {
	return keys.Key{Code: code, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: mod, Repeat: false}
}

func yankPopup(t *testing.T, a *State) (list view.List, text view.Text, p view.Popup) {
	t.Helper()
	a.pal.FitIn(a.regions.Sizes(), a.settings.commands)
	p = popupNamed(t, a, view.PopupPalette)
	return p.Body[0].(view.List), p.Body[1].(view.Text), p
}

func TestYankHistory(t *testing.T) {
	a := popupCore(t)
	b := a.desk.CurText().Buf
	a.editKeys.BackToNormal()
	pressKeys(a, " ", "r")
	if a.pal.Open() || !dicttest.Is(a.status.Msg(), dict.Dict.YankNone) {
		t.Fatalf("with no history: open %v, status %v", a.pal.Open(), a.status.Msg())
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
	if got := b.Text(); got != "one\none\nthree\n" || a.editKeys.Register() != "one\n" || a.pal.Open() {
		t.Errorf("pasted before: %q, register %q, open %v", got, a.editKeys.Register(), a.pal.Open())
	}
	if first := a.yanks.All()[0].Text; first != "two\n" {
		t.Errorf("pasting moved the history: %q is first", first)
	}

	pressKeys(a, " ", "r")
	a.pal.FitIn(a.regions.Sizes(), a.settings.commands)
	a.HandleKey(yankKey(keys.KeyEnter, 0))
	if got := b.Text(); got != "one\none\ntwo\nthree\n" {
		t.Errorf("pasted after: %q", got)
	}

	pressKeys(a, " ", "r")
	a.pal.FitIn(a.regions.Sizes(), a.settings.commands)
	before := b.Text()
	a.HandleKey(yankKey('y', keys.ModCtrl))
	if a.pal.Open() || b.Text() != before || a.editKeys.Register() != "two\n" || !dicttest.Is(a.status.Msg(), dict.Dict.EditingCopied) {
		t.Errorf("copied: open %v, register %q, status %v", a.pal.Open(), a.editKeys.Register(), a.status.Msg())
	}
}

// What Ctrl+C copies in the insert mode tells where it was, as a yank does.
func TestInsertCopyKeepsItsPlace(t *testing.T) {
	a := popupCore(t)
	b := a.desk.CurText().Buf
	b.SetCursor(1, 2, false)
	pressKeys(a, "ctrl+c")
	b.SetCursor(2, 1, false)
	b.SetCursor(2, 3, true)
	pressKeys(a, "ctrl+c")
	all := a.yanks.All()
	if len(all) != 2 || all[1].Text != "two\n" || all[1].Path != b.Path || all[1].Line != 2 {
		t.Fatalf("the copied line: %+v", all)
	}
	if all[0].Text != "hr" || all[0].Path != b.Path || all[0].Line != 3 || a.editKeys.Register() != "hr" {
		t.Errorf("the copied selection: %+v, register %q", all[0], a.editKeys.Register())
	}
}

// A text that is longer than its place scrolls, and only then its keys are shown.
func TestLongYankScrolls(t *testing.T) {
	a := popupCore(t)
	a.editKeys.BackToNormal()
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
