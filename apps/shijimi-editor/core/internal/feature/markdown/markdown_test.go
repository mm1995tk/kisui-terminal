package markdown

import (
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
)

func TestMdWrapGraphemeWidth(t *testing.T) {
	for _, tc := range []struct {
		text  string
		width int
		want  []string
	}{
		{text: "xxx❤️", width: 4, want: []string{"xxx", "❤️"}},
		{text: "xxx👩‍💻", width: 4, want: []string{"xxx", "👩‍💻"}},
		{text: "xxx🇯🇵", width: 4, want: []string{"xxx", "🇯🇵"}},
		{text: "xxxé", width: 4, want: []string{"xxxé"}},
		{text: "a ❤️x❤️", width: 4, want: []string{"a ❤️", "x❤️"}},
		{text: "❤️", width: 1, want: []string{"❤️"}},
	} {
		lines := Render(tc.text, tc.width, Opts{
			Mermaid:     nil,
			Image:       nil,
			Wrapped:     nil,
			Exact:       nil,
			FrontMatter: false,
			DetailsOpen: nil,
			DetailsHint: nil,
			DetailsName: "",
			seq:         nil,
			lex:         nil,
		}, plainLex).Lines
		if len(lines) != len(tc.want) {
			t.Fatalf("%q at width %d: %d lines, want %d", tc.text, tc.width, len(lines), len(tc.want))
		}
		for i, line := range lines {
			var text strings.Builder
			for _, sp := range line.Spans {
				text.WriteString(sp.Text)
			}
			if got := text.String(); got != tc.want[i] {
				t.Errorf("%q at width %d: line %d = %q, want %q", tc.text, tc.width, i, got, tc.want[i])
			}
		}
	}
}

func TestMarkdownGraphemeAcrossStyles(t *testing.T) {
	lines := Render("xx**❤**️z", 3, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, plainLex).Lines
	want := []style.Span{{
		Text:      "❤️",
		Bold:      true,
		Style:     "",
		Bg:        "",
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}, {
		Text:      "z",
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}}
	if len(lines) != 2 || !slices.Equal(lines[1].Spans, want) {
		t.Fatalf("wrapped styled grapheme: %+v", lines)
	}
}

// Markdown measures a control character as the stand-in it is drawn as, so
// wrapping keeps all the text.
func TestMarkdownMeasuresControlCharsAsDrawn(t *testing.T) {
	text := Graphemes([]style.Span{{
		Text:      "ab\x07cd",
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}})
	if got := text.width(); got != 5 {
		t.Errorf("width = %d, want 5", got)
	}
	var sb strings.Builder
	for _, sp := range text.Spans() {
		sb.WriteString(sp.Text)
	}
	if got := sb.String(); got != "ab␇cd" {
		t.Errorf("text = %q", got)
	}
}

// The Markdown preview and the agent panel break Japanese the way the hover does.
func TestWrapIsSharedByPreviewAndAgentPanel(t *testing.T) {
	text := "この関数は設定ファイルを読み込んで Config を返す。"
	want := "この関数は設定ファイルを読み込んで|Config を返す。"
	var rows []string
	for _, l := range Render(text, 40, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, plainLex).Lines {
		var sb strings.Builder
		for _, sp := range l.Spans {
			sb.WriteString(sp.Text)
		}
		rows = append(rows, sb.String())
	}
	if got := strings.Join(rows, "|"); got != want {
		t.Errorf("preview = %q, want %q", got, want)
	}
}

// plainLex leaves code uncolored: one span of the plain text.
func plainLex(text string, _ chroma.Lexer) []style.Span {
	return []style.Span{{
		Text:      text,
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}}
}
