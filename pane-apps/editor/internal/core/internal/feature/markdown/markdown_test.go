package markdown_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
)

// bare is the options of a document that is shown as it is written.
var bare = markdown.Opts{
	Mermaid:     nil,
	Image:       nil,
	Wrapped:     nil,
	Exact:       nil,
	FrontMatter: false,
	DetailsOpen: nil,
	DetailsHint: nil,
	DetailsName: "",
}

// spansText is what spans say, and lineText what a row does.
func spansText(spans []style.Span) string {
	var sb strings.Builder
	for _, sp := range spans {
		sb.WriteString(sp.Text)
	}
	return sb.String()
}

func lineText(l style.Line) string { return spansText(l.Spans) }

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
		lines := markdown.Render(tc.text, tc.width, bare).Lines
		if len(lines) != len(tc.want) {
			t.Fatalf("%q at width %d: %d lines, want %d", tc.text, tc.width, len(lines), len(tc.want))
		}
		for i, line := range lines {
			if got := lineText(line); got != tc.want[i] {
				t.Errorf("%q at width %d: line %d = %q, want %q", tc.text, tc.width, i, got, tc.want[i])
			}
		}
	}
}

func TestMarkdownGraphemeAcrossStyles(t *testing.T) {
	lines := markdown.Render("xx**❤**️z", 3, bare).Lines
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
	text := []style.Span{{
		Text:      "ab\x07cd",
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}}
	for w, want := range map[int]string{5: "ab␇cd", 6: "ab␇cd ", 4: "ab␇…"} {
		if got := spansText(markdown.FitSpans(text, w)); got != want {
			t.Errorf("%d cells wide: %q, want %q", w, got, want)
		}
	}
}

// The Markdown preview and the agent panel break Japanese the way the hover does.
func TestWrapIsSharedByPreviewAndAgentPanel(t *testing.T) {
	text := "この関数は設定ファイルを読み込んで Config を返す。"
	want := "この関数は設定ファイルを読み込んで|Config を返す。"
	var rows []string
	for _, l := range markdown.Render(text, 40, bare).Lines {
		rows = append(rows, lineText(l))
	}
	if got := strings.Join(rows, "|"); got != want {
		t.Errorf("preview = %q, want %q", got, want)
	}
}
