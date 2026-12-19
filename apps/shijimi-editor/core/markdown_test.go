package core

import (
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/screen"
)

const mdSample = "# 見出し\n\n段落に **太字** と `code` と [リンク](http://x)。\n\n- 項目1\n- 項目2\n  - 入れ子\n\n1. 一\n2. 二\n\n```go\nfunc main() {}\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```mermaid\ngraph TD; A-->B\n```\n"

func TestMermaidBlocks(t *testing.T) {
	got := MermaidBlocks(mdSample)
	if len(got) != 1 || got[0] != "graph TD; A-->B" {
		t.Fatalf("got %q", got)
	}
}

func TestMermaidBlocksMatchRenderer(t *testing.T) {
	cases := map[string][]string{
		"```mermaid\nA-->B\n```\n```mermaid\nC-->D\n```\n": {"A-->B", "C-->D"},
		"```mermaid\n```\n":              {""},
		"```mermaid\nA-->B":              {"A-->B"},
		"> ```mermaid\n> A-->B\n> ```\n": {"A-->B"},
	}
	for src, want := range cases {
		got := MermaidBlocks(src)
		if strings.Join(got, "|") != strings.Join(want, "|") || len(got) != len(want) {
			t.Errorf("%q: got %q want %q", src, got, want)
		}
	}
}

func TestPreviewSourcesFindsSoleImages(t *testing.T) {
	src := "![図](img/a.png)\n\n文の中の ![b](b.png) は文字のまま\n\n> ![c](c.png)\n"
	_, images := previewSources(src)
	if strings.Join(images, "|") != "img/a.png|c.png" {
		t.Fatalf("images = %q", images)
	}
}

func TestMDImagePath(t *testing.T) {
	cases := map[string]string{
		"a.png":                 "/doc/a.png",
		"../img/a%20b.png":      "/img/a b.png",
		"/abs/a.png":            "/abs/a.png",
		"https://example.com/a": "",
		"data:image/png;base64": "",
		"":                      "",
	}
	for src, want := range cases {
		if got := mdImagePath("/doc/x.md", src); got != want {
			t.Errorf("%q: got %q want %q", src, got, want)
		}
	}
}

func TestMdWrapGraphemeWidth(t *testing.T) {
	for _, tc := range []struct {
		text  string
		width int
		want  []string
	}{
		{"xxx❤️", 4, []string{"xxx", "❤️"}},
		{"xxx👩‍💻", 4, []string{"xxx", "👩‍💻"}},
		{"xxx🇯🇵", 4, []string{"xxx", "🇯🇵"}},
		{"xxxé", 4, []string{"xxxé"}},
		{"a ❤️x❤️", 4, []string{"a ❤️", "x❤️"}},
		{"❤️", 1, []string{"❤️"}},
	} {
		lines := RenderMarkdown(tc.text, tc.width, MdOpts{}).Lines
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
	lines := RenderMarkdown("xx**❤**️z", 3, MdOpts{}).Lines
	want := []screen.Span{{Text: "❤️", Bold: true}, {Text: "z"}}
	if len(lines) != 2 || !slices.Equal(lines[1].Spans, want) {
		t.Fatalf("wrapped styled grapheme: %+v", lines)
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

// The Markdown preview and the agent panel break Japanese the way the hover does.
func TestWrapIsSharedByPreviewAndAgentPanel(t *testing.T) {
	text := "この関数は設定ファイルを読み込んで Config を返す。"
	want := "この関数は設定ファイルを読み込んで|Config を返す。"
	var rows []string
	for _, l := range RenderMarkdown(text, 40, MdOpts{}).Lines {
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
