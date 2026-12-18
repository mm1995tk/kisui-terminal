package core

import (
	"strings"
	"testing"
)

func wrapString(s string, w int, prose bool) []string {
	texts, widths := graphemeUnits(s)
	var out []string
	for _, r := range wrapUnits(texts, widths, w, prose) {
		out = append(out, strings.Join(texts[r.Start:r.End], ""))
	}
	return out
}

func TestWrapUnits(t *testing.T) {
	for _, c := range []struct {
		text  string
		w     int
		prose bool
		want  string
	}{
		{"", 10, true, ""},
		{"", 10, false, ""},
		{"one two three", 9, true, "one two|three"},
		{"one  two", 3, true, "one|two"},
		// a space in Japanese is not where the row must end
		{"設定を読み込んで Config を返す。", 20, true, "設定を読み込んで|Config を返す。"},
		{"この関数は設定ファイルを読み込んで Config を返す。", 40, true, "この関数は設定ファイルを読み込んで|Config を返す。"},
		// 。 and a small kana do not start a row
		{"あいうえ、お", 8, true, "あいう|え、お"},
		{"あいうバッファ", 8, true, "あいう|バッファ"},
		// a word wider than the row is cut at the width
		{"see abcdefghij", 4, true, "see|abcd|efgh|ij"},
		{"あ", 1, true, "あ"},
		// an option is not split after its dashes; a hyphen inside a word may break
		{"a subcommand, --help or", 15, true, "a subcommand,|--help or"},
		{"begin with \"-\". An", 13, true, "begin with|\"-\". An"},
		{"one well-known", 9, true, "one well-|known"},
		// code is cut at the width and keeps its spaces
		{"a b c d", 3, false, "a b| c |d"},
	} {
		if got := strings.Join(wrapString(c.text, c.w, c.prose), "|"); got != c.want {
			t.Errorf("%q in %d (prose %v) = %q, want %q", c.text, c.w, c.prose, got, c.want)
		}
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

// graphemeUnits splits s into its graphemes and their widths, the units of
// wrapUnits.
func graphemeUnits(s string) (texts []string, widths []int) {
	for ch, width := range displayGraphemes(s) {
		texts, widths = append(texts, ch), append(widths, width)
	}
	return texts, widths
}
