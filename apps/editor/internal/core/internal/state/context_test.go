package state

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

func TestSendContextLineSelection(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("one\ntwo\nthree\n"), 0o644)
	a := newCoreAt(dir, f)
	b := a.desk.CurText().Buf
	b.SelectRange(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 2, Col: 0})
	a.Agents().SendContext()
	want := "a.txt:1-2\n```\none\ntwo\n```\n"
	if a.link.Agent().Context() == nil || a.link.Agent().Context().Text != want {
		t.Fatalf("got %+v want %q", a.link.Agent().Context(), want)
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
	front := a.out.ui.(*testFront)
	if a.link.Agent().Context() != nil || !front.term || a.regions.Focus() != regions.FocusTerminal || !slices.Equal(front.termPasted, []string{want}) {
		t.Errorf("box %v, panel %v, focus %v, pasted %q", a.link.Agent().Context(), front.term, a.regions.Focus(), front.termPasted)
	}
}
