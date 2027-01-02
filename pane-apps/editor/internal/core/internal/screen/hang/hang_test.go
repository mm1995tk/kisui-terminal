package hang_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
)

// The note rows count in the scroll: the last line can still reach the
// bottom row.
func TestMaxScrollUnder(t *testing.T) {
	none := hang.Bubble{After: 0, Rows: 0}
	notes := hang.Rows{Notes: map[int]string{97: "x", 99: "y"}, Bubble: none}
	if got := notes.MaxScroll(100, 10); got != 92 {
		t.Errorf("max scroll = %d, want 92", got)
	}
	if got := (hang.Rows{Notes: nil, Bubble: none}).MaxScroll(100, 10); got != 90 {
		t.Errorf("max scroll without notes = %d", got)
	}
	if got := (hang.Rows{Notes: map[int]string{0: "x"}, Bubble: none}).MaxScroll(1, 1); got != 0 {
		t.Errorf("max scroll of one line = %d", got)
	}
}
