package find_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
)

// shown is the lines of a text with the numbers nos, as they are shown.
func shown(nos ...int) []textline.Line {
	var out []textline.Line
	for _, no := range nos {
		out = append(out, textline.Plain(no, nil))
	}
	return out
}

// rows is the numbers [from, to).
func rows(from, to int) []int {
	var out []int
	for no := from; no < to; no++ {
		out = append(out, no)
	}
	return out
}

// lit is found, "row:start-end" each, the one that the text is at with a star.
func lit(found []view.Found) string {
	out := make([]string, len(found))
	for i, f := range found {
		out[i] = fmt.Sprintf("%d:%d-%d", f.Row, f.Cols.Start, f.Cols.End)
		if f.Now {
			out[i] += "*"
		}
	}
	return strings.Join(out, " ")
}

func TestVisibleHits(t *testing.T) {
	// a match on each of the lines 2, 12 and 18 of 20
	lines := slices.Repeat([]string{"x"}, 20)
	lines[2], lines[12], lines[18] = "ab", "x ab", "ab"
	long := strings.Join(lines, "\n")
	screen := rows(10, 20)
	for _, c := range []struct {
		what, text, search string
		at                 int
		lines              []int
		want               string
	}{
		{what: "at a shown match", text: long, search: "ab", at: 1, lines: screen, want: "12:2-4* 18:0-2"},
		{what: "at a match above", text: long, search: "ab", at: 0, lines: screen, want: "12:2-4 18:0-2"},
		{what: "at none", text: long, search: "ab", at: -1, lines: screen, want: "12:2-4 18:0-2"},
		{what: "past the last match", text: long, search: "ab", at: 3, lines: screen, want: "12:2-4 18:0-2"},
		{what: "the ends of what is shown", text: long, search: "ab", at: -1, lines: rows(2, 12), want: "2:0-2"},
		{what: "rows with no line", text: long, search: "ab", at: 1, lines: []int{-1, 12, -1, 13}, want: "12:2-4*"},
		{what: "lines left out", text: long, search: "ab", at: 2, lines: []int{10, 19}, want: "12:2-4 18:0-2*"},
		{what: "only rows with no line", text: long, search: "ab", at: 1, lines: []int{-1, -1}, want: ""},
		{what: "nothing shown", text: long, search: "ab", at: 1, lines: nil, want: ""},
		{what: "no match", text: long, search: "zz", at: -1, lines: screen, want: ""},
		{what: "nothing typed", text: long, search: "", at: -1, lines: screen, want: ""},
		{what: "more on a line", text: "ab ab\nab", search: "ab", at: 1, lines: rows(0, 2), want: "0:0-2 0:3-5* 1:0-2"},
		{what: "Japanese", text: "検索の検索\n語", search: "検索", at: 1, lines: rows(0, 2), want: "0:0-2 0:3-5*"},
	} {
		if got := lit(find.VisibleHits(text(c.text), looking(c.search), c.at, shown(c.lines...))); got != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
}

func TestVisibleHitsWithNoSearch(t *testing.T) {
	b := text("ab")
	if got := find.VisibleHits(b, nil, 0, shown(0)); got != nil {
		t.Errorf("nothing is looked for: %+v", got)
	}
	wrong := match.New(match.Cond{Text: "(", Case: false, Word: false, Regex: true})
	if got := find.VisibleHits(b, wrong, 0, shown(0)); len(got) != 0 {
		t.Errorf("a bad regular expression: %+v", got)
	}
}
