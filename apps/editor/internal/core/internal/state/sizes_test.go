package state

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
)

// The core reads the sizes the UI gave it as an Input, and a new screen size
// makes the scroll follow the cursor again.
func TestSizesInput(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	a.Update(frame.Sizes{ScreenW: 80, ScreenH: 24, EditRows: 20, EditorCols: 60, TextCols: 58, DiffBaseCols: 29, PopupPad: 0, PopupPadCols: 0})
	if a.regions.Sizes().ScreenW != 80 || a.regions.Sizes().ScreenH != 24 || a.regions.Sizes().EditRows != 20 || a.regions.Sizes().EditorCols != 60 ||
		a.regions.Sizes().TextCols != 58 || a.regions.Sizes().DiffBaseCols != 29 {
		t.Fatalf("sizes not taken: %+v", a.regions.Sizes())
	}
	a.desk.Stay()
	a.Update(frame.Sizes{
		ScreenW:      80,
		ScreenH:      24,
		EditRows:     19,
		EditorCols:   0,
		TextCols:     0,
		DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0,
	})
	if a.desk.Follows() {
		t.Error("the scroll followed the cursor although the screen kept its size")
	}
	a.Update(frame.Sizes{
		ScreenW:      100,
		ScreenH:      24,
		EditRows:     0,
		EditorCols:   0,
		TextCols:     0,
		DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0,
	})
	if !a.desk.Follows() {
		t.Error("the scroll did not follow the cursor after the screen changed size")
	}
}
