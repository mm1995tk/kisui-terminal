package widget

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/keys"
)

func TestTextAreaEdits(t *testing.T) {
	ta := NewTextArea("あいう")
	ta.Update(keys.Key{
		Code:        'x',
		Text:        "x",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	ta.Update(keys.Key{
		Code:        keys.KeyLeft,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	ta.Update(keys.Key{
		Code:        keys.KeyBackspace,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if ta.Value() != "あいx" {
		t.Fatalf("got %q", ta.Value())
	}
	ta.Update(keys.Paste{Content: "a\r\nb"})
	if ta.Value() != "あいa\nbx" {
		t.Fatalf("got %q", ta.Value())
	}
	if ta.Line() != 1 || ta.Column() != 1 {
		t.Fatalf("cursor %d,%d", ta.Line(), ta.Column())
	}
	ta.Update(keys.Key{
		Code:        'u',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if ta.Value() != "あいa\nx" {
		t.Fatalf("got %q", ta.Value())
	}
	ta.Update(keys.Key{
		Code:        keys.KeyBackspace,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	ta.Update(keys.Key{
		Code:        keys.KeyBackspace,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if ta.Value() != "あいx" {
		t.Fatalf("got %q", ta.Value())
	}
}

func TestTextAreaWrapsAndScrolls(t *testing.T) {
	ta := NewTextArea(strings.Repeat("a", 25))
	ta.SetWidth(10)
	if rows := ta.Rows(); rows[0] != strings.Repeat("a", 10) || rows[2] != strings.Repeat("a", 5) {
		t.Fatalf("rows %q", rows)
	}
	if x, y, ok := ta.CursorCell(); !ok || x != 5 || y != 2 {
		t.Fatalf("cursor %d,%d,%v", x, y, ok)
	}
	ta.SetValue(strings.Repeat("l\n", 10) + "end")
	if x, y, ok := ta.CursorCell(); !ok || x != 3 || y != textAreaRows-1 {
		t.Fatalf("cursor %d,%d,%v", x, y, ok)
	}
	if ta.Rows()[textAreaRows-1] != "end" {
		t.Fatalf("rows %q", ta.Rows())
	}
}

func TestTextAreaTabsBecomeSpaces(t *testing.T) {
	ta := NewTextArea("")
	ta.Update(keys.Paste{Content: "\tfoo()"})
	if got := ta.Rows()[0]; got != strings.Repeat(" ", buffer.TabWidth)+"foo()" {
		t.Fatalf("row %q", got)
	}
	if x, _, _ := ta.CursorCell(); x != buffer.TabWidth+5 {
		t.Fatalf("x %d", x)
	}
}
