package lspdata

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// The servers count a line in UTF-16 units, the buffer in runes.
func TestPositionsCountUTF16(t *testing.T) {
	b := buffer.New()
	b.Insert("a😀bc\nend")
	p := buffer.Pos{Row: 0, Col: 2}
	if got := PosOf(b, p); got != (Position{Line: 0, Character: 3}) {
		t.Errorf("PosOf = %+v", got)
	}
	if got := PosIn(b, Position{Line: 0, Character: 3}); got != p {
		t.Errorf("PosIn = %+v", got)
	}
	if got := PosIn(b, Position{Line: 9, Character: 1}); got != (buffer.Pos{Row: 1, Col: 1}) {
		t.Errorf("a line past the end: %+v", got)
	}
}
