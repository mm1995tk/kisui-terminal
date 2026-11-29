package tui

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
)

func TestMenuOverlay(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.Pending = " "
	title, items, ok := a.SpaceMenu()
	if !ok {
		t.Fatal("no guide after Space")
	}
	ov := core.MenuOverlay(title, items)
	if ov.Kind != screen.OverlayMenu || tr(ov.Title) != " Space" || ov.Pane != "" || ov.At != nil || len(ov.Items) != len(items) {
		t.Fatalf("overlay = %+v", ov)
	}
	if got := ov.Items[0]; tr(got.Detail) != items[0].Key || tr(got.Label) != i18n.T(items[0].Label) {
		t.Errorf("item = %+v", got)
	}
	if drawMenu(core.MenuOverlay(msg.S("t"), nil), 80) != nil {
		t.Error("empty menu should draw nothing")
	}
	if box := drawMenu(ov, 80); len(box) < 2 {
		t.Errorf("box = %q", box)
	}
}
