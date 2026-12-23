package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/theme"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/explorer"
)

func TestThemeIconKindsExist(t *testing.T) {
	kinds := explorer.IconKinds()
	for _, th := range theme.All {
		for k := range th.Icons {
			if !kinds[k] {
				t.Errorf("%s: unknown icon kind %q", th.Name, k)
			}
		}
	}
}

func TestIconForFollowsTheme(t *testing.T) {
	prev := theme.Current()
	t.Cleanup(func() { theme.Activate(prev) })

	a := newCoreWithText(t, "x\n")
	n := a.Explorer.Flat[0] // a.txt
	plain := explorer.IconFor(n, nil)
	theme.Activate(&theme.DarkPlus)
	if got := IconFor(n); got != plain {
		t.Fatalf("dark-plus: got %+v want %+v", got, plain)
	}

	custom := theme.DarkPlus
	custom.Icons = map[string]theme.IconOverride{"text": {Color: "#123456", Glyph: ""}}
	theme.Activate(&custom)
	got := IconFor(n)
	if got.Color != "#123456" || got.Glyph != plain.Glyph {
		t.Errorf("color override: got %+v", got)
	}
}
