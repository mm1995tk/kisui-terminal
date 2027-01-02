package state_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
)

// What hangs from the text does not get the keys of a place that the pointer moved them to.
func TestTextPopupsLeaveTheKeysToTheFocus(t *testing.T) {
	t.Run("completion list", func(t *testing.T) {
		for _, f := range []regions.Focus{regions.FocusTerminal, regions.FocusExplorer, regions.FocusChanges} {
			a := answered(t, "x = fo", "foobar", 1)
			front := a.front
			a.Apply(func() []event.Effect { return a.SetFocus(f) })
			if listed(a) {
				t.Errorf("focus %d: the list is still open", f)
			}
			pressKeys(a, "enter")
			if got := a.Facts().Cur.Text().Buf.Text(); got != "x = fo" {
				t.Errorf("focus %d: the key went to the text: %q", f, got)
			}
			if f == regions.FocusTerminal && len(front.termKeys) != 1 {
				t.Errorf("the terminal got %d keys, want 1", len(front.termKeys))
			}
		}
	})
	t.Run("hover popup", func(t *testing.T) {
		a := newFindCore(t, "one\n")
		front := a.front
		inside(a).LspUI.Hover().Show("doc", nil)
		a.SetFocus(regions.FocusTerminal)
		pressKeys(a, "y")
		if len(front.termKeys) != 1 || front.clip != "" {
			t.Errorf("the terminal got %d keys, copied %q", len(front.termKeys), front.clip)
		}
	})
}
