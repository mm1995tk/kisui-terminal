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

func TestSnippetMirrorsEditTogether(t *testing.T) {
	a, b := snipSetup(t, "")
	a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, "${1:n} := $1")
	pressKeys(a, "a", "b")
	if got := b.Text(); got != "ab := ab" {
		t.Fatalf("text = %q", got)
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

func TestSnippetAdjacentStopsDoNotSwallowTyping(t *testing.T) {
	a, b := snipSetup(t, "")
	a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, "${1:x}$0")
	pressKeys(a, "a", "b")
	pressKey(a, keys.KeyTab)
	if a.snip.Open() || b.Cur != (buffer.Pos{Col: 2, Row: 0}) || b.Anchor != nil {
		t.Fatalf("cursor = %v anchor = %v being filled in: %v", b.Cur, b.Anchor, a.snip.Open())
	}

	a, b = snipSetup(t, "")
	a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, "${1:x}${2:y}")
	pressKeys(a, "a", "b")
	pressKey(a, keys.KeyTab)
	pressKeys(a, "Z")
	if got := b.Text(); got != "abZ" {
		t.Fatalf("text = %q", got)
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

func TestSnippetReverseOrderAdjacentStops(t *testing.T) {
	a, b := snipSetup(t, "")
	a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, "${2:b}${1:a}")
	pressKeys(a, "x")
	pressKey(a, keys.KeyTab)
	pressKeys(a, "Z")
	if got := b.Text(); got != "Zx" {
		t.Fatalf("text = %q", got)
	}

	a, b = snipSetup(t, "")
	a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, "$1$2")
	pressKeys(a, "p")
	pressKey(a, keys.KeyTab)
	pressKeys(a, "q")
	if got := b.Text(); got != "pq" {
		t.Fatalf("empty stops: text = %q", got)
	}
}

func TestSnippetStopBeforeMirror(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{in: "${1:a} ${2:b}${1:c}", want: "x Zx"},
		{in: "${1:a}${2:b}${1:c}", want: "xZx"},
	} {
		a, b := snipSetup(t, "")
		a.snip.Start(b, buffer.Pos{Row: 0, Col: 0}, c.in)
		pressKeys(a, "x")
		pressKey(a, keys.KeyTab)
		pressKeys(a, "Z")
		if got := b.Text(); got != c.want {
			t.Errorf("%q: text = %q, want %q", c.in, got, c.want)
		}
	}
}
