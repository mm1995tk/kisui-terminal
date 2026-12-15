package core

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core/screen"
)

func TestVisibleRune(t *testing.T) {
	for in, want := range map[rune]rune{'a': 'a', '\t': '\t', 0x1b: '␛', 0x00: '␀', 0x7f: '␡', 0x9b: '␦', 'あ': 'あ'} {
		if got := VisibleRune(in); got != want {
			t.Errorf("VisibleRune(%U) = %U, want %U", in, got, want)
		}
	}
	if got := Visible("a\x1b[8mb"); got != "a␛[8mb" {
		t.Errorf("Visible = %q", got)
	}
	// a byte that is not UTF-8 does not reach the terminal as it is
	if got := Visible("a\x9bb"); got != "a\uFFFDb" {
		t.Errorf("Visible(invalid UTF-8) = %q", got)
	}
}

// Markdown measures a control character as the stand-in it is drawn as, so
// wrapping keeps all the text.
func TestMarkdownMeasuresControlCharsAsDrawn(t *testing.T) {
	text := mdGraphemes([]screen.Span{{Text: "ab\x07cd"}})
	if got := text.width(); got != 5 {
		t.Errorf("width = %d, want 5", got)
	}
	var sb strings.Builder
	for _, sp := range text.spans() {
		sb.WriteString(sp.Text)
	}
	if got := sb.String(); got != "ab␇cd" {
		t.Errorf("text = %q", got)
	}
}

// A wide character cut by an edge of the box becomes a space, so that the box
// starts at x and the text right of it stays where it was.
func TestOverlayWideCharAtEdge(t *testing.T) {
	plain := func(s string) string { return ansi.Strip(s) }
	for _, c := range []struct {
		base string
		x    int
		want string
	}{
		{"あいうえお", 3, "あ XX えお"}, // the left edge cuts い, the right edge is between う and え
		{"あいうえお", 2, "あXXうえお"},
		{"あいうえお", 1, " XX うえお"}, // both edges cut a character
		{"ab", 3, "ab XX"},      // the line is shorter than x
	} {
		got := Overlay([]string{c.base}, []string{"XX"}, c.x, 0)
		if p := plain(got[0]); p != c.want {
			t.Errorf("Overlay(%q, x=%d) = %q, want %q", c.base, c.x, p, c.want)
		}
		if w := ansi.StringWidth(got[0]); w != max(ansi.StringWidth(c.base), c.x+2) {
			t.Errorf("Overlay(%q, x=%d) is %d cells", c.base, c.x, w)
		}
	}
}

// The space in place of a cut wide character keeps that character's colors.
func TestOverlayWideCharAtEdgeKeepsColors(t *testing.T) {
	got := Overlay([]string{"a\x1b[44mあいう\x1b[0m"}, []string{"XX"}, 2, 0)[0]
	want := "a\x1b[44m\x1b[0m\x1b[0m\x1b[44m \x1b[0mXX\x1b[0m\x1b[44m \x1b[44mう\x1b[0m"
	if got != want {
		t.Errorf("Overlay = %q, want %q", got, want)
	}
	if e := leadingEscapes("\x1b[1m\x1b]8;;u\x07あ\x1b[0m"); e != "\x1b[1m\x1b]8;;u\x07" {
		t.Errorf("leadingEscapes = %q", e)
	}
}
