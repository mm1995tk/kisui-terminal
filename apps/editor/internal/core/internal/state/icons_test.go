package state

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

func TestIconForFollowsTheme(t *testing.T) {
	prev := theme.Current()
	t.Cleanup(func() { theme.Activate(prev) })

	a := newCoreWithText(t, "x\n")
	n := a.explorer.Flat()[0] // a.txt
	plain := explorer.IconFor(n, nil)
	theme.Activate(&theme.DarkPlus)
	if got := shape.IconFor(n); got != plain {
		t.Fatalf("dark-plus: got %+v want %+v", got, plain)
	}

	custom := theme.DarkPlus
	custom.Icons = map[string]theme.IconOverride{"text": {Color: "#123456", Glyph: ""}}
	theme.Activate(&custom)
	got := shape.IconFor(n)
	if got.Color != "#123456" || got.Glyph != plain.Glyph {
		t.Errorf("color override: got %+v", got)
	}
}
