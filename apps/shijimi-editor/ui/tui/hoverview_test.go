package tui

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// The popup is laid out once per text and size, not on every frame and mouse
// event: a long hover made the editor lag.
func TestHoverViewCacheLaysOutOnce(t *testing.T) {
	var c hoverViewCache
	const long = "a text longer than the narrowest popup is wide"
	a := c.get("one", nil, 40, 10, false)
	if b := c.get("one", nil, 40, 10, false); b.Width != a.Width || c.text != "one" {
		t.Fatalf("cached view changed")
	}
	if v := c.get(long, nil, 40, 10, false); v.Width == a.Width {
		t.Errorf("a new text was not laid out again: width %d", v.Width)
	}
	if v := c.get(long, nil, 40, 6, false); v.Height != 2 {
		t.Errorf("a new size was not laid out again: height %d", v.Height)
	}
	core.ActivateTheme(core.CurTheme())
	if c.get(long, nil, 40, 6, false); c.gen != core.ThemeGen() {
		t.Errorf("a new theme did not lay it out again")
	}
}
