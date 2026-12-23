package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
)

// ga goes back and forth between the last two files.
func TestSwitchLastFile(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Root, "b.txt", "c.txt")
	a.TrackLast()
	for _, p := range ps {
		a.OpenFile(p)
		a.TrackLast()
	}
	a.SwitchLast()
	a.TrackLast()
	if a.Tabs[a.Active].Path() != ps[0] {
		t.Fatalf("active = %q", a.Tabs[a.Active].Path())
	}
	pressKeys(a, "g", "a")
	a.TrackLast()
	if a.Tabs[a.Active].Path() != ps[1] {
		t.Fatalf("active = %q", a.Tabs[a.Active].Path())
	}
}

// The old tab-switching keys do nothing now.
func TestOldTabKeysGone(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.OpenFile(writeFiles(t, a.Root, "b.txt")[0])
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
		if a.Active != 1 {
			t.Fatalf("%v switched to %d", k, a.Active)
		}
	}
}

// Space b d on a file with unsaved changes asks first; the same keys again
// discard and close. Another operation in between ends the question.
func TestSpaceCloseConfirmsUnsaved(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.OpenFile(writeFiles(t, a.Root, "b.txt")[0])
	a.CurText().Buf.Dirty = true
	n := len(a.Tabs)
	pressKeys(a, "space", "b", "d")
	if len(a.Tabs) != n || !a.closing.tab {
		t.Fatalf("first Space b d: tabs=%d confirm=%v", len(a.Tabs), a.closing.tab)
	}
	pressKeys(a, "space", "b", "d")
	if len(a.Tabs) != n-1 {
		t.Fatalf("second Space b d did not close: tabs=%d", len(a.Tabs))
	}

	a.CurText().Buf.Dirty = true
	n = len(a.Tabs)
	pressKeys(a, "space", "b", "d", "space", "e", "space", "b", "d")
	if len(a.Tabs) != n {
		t.Fatalf("an operation in between did not end the question: tabs=%d", len(a.Tabs))
	}
}

// A key the user bound to :bc (C-w, for example) asks and then confirms in the
// same way, and another key in between ends the question.
func TestBoundCloseKeyConfirmsUnsaved(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.Cfg.Keys = config.Keys{Normal: map[string]string{"C-w": ":bc"}, Insert: nil, Select: nil}
	a.loadKeymap()
	a.OpenFile(writeFiles(t, a.Root, "b.txt")[0])
	a.CurText().Buf.Dirty = true
	n := len(a.Tabs)
	ctrlW := keys.Key{
		Code:        'w',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	a.HandleKey(ctrlW)
	if len(a.Tabs) != n || !a.closing.tab {
		t.Fatalf("first C-w: tabs=%d confirm=%v", len(a.Tabs), a.closing.tab)
	}
	a.HandleKey(ctrlW)
	if len(a.Tabs) != n-1 {
		t.Fatalf("second C-w did not close: tabs=%d", len(a.Tabs))
	}

	a.CurText().Buf.Dirty = true
	n = len(a.Tabs)
	a.HandleKey(ctrlW)
	pressKeys(a, "j")
	a.HandleKey(ctrlW)
	if len(a.Tabs) != n {
		t.Fatalf("another key did not end the question: tabs=%d", len(a.Tabs))
	}
}
