package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/input"
)

func TestLayoutInput(t *testing.T) {
	a, f := newTestCore(t, t.TempDir(), "", 100, 30)
	if !a.SideShown() {
		t.Fatal("the test front starts with the sidebar, and the core was told")
	}
	a.Update(input.Layout{
		TermShown:     true,
		ExplorerShare: 40,
		ResizeMode:    true,
		SideShown:     false,
		TermInPane:    false,
	})
	if a.SideShown() || !a.TermShown() || a.ExplorerShare() != 40 || !a.InResizeMode() {
		t.Fatalf("layout = %+v", a.layout)
	}
	a.SetSide(true)
	if !a.SideShown() || !f.side {
		t.Fatalf("SetSide: core %v, port %v", a.SideShown(), f.side)
	}
}
