package state_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The theme command makes the UI switch (Port.SetPalette), which activates the
// theme, and then names the active one; an unknown name changes nothing.
func TestThemeCommand(t *testing.T) {
	prev := theme.Current()
	t.Cleanup(func() { theme.Activate(prev) })
	a := newCoreWithText(t, "x\n")

	a.ExecCommand("theme light")
	if theme.Current() != &theme.LightPlus || inside(a).Status.Bad() || inside(a).Status.Msg().String() != dict.Current().ExThemeIs("light-plus") {
		t.Errorf("theme %s, status %q (error %v)", theme.Current().Name, inside(a).Status.Msg().String(), inside(a).Status.Bad())
	}
	gen := theme.Gen()
	a.ExecCommand("theme nope")
	if theme.Current() != &theme.LightPlus || theme.Gen() != gen || !inside(a).Status.Bad() {
		t.Errorf("an unknown name: theme %s, status %q", theme.Current().Name, inside(a).Status.Msg().String())
	}

	a.ExecCommand("theme")
	names := theme.Names()
	if !inside(a).Pal.Open() || len(inside(a).Pal.Rows()) != len(names) {
		t.Fatalf("the list of themes: open %v, %d items", inside(a).Pal.Open(), len(inside(a).Pal.Rows()))
	}
	inside(a).Pal.Picked(slices.Index(names, "dark-plus"))
	if theme.Current() != &theme.DarkPlus || inside(a).Status.Msg().String() != dict.Current().ExThemeIs("dark-plus") {
		t.Errorf("picked dark-plus: theme %s, status %q", theme.Current().Name, inside(a).Status.Msg().String())
	}
}
