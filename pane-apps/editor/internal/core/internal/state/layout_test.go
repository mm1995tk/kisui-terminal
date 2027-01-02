package state_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
)

func TestLayoutInput(t *testing.T) {
	a, f := newTestCore(t, t.TempDir(), "", 100, 30)
	if !a.Facts().Layout.SideShown {
		t.Fatal("the test front starts with the sidebar, and the core was told")
	}
	a.Update(frame.Layout{
		TermShown:     true,
		ExplorerShare: 40,
		ResizeMode:    true,
		SideShown:     false,
		TermInPane:    false,
	})
	if a.Facts().Layout.SideShown || !a.Facts().Layout.TermShown || a.Facts().Layout.ExplorerShare != 40 || !a.Facts().Layout.ResizeMode {
		t.Fatalf("layout = %+v", a.Facts().Layout)
	}
	inside(a).Stage.ShowSide(true)
	if !a.Facts().Layout.SideShown || !f.side {
		t.Fatalf("SetSide: core %v, port %v", a.Facts().Layout.SideShown, f.side)
	}
}
