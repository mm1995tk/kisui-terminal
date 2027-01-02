package state_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

func TestSendContextLineSelection(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("one\ntwo\nthree\n"), 0o644)
	a := newCoreAt(dir, f)
	b := a.Facts().Cur.Text().Buf
	b.SelectRange(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 2, Col: 0})
	a.Agents().SendContext()
	want := "a.txt:1-2\n```\none\ntwo\n```\n"
	if inside(a).Agent.Context() == nil || inside(a).Agent.Context().Text != want {
		t.Fatalf("got %+v want %q", inside(a).Agent.Context(), want)
	}

	// Enter opens the terminal panel, moves the keys there and pastes the text
	a.HandleKey(keys.Key{
		Code:        keys.KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	front := a.front
	if inside(a).Agent.Context() != nil || !front.term || a.Facts().Focus != regions.FocusTerminal || !slices.Equal(front.termPasted, []string{want}) {
		t.Errorf("box %v, panel %v, focus %v, pasted %q", inside(a).Agent.Context(), front.term, a.Facts().Focus, front.termPasted)
	}
}
