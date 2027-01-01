package state

import "testing"

// The guide of Ctrl is there while Ctrl is held in insert mode, with nothing over the text.
func TestCtrlGuide(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	shown := func() bool { _, _, ok := a.textKeys().CtrlGuide(); return ok }
	a.HoldCtrl(true)
	if shown() {
		t.Error("shown in normal mode")
	}
	pressKeys(a, "i")
	if !shown() {
		t.Error("not shown in insert mode")
	}
	a.Update(ctrlKey('f'))
	if !shown() {
		t.Error("gone after a key, with Ctrl still held")
	}
	a.HoldCtrl(false)
	if shown() {
		t.Error("shown after Ctrl was let go")
	}
	a.HoldCtrl(true)
	a.Update(superKey('f'))
	if shown() {
		t.Error("shown over the find box")
	}
}
