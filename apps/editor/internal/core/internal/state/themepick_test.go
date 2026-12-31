package state

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The theme command makes the UI switch (Port.SetPalette), which activates the
// theme, and then names the active one; an unknown name changes nothing.
func TestThemeCommand(t *testing.T) {
	prev := theme.Current()
	t.Cleanup(func() { theme.Activate(prev) })
	a := newCoreWithText(t, "x\n")

	a.ExecCommand("theme light")
	if theme.Current() != &theme.LightPlus || a.status.Bad() || a.status.Msg().String() != dict.Current().ExThemeIs("light-plus") {
		t.Errorf("theme %s, status %q (error %v)", theme.Current().Name, a.status.Msg().String(), a.status.Bad())
	}
	gen := theme.Gen()
	a.ExecCommand("theme nope")
	if theme.Current() != &theme.LightPlus || theme.Gen() != gen || !a.status.Bad() {
		t.Errorf("an unknown name: theme %s, status %q", theme.Current().Name, a.status.Msg().String())
	}

	a.ExecCommand("theme")
	names := theme.Names()
	if !a.pal.Open() || len(a.pal.Rows()) != len(names) {
		t.Fatalf("the list of themes: open %v, %d items", a.pal.Open(), len(a.pal.Rows()))
	}
	a.pal.Picked(slices.Index(names, "dark-plus"))
	if theme.Current() != &theme.DarkPlus || a.status.Msg().String() != dict.Current().ExThemeIs("dark-plus") {
		t.Errorf("picked dark-plus: theme %s, status %q", theme.Current().Name, a.status.Msg().String())
	}
}
