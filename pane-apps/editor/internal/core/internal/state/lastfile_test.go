package state_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/configuring"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// ga goes back and forth between the last two files.
func TestSwitchLastFile(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Facts().Root, "b.txt", "c.txt")
	inside(a).Desk.Settle()
	for _, p := range ps {
		inside(a).Files.Open(p)
		inside(a).Desk.Settle()
	}
	inside(a).Desk.ShowLast(a.Facts().Cur.Tab)
	inside(a).Desk.Settle()
	if inside(a).Desk.CurTab().Path() != ps[0] {
		t.Fatalf("active = %q", inside(a).Desk.CurTab().Path())
	}
	pressKeys(a, "g", "a")
	inside(a).Desk.Settle()
	if inside(a).Desk.CurTab().Path() != ps[1] {
		t.Fatalf("active = %q", inside(a).Desk.CurTab().Path())
	}
}

// The old tab-switching keys do nothing now.
func TestOldTabKeysGone(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	inside(a).Files.Open(writeFiles(t, a.Facts().Root, "b.txt")[0])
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
		if inside(a).Desk.CurTab() != inside(a).Desk.All()[1] {
			t.Fatalf("%v switched to %s", k, a.Facts().Cur.Tab.Path())
		}
	}
}

// asksToClose checks that press asks before it closes the current file, which has
// unsaved changes: only y closes it, not Enter nor press again.
func asksToClose(t *testing.T, a *editor, press func()) {
	t.Helper()
	n := len(inside(a).Desk.All())
	for _, no := range []string{"n", "esc", "ctrl+c"} {
		press()
		p := popupNamed(t, a, view.PopupConfirm)
		if got := answers(p); p.Title != dict.Current().CloseUnsaved("b.txt") || !slices.Equal(got, []string{"y " + dict.Current().ConfirmClose(), "n " + dict.Current().ConfirmEdit()}) {
			t.Fatalf("asked %q, answers %q", p.Title, got)
		}
		press()
		if pressKeys(a, "enter", "j"); len(inside(a).Desk.All()) != n || !inside(a).Ask.Asking() {
			t.Fatalf("tabs %d, asked %v after keys that are no answers", len(inside(a).Desk.All()), inside(a).Ask.Current())
		}
		if pressKeys(a, no); len(inside(a).Desk.All()) != n || inside(a).Ask.Asking() {
			t.Fatalf("%s: tabs %d, asked %v", no, len(inside(a).Desk.All()), inside(a).Ask.Current())
		}
	}
	press()
	if pressKeys(a, "y"); len(inside(a).Desk.All()) != n-1 || inside(a).Ask.Asking() {
		t.Fatalf("y: tabs %d, asked %v", len(inside(a).Desk.All()), inside(a).Ask.Current())
	}
}

func TestSpaceCloseConfirmsUnsaved(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	inside(a).Files.Open(writeFiles(t, a.Facts().Root, "b.txt")[0])
	a.Facts().Cur.Text().Buf.Dirty = true
	asksToClose(t, a, func() { pressKeys(a, "space", "b", "d") })
}

// A key the user bound to :bc (C-w, for example) asks in the same way.
func TestBoundCloseKeyConfirmsUnsaved(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	inside(a).Cfg.Keys = settings.Keys{Normal: map[string]string{"C-w": ":bc"}, Insert: nil, Select: nil}
	configuring.BindKeys(inside(a).EditKeys, inside(a).Status, inside(a).Cfg.Keys)
	inside(a).Files.Open(writeFiles(t, a.Facts().Root, "b.txt")[0])
	a.Facts().Cur.Text().Buf.Dirty = true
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
	files := writeFiles(t, a.Facts().Root, "b.txt", "c.txt")
	inside(a).Files.Open(files[0])
	b := inside(a).Desk.CurTab()
	b.Buf.Dirty = true
	a.Closing().Close(false)
	inside(a).Files.Open(files[1])
	c := inside(a).Desk.CurTab()
	c.Buf.Dirty = true
	if pressKeys(a, "y"); inside(a).Desk.Has(b) || inside(a).Desk.CurTab() != c {
		t.Fatalf("b.txt open %v, shown %s", inside(a).Desk.Has(b), inside(a).Desk.CurTab().Path())
	}

	// the file is gone when the answer comes
	a.Closing().Close(false)
	n := len(inside(a).Desk.All())
	a.ExecCommand("bc!")
	if inside(a).Desk.Has(c) || len(inside(a).Desk.All()) != n-1 {
		t.Fatal(":bc! did not close")
	}
	if pressKeys(a, "y"); len(inside(a).Desk.All()) != n-1 {
		t.Error("y closed another file")
	}
}
