package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/jumplist"
)

func ctrlO(a *Core) {
	a.Update(keys.Key{
		Code:        'o',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
}
func ctrlI(a *Core) {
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
	b := a.CurText().Buf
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

func TestJumpListSkipsDuplicatesAndCaps(t *testing.T) {
	a := newCoreWithText(t, "1\n2\n3\n")
	pressKeys(a, "g", "g", "g", "g")
	if a.jumps.Len() != 1 {
		t.Fatalf("same position pushed twice: %d entries", a.jumps.Len())
	}
	for i := range jumplist.Max + 20 {
		a.CurText().Buf.Cur.Row = i % 3
		a.CurText().Buf.Cur.Col = i % 2
		a.pushJump()
	}
	if a.jumps.Len() > jumplist.Max {
		t.Fatalf("jump list holds %d entries", a.jumps.Len())
	}
}

func TestJumpListReopensAndSkipsMissing(t *testing.T) {
	a := newCoreWithText(t, "1\n2\n3\n")
	dir := filepath.Dir(a.CurText().Buf.Path)
	gone := filepath.Join(dir, "gone.txt")
	other := filepath.Join(dir, "other.txt")
	os.WriteFile(gone, []byte("x\n"), 0o644)
	os.WriteFile(other, []byte("a\nb\n"), 0o644)
	first := a.CurText().Buf.Path

	a.OpenFile(gone)
	a.CurText().Buf.Cur.Row = 0
	a.pushJump() // gone.txt
	a.OpenFile(other)
	a.pushJump() // other.txt
	a.OpenFile(first)
	for len(a.Tabs) > 0 {
		a.CloseTab(true)
	}
	os.Remove(gone)
	a.OpenFile(first)
	a.SetFocus(FocusEditor)

	ctrlO(a)
	if got := a.CurText().Buf.Path; got != other {
		t.Fatalf("back -> %s, want reopened %s", got, other)
	}
	ctrlO(a)
	if got := a.CurText().Buf.Path; got == gone {
		t.Fatalf("back opened a deleted file")
	}
}

func TestJumpListNewJumpDropsForward(t *testing.T) {
	a := newCoreWithText(t, "1\n2\n3\n4\n")
	b := a.CurText().Buf
	pressKeys(a, "3", "g")
	ctrlO(a)
	pressKeys(a, "4", "g")
	ctrlI(a)
	if b.Cur.Row != 3 {
		t.Fatalf("forward after a new jump moved to row %d", b.Cur.Row)
	}
}
