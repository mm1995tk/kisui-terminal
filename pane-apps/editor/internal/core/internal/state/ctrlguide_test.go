package state_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
)

// The guide of Ctrl is there while Ctrl is held in insert mode, with nothing over the text.
func TestCtrlGuide(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	shown := func() bool { return slices.Contains(popupNames(a), view.PopupMenu) }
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
