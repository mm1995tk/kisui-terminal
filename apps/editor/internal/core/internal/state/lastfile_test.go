package state

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// ga goes back and forth between the last two files.
func TestSwitchLastFile(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.root, "b.txt", "c.txt")
	a.tabs.Settle()
	for _, p := range ps {
		a.OpenFile(p)
		a.tabs.Settle()
	}
	a.SwitchLast(a.Cur())
	a.tabs.Settle()
	if a.tabs.Cur().Path() != ps[0] {
		t.Fatalf("active = %q", a.tabs.Cur().Path())
	}
	pressKeys(a, "g", "a")
	a.tabs.Settle()
	if a.tabs.Cur().Path() != ps[1] {
		t.Fatalf("active = %q", a.tabs.Cur().Path())
	}
}

// The old tab-switching keys do nothing now.
func TestOldTabKeysGone(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.OpenFile(writeFiles(t, a.root, "b.txt")[0])
	for _, k := range []keys.Key{
		{
			Code:        keys.KeyPgUp,
			Mod:         keys.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		},
		{
			Code:        keys.KeyPgDown,
			Mod:         keys.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		},
		{
			Code:        '1',
			Mod:         keys.ModAlt,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		},
	} {
		a.HandleKey(k)
		if a.tabs.Cur() != a.tabs.All()[1] {
			t.Fatalf("%v switched to %s", k, a.Cur().Path())
		}
	}
}

// asksToClose checks that press asks before it closes the current file, which has
// unsaved changes: only y closes it, not Enter nor press again.
func asksToClose(t *testing.T, a *State, press func()) {
	t.Helper()
	n := len(a.tabs.All())
	for _, no := range []string{"n", "esc", "ctrl+c"} {
		press()
		p := popupNamed(t, a, view.PopupConfirm)
		if got := answers(p); p.Title != dict.Current().CloseUnsaved("b.txt") || !slices.Equal(got, []string{"y " + dict.Current().ConfirmClose(), "n " + dict.Current().ConfirmEdit()}) {
			t.Fatalf("asked %q, answers %q", p.Title, got)
		}
		press()
		if pressKeys(a, "enter", "j"); len(a.tabs.All()) != n || !a.ask.Asking() {
			t.Fatalf("tabs %d, asked %v after keys that are no answers", len(a.tabs.All()), a.ask.Current())
		}
		if pressKeys(a, no); len(a.tabs.All()) != n || a.ask.Asking() {
			t.Fatalf("%s: tabs %d, asked %v", no, len(a.tabs.All()), a.ask.Current())
		}
	}
	press()
	if pressKeys(a, "y"); len(a.tabs.All()) != n-1 || a.ask.Asking() {
		t.Fatalf("y: tabs %d, asked %v", len(a.tabs.All()), a.ask.Current())
	}
}

func TestSpaceCloseConfirmsUnsaved(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.OpenFile(writeFiles(t, a.root, "b.txt")[0])
	a.CurText().Buf.Dirty = true
	asksToClose(t, a, func() { pressKeys(a, "space", "b", "d") })
}

// A key the user bound to :bc (C-w, for example) asks in the same way.
func TestBoundCloseKeyConfirmsUnsaved(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.cfg.Keys = config.Keys{Normal: map[string]string{"C-w": ":bc"}, Insert: nil, Select: nil}
	a.loadKeymap()
	a.OpenFile(writeFiles(t, a.root, "b.txt")[0])
	a.CurText().Buf.Dirty = true
	asksToClose(t, a, func() {
		a.HandleKey(keys.Key{
			Code:        'w',
			Mod:         keys.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		})
	})
}

// y closes the file the question is about, also when another one came to the front
// meanwhile, and the forced close asks nothing.
func TestCloseAnswersForItsFile(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	files := writeFiles(t, a.root, "b.txt", "c.txt")
	a.OpenFile(files[0])
	b := a.curTab()
	b.Buf.Dirty = true
	a.CloseTab(false)
	a.OpenFile(files[1])
	c := a.curTab()
	c.Buf.Dirty = true
	if pressKeys(a, "y"); a.tabs.Has(b) || a.curTab() != c {
		t.Fatalf("b.txt open %v, shown %s", a.tabs.Has(b), a.curTab().Path())
	}

	// the file is gone when the answer comes
	a.CloseTab(false)
	n := len(a.tabs.All())
	a.ExecCommand("bc!")
	if a.tabs.Has(c) || len(a.tabs.All()) != n-1 {
		t.Fatal(":bc! did not close")
	}
	if pressKeys(a, "y"); len(a.tabs.All()) != n-1 {
		t.Error("y closed another file")
	}
}
