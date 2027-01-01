package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// The title line shows the path, and is empty when no file is open.
func TestRenderTitle(t *testing.T) {
	a := newTestApp(t, "one\n")
	if got := a.renderTitle(a.core.Facts().Cur.Tab, 40); !strings.Contains(ansi.Strip(got), a.core.Facts().Cur.Tab.Title()) {
		t.Fatalf("title %q", got)
	}
	a.core.Closing().Close(true)
	if got := a.renderTitle(a.core.Facts().Cur.Tab, 10); strings.TrimSpace(ansi.Strip(got)) != "" {
		t.Fatalf("title %q", got)
	}
}
