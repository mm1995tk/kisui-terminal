package core

import (
	"strings"
	"testing"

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
