package tui_test

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// The wheel scrolls the text under the list of the history of yanks.
func TestWheelScrollsTheYank(t *testing.T) {
	a := newTestApp(t, "one\n")
	var long strings.Builder
	for i := range 40 {
		fmt.Fprintf(&long, "yanked %02d\n", i)
	}
	a.core.Copies().Text(long.String())
	inside(a).Regions.SetFocus(core.FocusEditor)
	inside(a).EditKeys.BackToNormal()
	keys(a, " ", "r")
	shown := func() string { return ansi.Strip(a.render()) }
	if s := shown(); !strings.Contains(s, "yanked 01") {
		t.Fatalf("the history is not open:\n%s", s)
	}
	a.wheel(tea.MouseWheelDown, 50, 15)
	if s := shown(); strings.Contains(s, "yanked 01") || !strings.Contains(s, "yanked 03") {
		t.Errorf("after the wheel:\n%s", s)
	}
}
