package state

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
)

func TestLayoutInput(t *testing.T) {
	a, f := newTestCore(t, t.TempDir(), "", 100, 30)
	if !a.regions.Layout().SideShown {
		t.Fatal("the test front starts with the sidebar, and the core was told")
	}
	a.Update(frame.Layout{
		TermShown:     true,
		ExplorerShare: 40,
		ResizeMode:    true,
		SideShown:     false,
		TermInPane:    false,
	})
	if a.regions.Layout().SideShown || !a.regions.Layout().TermShown || a.regions.Layout().ExplorerShare != 40 || !a.regions.Layout().ResizeMode {
		t.Fatalf("layout = %+v", a.regions.Layout())
	}
	a.stage().ShowSide(true)
	if !a.regions.Layout().SideShown || !f.side {
		t.Fatalf("SetSide: core %v, port %v", a.regions.Layout().SideShown, f.side)
	}
}
