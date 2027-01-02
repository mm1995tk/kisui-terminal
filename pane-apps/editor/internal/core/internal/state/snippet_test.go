package state_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

func snipSetup(t *testing.T, content string) (*editor, *buffer.Buffer) {
	a := newCoreWithText(t, content)
	inside(a).Regions.SetFocus(regions.FocusEditor)
	inside(a).EditKeys.StartInsert()
	b := a.Facts().Cur.Text().Buf
	b.SetCursor(0, 1000, false)
	return a, b
}

func pressKey(a *editor, k rune, mod ...keys.Mod) {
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
	fillIn(a, "Printf(${1:format}, ${2:a...})$0")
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
	if b.Cur != (buffer.Pos{Col: 17, Row: 0}) {
		t.Fatalf("cursor = %v", b.Cur)
	}
	pressKey(a, keys.KeyTab, keys.ModShift)
	if got := b.SelectedText(); got != "" {
		t.Fatalf("still being filled in: shift+tab goes to %q", got)
	}
}

func TestSnippetUndoEndsSession(t *testing.T) {
	a, b := snipSetup(t, "")
	fillIn(a, "f(${1:a}, ${2:b})")
	pressKeys(a, "x")
	pressKey(a, 'z', keys.ModCtrl)
	if got := b.Text(); got != "f(a, b)" {
		t.Fatalf("text = %q", got)
	}
	b.SetCursor(0, 0, false)
	pressKey(a, keys.KeyTab) // plain indentation now, not a jump to a stale stop
	if got := b.Text(); got == "f(a, b)" || strings.TrimLeft(got, " \t") != "f(a, b)" {
		t.Fatalf("after tab: %q", got)
	}
}
