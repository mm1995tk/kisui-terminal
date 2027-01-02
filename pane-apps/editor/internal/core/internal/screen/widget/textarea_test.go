package widget_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

func TestTextAreaEdits(t *testing.T) {
	ta := widget.NewTextArea("あいう")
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

// shownRows is the text of the rows in view.
func shownRows(ta *widget.TextArea) []string {
	text := []rune(ta.Value())
	var out []string
	for _, c := range ta.Shown() {
		out = append(out, string(text[c.Start:c.End]))
	}
	return out
}

func TestTextAreaWrapsAndScrolls(t *testing.T) {
	ta := widget.NewTextArea(strings.Repeat("a", 25))
	ta.SetWidth(10)
	if rows := shownRows(ta); rows[0] != strings.Repeat("a", 10) || rows[2] != strings.Repeat("a", 5) {
		t.Fatalf("rows %q", rows)
	}
	if x, y, ok := ta.CursorCell(); !ok || x != 5 || y != 2 {
		t.Fatalf("cursor %d,%d,%v", x, y, ok)
	}
	ta.SetValue(strings.Repeat("l\n", 10) + "end")
	if x, y, ok := ta.CursorCell(); !ok || x != 3 || y != ta.Rows()-1 {
		t.Fatalf("cursor %d,%d,%v", x, y, ok)
	}
	if rows := shownRows(ta); len(rows) != ta.Rows() || rows[ta.Rows()-1] != "end" {
		t.Fatalf("rows %q", rows)
	}
	if ta.Cursor() != len(ta.Value()) {
		t.Fatalf("the cursor at the end is at %d of %d", ta.Cursor(), len(ta.Value()))
	}
}

func TestTextAreaTabsBecomeSpaces(t *testing.T) {
	ta := widget.NewTextArea("")
	ta.Update(keys.Paste{Content: "\tfoo()"})
	if got := shownRows(ta)[0]; got != strings.Repeat(" ", buffer.UsualTabWidth)+"foo()" {
		t.Fatalf("row %q", got)
	}
	if x, _, _ := ta.CursorCell(); x != buffer.UsualTabWidth+5 {
		t.Fatalf("x %d", x)
	}
}
