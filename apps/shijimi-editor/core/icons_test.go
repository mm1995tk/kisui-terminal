package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/feature/explorer"
)

func TestThemeIconKindsExist(t *testing.T) {
	kinds := explorer.IconKinds()
	for _, th := range Themes {
		for k := range th.Icons {
			if !kinds[k] {
				t.Errorf("%s: unknown icon kind %q", th.Name, k)
			}
		}
	}
}

func TestIconForFollowsTheme(t *testing.T) {
	prev := CurTheme
	t.Cleanup(func() { ActivateTheme(prev) })

	a := newCoreWithText(t, "x\n")
	n := a.Explorer.Flat[0] // a.txt
	plain := explorer.IconFor(n, nil)
	ActivateTheme(&DarkPlus)
	if got := IconFor(n); got != plain {
		t.Fatalf("dark-plus: got %+v want %+v", got, plain)
	}

	custom := DarkPlus
	custom.Icons = map[string]explorer.IconOverride{"text": {Color: "#123456", Glyph: ""}}
	ActivateTheme(&custom)
	got := IconFor(n)
	if got.Color != "#123456" || got.Glyph != plain.Glyph {
		t.Errorf("color override: got %+v", got)
	}
}
