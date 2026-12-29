package editor

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/theme"
)

// The theme command makes the UI switch (Port.SetPalette), which activates the
// theme, and then names the active one; an unknown name changes nothing.
func TestThemeCommand(t *testing.T) {
	prev := theme.Current()
	t.Cleanup(func() { theme.Activate(prev) })
	a := newCoreWithText(t, "x\n")

	a.ExecCommand("theme light")
	if theme.Current() != &theme.LightPlus || a.status.Err || tt(a.status.Msg) != "ex.themeis(light-plus)" {
		t.Errorf("theme %s, status %q (error %v)", theme.Current().Name, tt(a.status.Msg), a.status.Err)
	}
	gen := theme.Gen()
	a.ExecCommand("theme nope")
	if theme.Current() != &theme.LightPlus || theme.Gen() != gen || !a.status.Err {
		t.Errorf("an unknown name: theme %s, status %q", theme.Current().Name, tt(a.status.Msg))
	}

	a.ExecCommand("theme")
	names := theme.Names()
	if !a.pal.Open || len(a.pal.Rows) != len(names) {
		t.Fatalf("the list of themes: open %v, %d items", a.pal.Open, len(a.pal.Rows))
	}
	a.pal.OnPick(slices.Index(names, "dark-plus"))
	if theme.Current() != &theme.DarkPlus || tt(a.status.Msg) != "ex.themeis(dark-plus)" {
		t.Errorf("picked dark-plus: theme %s, status %q", theme.Current().Name, tt(a.status.Msg))
	}
}
