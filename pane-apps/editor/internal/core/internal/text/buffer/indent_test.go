package buffer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// opened is the buffer of a file called name that holds text.
func opened(t *testing.T, name, text string) *buffer.Buffer {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := buffer.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestIndentOfAText(t *testing.T) {
	const two, four, tabs = "a {\n  b\n}\n", "a {\n    b\n}\n", "a {\n\tb\n}\n"
	for _, c := range []struct {
		name, file, text string
		unit             string // what the settings say
		width            int    // the same, 0 for nothing
		want             string
		level            int // the columns of one level
	}{
		{name: "nothing says", file: "a.x", text: "", unit: "", width: 0, want: "    ", level: 4},
		{name: "the spaces of the file do not count", file: "a.x", text: two, unit: "", width: 0, want: "    ", level: 4},
		{name: "a width", file: "a.x", text: "", unit: "", width: 2, want: "  ", level: 2},
		{name: "a width in a file of four", file: "a.x", text: four, unit: "", width: 2, want: "  ", level: 2},
		{name: "a unit", file: "a.x", text: four, unit: "   ", width: 2, want: "   ", level: 3},
		{name: "a file of tabs", file: "a.x", text: tabs, unit: "", width: 0, want: "\t", level: 4},
		{name: "a width in a file of tabs", file: "a.x", text: tabs, unit: "", width: 2, want: "\t", level: 2},
		{name: "a unit in a file of tabs", file: "a.x", text: tabs, unit: "  ", width: 0, want: "  ", level: 2},
		{name: "a unit of a tab and a width", file: "a.x", text: two, unit: "\t", width: 8, want: "\t", level: 8},
		{name: "one tab in a file of spaces", file: "a.x", text: "a {\n  b\n  c\n\td\n}\n", unit: "", width: 2, want: "  ", level: 2},
		{name: "blank lines of spaces in a file of tabs", file: "a.x", text: "a {\n\tb\n  \n  \n}\n", unit: "", width: 2, want: "\t", level: 2},
		{name: "a language of tabs", file: "a.go", text: "var s = `\n  a\n  b`\n", unit: "", width: 0, want: "\t", level: 4},
	} {
		b := opened(t, c.file, c.text)
		b.SetIndent(c.unit, c.width)
		if err := b.Reload(); err != nil {
			t.Fatal(err)
		}
		if got := b.IndentUnit(); got != c.want {
			t.Errorf("%s: one level is %q, want %q", c.name, got, c.want)
		}
		if got := b.IndentWidth(); got != c.level {
			t.Errorf("%s: one level is %d columns, want %d", c.name, got, c.level)
		}
	}
}

// The cursor goes by the columns that a tab takes: down from one line to the next, and to
// where the mouse is.
func TestCursorInTabsOfAWidth(t *testing.T) {
	b := opened(t, "a.go", "\t\tab\n    cd\n")
	b.SetIndent("", 2)
	b.Cur = buffer.Pos{Row: 0, Col: 3}
	if got := b.VisualCol(b.Cur); got != 5 {
		t.Errorf("the cursor is at column %d, want 5", got)
	}
	b.SetCursor(0, 5, false)
	if want := (buffer.Pos{Row: 0, Col: 3}); b.Cur != want {
		t.Errorf("a click at column 5 is %v, want %v", b.Cur, want)
	}
	b.MoveLines(1, false)
	if want := (buffer.Pos{Row: 1, Col: 5}); b.Cur != want {
		t.Errorf("one line down is %v, want %v", b.Cur, want)
	}
}

func TestIndentAndOutdentAreOneLevel(t *testing.T) {
	text := "a {\n  b {\n    c\n  }\n}\n"
	b := opened(t, "a.ts", text)
	b.SetIndent("", 2)
	b.Cur = buffer.Pos{Row: 2, Col: 0}
	b.Outdent()
	if got, want := b.Text(), strings.Replace(text, "    c", "  c", 1); got != want {
		t.Errorf("outdented: %q, want %q", got, want)
	}
	b.Cur = buffer.Pos{Row: 2, Col: 0}
	b.Indent()
	if got := b.Text(); got != text {
		t.Errorf("indented again: %q, want %q", got, text)
	}
}
