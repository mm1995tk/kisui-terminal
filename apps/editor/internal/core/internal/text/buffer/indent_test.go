package buffer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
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

func TestIndentIsReadFromTheFile(t *testing.T) {
	for _, c := range []struct{ name, file, text, want string }{
		{name: "two spaces", file: "a.ts", text: "f({\n  a: {\n    b: 1,\n  },\n});\n", want: "  "},
		{name: "four spaces", file: "a.ts", text: "if (x) {\n    y();\n}\n", want: "    "},
		{name: "a few continued lines", file: "a.ts", text: "a {\n  b(\n      c);\n}\nd {\n  e\n}\n", want: "  "},
		{name: "a block comment", file: "a.ts", text: "/**\n * a\n */\nf() {\n  /**\n   * b\n   */\n  g();\n}\n", want: "  "},
		{name: "aligned far to the right", file: "a.ts", text: "call(a,\n            b);\n", want: "    "},
		{name: "no indent", file: "a.ts", text: "a\nb\n", want: "    "},
		{name: "empty", file: "a.ts", text: "", want: "    "},
		{name: "tabs", file: "a.ts", text: "a {\n\tb\n}\n", want: "\t"},
		{name: "one tab in a file of spaces", file: "a.ts", text: "a {\n  b\n  c\n\td\n}\n", want: "  "},
		{name: "a language of tabs", file: "a.go", text: "var s = `\n  a\n  b`\n", want: "\t"},
	} {
		if got := opened(t, c.file, c.text).IndentUnit(); got != c.want {
			t.Errorf("%s: one level is %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSettingsWinOverTheIndentOfTheFile(t *testing.T) {
	b := opened(t, "a.ts", "a {\n  b\n}\n")
	b.SetIndentUnit("   ")
	if err := b.Reload(); err != nil {
		t.Fatal(err)
	}
	if got := b.IndentUnit(); got != "   " {
		t.Errorf("one level is %q, want the one of the settings", got)
	}
}

func TestReloadReadsTheIndentAgain(t *testing.T) {
	b := opened(t, "a.ts", "")
	if err := os.WriteFile(b.Path, []byte("a {\n  b\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := b.Reload(); err != nil {
		t.Fatal(err)
	}
	if got := b.IndentUnit(); got != "  " {
		t.Errorf("one level is %q, want the one of the new text", got)
	}
	if err := os.WriteFile(b.Path, []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := b.Reload(); err != nil {
		t.Fatal(err)
	}
	if got := b.IndentUnit(); got != "  " {
		t.Errorf("one level is %q after a text with no indent, want the one before", got)
	}
}

func TestIndentAndOutdentAreOneLevel(t *testing.T) {
	text := "a {\n  b {\n    c\n  }\n}\n"
	b := opened(t, "a.ts", text)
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
