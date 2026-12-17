package tui

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
)

// The popup is laid out once per text and size, not on every frame and mouse
// event: a long hover made the editor lag.
func TestHoverViewCacheLaysOutOnce(t *testing.T) {
	var c hoverViewCache
	a := c.get("one", 40, 10)
	if b := c.get("one", 40, 10); b.Width != a.Width || c.text != "one" {
		t.Fatalf("cached view changed")
	}
	if v := c.get("a longer text", 40, 10); v.Width == a.Width {
		t.Errorf("a new text was not laid out again: width %d", v.Width)
	}
	if v := c.get("a longer text", 40, 5); v.Height != 3 {
		t.Errorf("a new size was not laid out again: height %d", v.Height)
	}
	core.ThemeGen++
	if c.get("a longer text", 40, 5); c.gen != core.ThemeGen {
		t.Errorf("a new theme did not lay it out again")
	}
}
