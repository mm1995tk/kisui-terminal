package tui_test

import (
	"strings"
	"testing"
)

// The title line shows the path, and is empty when no file is open.
func TestRenderTitle(t *testing.T) {
	a := newTestApp(t, "one\n")
	if got := a.titleRow(); !strings.Contains(got, a.core.Facts().Cur.Tab.Title()) {
		t.Fatalf("title %q", got)
	}
	a.core.Closing().Close(true)
	if got := a.titleRow(); strings.TrimSpace(got) != "" {
		t.Fatalf("title %q", got)
	}
}
