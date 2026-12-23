package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
)

func snipSetup(t *testing.T, content string) (*Core, *buffer.Buffer) {
	a := newCoreWithText(t, content)
	a.Focus = FocusEditor
	a.Helix.Mode = ModeInsert
	b := a.CurText().Buf
	b.SetCursor(0, 1000, false)
	return a, b
}

func pressKey(a *Core, k rune, mod ...keys.Mod) {
	m := keys.Key{
		Code:        k,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	}
	for _, x := range mod {
		m.Mod |= x
	}
	a.Update(m)
}

func TestSnippetTabMovesBetweenStops(t *testing.T) {
	a, b := snipSetup(t, "fmt.")
	a.snip.Start(b, buffer.Pos{Col: 4, Row: 0}, "Printf(${1:format}, ${2:a...})$0")
	if got := b.Text(); got != "fmt.Printf(format, a...)" {
		t.Fatalf("text = %q", got)
	}
	pressKeys(a, "x") // replaces "format"
	pressKey(a, keys.KeyTab)
	pressKeys(a, "y", "z") // replaces "a..."
	if got := b.Text(); got != "fmt.Printf(x, yz)" {
		t.Fatalf("text = %q", got)
	}
	pressKey(a, keys.KeyTab, keys.ModShift)
	pressKeys(a, "w")
	if got := b.Text(); got != "fmt.Printf(w, yz)" {
		t.Fatalf("after shift+tab: %q", got)
	}
	pressKey(a, keys.KeyTab)
	pressKey(a, keys.KeyTab) // $0
	if a.snip.Open() || b.Cur != (buffer.Pos{Col: 17, Row: 0}) {
		t.Fatalf("being filled in: %v, cursor = %v", a.snip.Open(), b.Cur)
	}
}

func TestSnippetEndsWhenCursorLeavesStop(t *testing.T) {
	a, b := snipSetup(t, "")
	a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, "f(${1:a}, ${2:b})")
	b.SetCursor(0, 0, false)
	pressKey(a, keys.KeyTab)
	if a.snip.Open() {
		t.Fatal("session should have ended")
	}
}

func TestSnippetEscEndsSession(t *testing.T) {
	a, b := snipSetup(t, "")
	a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, "f(${1:a}, ${2:b})")
	pressKey(a, keys.KeyEsc)
	if a.snip.Open() {
		t.Fatal("session should have ended")
	}
}

func TestSnippetUndoEndsSession(t *testing.T) {
	a, b := snipSetup(t, "")
	a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, "f(${1:a}, ${2:b})")
	pressKeys(a, "x")
	pressKey(a, 'z', keys.ModCtrl)
	if got := b.Text(); got != "f(a, b)" {
		t.Fatalf("text = %q", got)
	}
	pressKey(a, keys.KeyTab) // plain indentation now, not a jump to a stale stop
	if a.snip.Open() {
		t.Fatal("session should have ended")
	}
}
