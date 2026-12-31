package state

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
)

// What hangs from the text does not get the keys of a place that the pointer moved them to.
func TestTextPopupsLeaveTheKeysToTheFocus(t *testing.T) {
	t.Run("completion list", func(t *testing.T) {
		for _, f := range []regions.Focus{regions.FocusTerminal, regions.FocusExplorer, regions.FocusChanges} {
			a := answered(t, "x = fo", "foobar", 1)
			front := a.out.ui.(*testFront)
			a.Apply(func() []event.Effect { return a.SetFocus(f) })
			if a.lang.Completing(&a.desk) {
				t.Errorf("focus %d: the list is still open", f)
			}
			pressKeys(a, "enter")
			if got := a.desk.CurText().Buf.Text(); got != "x = fo" {
				t.Errorf("focus %d: the key went to the text: %q", f, got)
			}
			if f == regions.FocusTerminal && len(front.termKeys) != 1 {
				t.Errorf("the terminal got %d keys, want 1", len(front.termKeys))
			}
		}
	})
	t.Run("hover popup", func(t *testing.T) {
		a := newFindCore(t, "one\n")
		front := a.out.ui.(*testFront)
		a.lang.Popups().Hover().Show("doc", nil)
		a.SetFocus(regions.FocusTerminal)
		pressKeys(a, "y")
		if len(front.termKeys) != 1 || front.clip != "" {
			t.Errorf("the terminal got %d keys, copied %q", len(front.termKeys), front.clip)
		}
	})
}
