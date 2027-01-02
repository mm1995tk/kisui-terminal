package tui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// At the right end of a long line that is full of matches a frame does not look through
// all of them for each cell.
func TestMatchesAtTheEndOfALongLineAreDrawnQuickly(t *testing.T) {
	const n = 200_000
	a := newTestApp(t, strings.Repeat("ab", n/2)+"\n")
	keys(a, "/")
	a.Update(altKey("r"))
	keys(a, ".")
	a.Update(core.Key{Code: core.KeyUp, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: 0, Repeat: false})
	start := time.Now()
	a.View()
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("a frame took %v", took)
	}
	if b := a.core.Facts().Cur.Text().Buf; b.Cur.Col != n || b.ScrollCol < n/2 {
		t.Errorf("the cursor is at %d, scrolled to %d", b.Cur.Col, b.ScrollCol)
	}
}
