package shape

import (
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
)

// A search can match where there is no character, as "^" does: a span with no
// text says where.
func TestHitSpans(t *testing.T) {
	line := []rune("\ta b")
	got := func(hits [][2]int, from, to int) string {
		out := ""
		for _, s := range hitSpans(line, nil, hits, from, to) {
			switch {
			case s.Bg == style.StyleMatch:
				out += "[" + s.Text + "]"
			case s.Text == "":
				out += "|" // between two hits that touch
			default:
				out += s.Text
			}
		}
		return out
	}
	for _, c := range []struct {
		hits [][2]int
		from int
		want string
	}{
		{hits: nil, from: 0, want: " a b"},
		{hits: [][2]int{{1, 2}, {3, 4}}, from: 1, want: "[a] [b]"},
		{hits: [][2]int{{0, 0}}, from: 0, want: "[] a b"},
		{hits: [][2]int{{4, 4}}, from: 1, want: "a b[]"},
		{hits: [][2]int{{1, 2}, {2, 4}}, from: 0, want: " [a]|[ b]"},
		{hits: [][2]int{{2, 9}, {9, 12}}, from: 0, want: " a[ b]"},
		{hits: [][2]int{{8, 9}, {9, 9}}, from: 0, want: " a b"},
	} {
		if g := got(c.hits, c.from, len(line)); g != c.want {
			t.Errorf("%v from %d: %q, want %q", c.hits, c.from, g, c.want)
		}
	}
	if g, want := got([][2]int{{0, 1}, {2, 4}, {4, 4}}, 1, 3), "a[ ]"; g != want {
		t.Errorf("a part of the line: %q, want %q", g, want)
	}
}

// Of a long line the list has the part around its first match, which is what a row has
// room for, and making it does not take longer for each match.
func TestHitOfALongLine(t *testing.T) {
	const n, first = 200_000, 50_000
	line := []rune(strings.Repeat("b", first) + strings.Repeat("a", n-first))
	var spans [][2]int
	for i := first; i < n; i++ {
		spans = append(spans, [2]int{i, i + 1})
	}
	hit := search.Hit{Path: "/x/a.txt", Row: 0, Line: string(line), New: "", Spans: spans, Repls: nil, Skip: false}

	start := time.Now()
	detail := hitItem(&hit, "/x", false).Detail
	marked := hitSpans(line, nil, spans, 0, n)
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("it took %v", took)
	}
	if text := spansText(detail); text != strings.Repeat("b", hitRoom)+strings.Repeat("a", hitRoom) || detail[1].Bg != style.StyleMatch {
		t.Errorf("the list has %d characters of the line", len(text))
	}
	if got, want := len(marked), 1+2*len(spans)-1; got != want { // a space between two matches
		t.Errorf("%d spans, want %d", got, want)
	}
}

func spansText(spans []style.Span) string {
	out := ""
	for _, s := range spans {
		out += s.Text
	}
	return out
}
