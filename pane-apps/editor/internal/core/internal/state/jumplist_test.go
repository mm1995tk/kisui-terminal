package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
)

func ctrlO(a *editor) {
	a.Update(keys.Key{
		Code:        'o',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
}
func ctrlI(a *editor) {
	a.Update(keys.Key{
		Code:        keys.KeyTab,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
}

func TestJumpListBackForward(t *testing.T) {
	a := newCoreWithText(t, "1\n2\n3\n4\n5\n")
	b := a.Facts().Cur.Text().Buf
	pressKeys(a, "3", "g") // row 2
	pressKeys(a, "g", "e") // last line
	end := b.Cur.Row
	ctrlO(a)
	if b.Cur.Row != 2 {
		t.Fatalf("back -> row %d, want 2", b.Cur.Row)
	}
	ctrlO(a)
	if b.Cur.Row != 0 {
		t.Fatalf("back -> row %d, want 0", b.Cur.Row)
	}
	ctrlO(a)
	if b.Cur.Row != 0 {
		t.Fatalf("back at the oldest moved to row %d", b.Cur.Row)
	}
	ctrlI(a)
	if b.Cur.Row != 2 {
		t.Fatalf("forward -> row %d, want 2", b.Cur.Row)
	}
	ctrlI(a)
	if b.Cur.Row != end {
		t.Fatalf("forward -> row %d, want %d", b.Cur.Row, end)
	}
}

func TestJumpListReopensAndSkipsMissing(t *testing.T) {
	a := newCoreWithText(t, "1\n2\n3\n")
	dir := filepath.Dir(a.Facts().Cur.Text().Buf.Path)
	gone := filepath.Join(dir, "gone.txt")
	other := filepath.Join(dir, "other.txt")
	os.WriteFile(gone, []byte("x\n"), 0o644)
	os.WriteFile(other, []byte("a\nb\n"), 0o644)
	first := a.Facts().Cur.Text().Buf.Path

	inside(a).Files.Open(gone)
	a.Facts().Cur.Text().Buf.Cur.Row = 0
	inside(a).Desk.MarkJump(a.Facts().Cur.Tab) // gone.txt
	inside(a).Files.Open(other)
	inside(a).Desk.MarkJump(a.Facts().Cur.Tab) // other.txt
	inside(a).Files.Open(first)
	for len(inside(a).Desk.All()) > 0 {
		a.Closing().Close(true)
	}
	os.Remove(gone)
	inside(a).Files.Open(first)
	a.SetFocus(regions.FocusEditor)

	ctrlO(a)
	if got := a.Facts().Cur.Text().Buf.Path; got != other {
		t.Fatalf("back -> %s, want reopened %s", got, other)
	}
	ctrlO(a)
	if got := a.Facts().Cur.Text().Buf.Path; got == gone {
		t.Fatalf("back opened a deleted file")
	}
}
