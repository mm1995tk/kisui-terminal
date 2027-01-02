package cells_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
)

func wrapString(s string, w int, prose bool) []string {
	texts, widths := graphemeUnits(s)
	var out []string
	for _, r := range cells.Wrap(texts, widths, w, prose) {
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
		{text: "", w: 10, prose: true, want: ""},
		{text: "", w: 10, prose: false, want: ""},
		{text: "one two three", w: 9, prose: true, want: "one two|three"},
		{text: "one  two", w: 3, prose: true, want: "one|two"},
		// a space in Japanese is not where the row must end
		{text: "設定を読み込んで Config を返す。", w: 20, prose: true, want: "設定を読み込んで|Config を返す。"},
		{text: "この関数は設定ファイルを読み込んで Config を返す。", w: 40, prose: true, want: "この関数は設定ファイルを読み込んで|Config を返す。"},
		// 。 and a small kana do not start a row
		{text: "あいうえ、お", w: 8, prose: true, want: "あいう|え、お"},
		{text: "あいうバッファ", w: 8, prose: true, want: "あいう|バッファ"},
		// a word wider than the row is cut at the width
		{text: "see abcdefghij", w: 4, prose: true, want: "see|abcd|efgh|ij"},
		{text: "あ", w: 1, prose: true, want: "あ"},
		// an option is not split after its dashes; a hyphen inside a word may break
		{text: "a subcommand, --help or", w: 15, prose: true, want: "a subcommand,|--help or"},
		{text: "begin with \"-\". An", w: 13, prose: true, want: "begin with|\"-\". An"},
		{text: "one well-known", w: 9, prose: true, want: "one well-|known"},
		// code is cut at the width and keeps its spaces
		{text: "a b c d", w: 3, prose: false, want: "a b| c |d"},
	} {
		if got := strings.Join(wrapString(c.text, c.w, c.prose), "|"); got != c.want {
			t.Errorf("%q in %d (prose %v) = %q, want %q", c.text, c.w, c.prose, got, c.want)
		}
	}
}

// graphemeUnits splits s into its graphemes and their widths, the units of
// Wrap.
func graphemeUnits(s string) (texts []string, widths []int) {
	for ch, width := range cells.Graphemes(s) {
		texts, widths = append(texts, ch), append(widths, width)
	}
	return texts, widths
}
